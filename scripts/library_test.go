package api

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/itsneel/runloom/workflows/internal/activities"
	"github.com/itsneel/runloom/workflows/internal/definition"
	"github.com/itsneel/runloom/workflows/internal/engine"
	"github.com/itsneel/runloom/workflows/internal/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
)

func libraryJSON(t *testing.T, path string, dest any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, dest))
}

func TestLibraryImports(t *testing.T) {
	root := os.Getenv("LIBRARY_ROOT")
	var schemaDoc any
	libraryJSON(t, "../../../../spec/workflow.schema.json", &schemaDoc)
	compiler := jsonschema.NewCompiler()
	require.NoError(t, compiler.AddResource("urn:runloom:workflow", schemaDoc))
	schema, err := compiler.Compile("urn:runloom:workflow")
	require.NoError(t, err)
	files, err := filepath.Glob(filepath.Join(root, "*", "*", "workflow.json"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, path := range files {
		t.Run(filepath.Base(filepath.Dir(path)), func(t *testing.T) {
			var release workflowRelease
			libraryJSON(t, path, &release)
			var raw struct {
				Root     any
				Children map[string]any
			}
			libraryJSON(t, path, &raw)
			require.NoError(t, schema.Validate(raw.Root))
			for _, child := range raw.Children {
				require.NoError(t, schema.Validate(child))
			}
			fixture := newConsumerFixture(t)
			tenant, err := fixture.g.tenant(t.Context(), fixture.team)
			require.NoError(t, err)
			importDraft := func(d model.Definition, candidate *model.Definition) model.Definition {
				b := transferRequest{Mode: "import", Release: &release, Team: fixture.team, Project: "default", SourceID: d.ID, Version: d.Version, DestinationAction: "create", Candidate: candidate, Name: d.Name}
				var preview struct {
					Proposed model.Definition
					Problems []string
					Expected string
				}
				transferCall(t, fixture, "admin", fixture.team, "POST", "transfers/preview", b, 200, &preview)
				require.Empty(t, preview.Problems)
				b.Expected = preview.Expected
				b.ID = preview.Proposed.ID
				transferCall(t, fixture, "admin", fixture.team, "POST", "transfers/apply", b, 200, nil)
				return preview.Proposed
			}
			deps := map[string]model.Definition{}
			var mapped *model.Definition
			if len(release.Children) > 0 {
				var candidate model.Definition
				encoded, err := json.Marshal(release.Root)
				require.NoError(t, err)
				require.NoError(t, json.Unmarshal(encoded, &candidate))
				mapped = &candidate
				for _, child := range release.Children {
					draft := importDraft(child, nil)
					published, err := tenant.backend.Publish(draft.ID)
					require.NoError(t, err)
					deps[definition.DefinitionKey(published.ID, published.Version)] = published
					require.NoError(t, definition.VisitChildReferences(*mapped, func(step *model.Step) error {
						if step.DefinitionID == child.ID && step.Version == child.Version {
							step.DefinitionID = published.ID
							step.Version = published.Version
						}
						return nil
					}))
				}
			}
			draft := importDraft(release.Root, mapped)
			d, err := definition.Normalize(draft)
			require.NoError(t, err)
			var input map[string]any
			libraryJSON(t, filepath.Join(filepath.Dir(path), "sample-input.json"), &input)
			require.NoError(t, definition.ValidateInput(d.InputSchema, input))
			var expected map[string]any
			libraryJSON(t, filepath.Join(filepath.Dir(path), "expected-output.json"), &expected)
			suite := testsuite.WorkflowTestSuite{}
			env := suite.NewTestWorkflowEnvironment()
			env.RegisterWorkflow(engine.RunloomWorkflow)
			env.RegisterActivityWithOptions(activities.Compose, activity.RegisterOptions{Name: "runloom.compose"})
			env.RegisterActivityWithOptions(activities.Echo, activity.RegisterOptions{Name: "runloom.echo"})
			env.RegisterActivityWithOptions(func(context.Context, model.RunInput) error { return nil }, activity.RegisterOptions{Name: "runloom.internal.record_run"})
			env.RegisterActivityWithOptions(func(_ context.Context, p map[string]any) (map[string]any, error) {
				content := "Sample reply"
				data := map[string]any{}
				switch p["_runloom_step_id"] {
				case "ai-summary":
					content = "Access requested for Avery in Engineering."
				case "triage":
					data["label"] = "outage"
				case "briefing":
					data["summary"] = "Quick delivery, damaged box."
				case "tone-check":
					data["sentiment"] = "mixed"
				case "check":
					data = map[string]any{"label": "supported", "reason": "Matches the policy."}
				case "draft":
					if release.Root.ID == "generator-evaluator" {
						content = "Return within 14 days with a receipt."
					} else {
						content = "Maintenance is scheduled for Sunday from 01:00 to 02:00 UTC."
					}
				case "reply":
					content = "Please share the order number so we can check available options."
				case "invoice":
					if err := json.Unmarshal([]byte(`{"invoice_id": "NV-204", "total": 142.5, "currency": "USD"}`), &data); err != nil {
						return nil, err
					}
				case "actions":
					content = "Mira — prepare demo — Friday\nDev — book room — unspecified"
				case "order":
					if err := json.Unmarshal([]byte(`{"sku": "HG-8", "units": 12, "city": "Pune"}`), &data); err != nil {
						return nil, err
					}
				case "label":
					if err := json.Unmarshal([]byte(`{"label": "billing", "reason": "Receipt request"}`), &data); err != nil {
						return nil, err
					}
				case "summary":
					if err := json.Unmarshal([]byte(`{"summary": "Saturday opening moves to 9.", "key_points": ["Sunday is unchanged."]}`), &data); err != nil {
						return nil, err
					}
				default:
					return nil, fmt.Errorf("missing model fixture for %v", p["_runloom_step_id"])
				}
				return map[string]any{"content": content, "data": data, "hitl_required": false, "hitl_reason": ""}, nil
			}, activity.RegisterOptions{Name: "runloom.llm"})
			for i, step := range d.Steps {
				if step.Type == "approval" && step.ReviewGroup != "" {
					var lease string
					for offset, op := range []string{"claim", "approve"} {
						env.RegisterDelayedCallback(func() {
							cmd := model.ReviewCommand{TaskID: step.ID + ":1", Actor: "reviewer", Group: step.ReviewGroup, Operation: op}
							if op == "approve" {
								cmd.Lease = lease
								cmd.Values = map[string]any{"amount": float64(100), "category": "Incorrect charge", "explanation": "Corrected to purchase order total."}
							}
							env.UpdateWorkflow("review-task", op, &testsuite.TestUpdateCallback{
								OnReject: func(err error) { t.Error(err) }, OnComplete: func(value any, err error) {
									require.NoError(t, err)
									result := value.(model.ReviewResult)
									require.True(t, result.Applied, "%+v", result)
									lease = result.ClaimUntil
								}}, cmd)
						}, time.Duration(i+1+offset)*time.Minute)
					}
				} else if step.Type == "approval" {
					env.RegisterDelayedCallback(func() {
						env.SignalWorkflow("approval", model.ApprovalDecision{StepID: step.ID, Approved: true, Actor: "reviewer"})
					}, time.Duration(i+1)*time.Minute)
				}
				if step.Type == "pause" {
					env.RegisterDelayedCallback(func() { env.SignalWorkflow("resume", model.WorkflowEvent{StepID: step.ID, Actor: "operator"}) }, time.Duration(i+1)*time.Minute)
				}
				if step.Type == "signal" {
					env.RegisterDelayedCallback(func() {
						env.SignalWorkflow("signal", model.WorkflowEvent{SignalName: step.SignalName, Payload: map[string]any{"count": 3}})
					}, time.Duration(i+1)*time.Minute)
				}
				if step.Type == "callback" {
					env.RegisterDelayedCallback(func() {
						env.SignalWorkflow("callback", model.WorkflowEvent{StepID: step.ID, Payload: map[string]any{"status": "ready"}})
					}, time.Minute)
				}
			}
			env.ExecuteWorkflow(engine.RunloomWorkflow, model.RunInput{TeamID: "examples", Definition: d, Definitions: deps, Input: input})
			require.NoError(t, env.GetWorkflowError())
			var result model.RunResult
			require.NoError(t, env.GetWorkflowResult(&result))
			require.Equal(t, expected, result.Output)
		})
	}
}
