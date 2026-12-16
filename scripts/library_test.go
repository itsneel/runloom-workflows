package api

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/itsneel/runloom/workflows/internal/activities"
	"github.com/itsneel/runloom/workflows/internal/definition"
	"github.com/itsneel/runloom/workflows/internal/engine"
	"github.com/itsneel/runloom/workflows/internal/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func libraryJSON(t *testing.T, path string, dest any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, dest))
}

// The sandbox records the order but loses its first reply. A repeated key
// must recover that order without creating a second one.
type orderSandbox struct {
	mu       sync.Mutex
	requests []model.HTTPRequest
	orders   map[string]string
}

func (s *orderSandbox) submit(_ context.Context, in model.HTTPActivityInput) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := in.Request
	s.requests = append(s.requests, r)
	key := r.Headers["Idempotency-Key"]
	if _, exists := s.orders[key]; !exists {
		s.orders[key] = fmt.Sprintf("order-%d", 42+len(s.orders))
		return nil, fmt.Errorf("simulated lost response after order creation")
	}
	return map[string]any{"status_code": 201, "body": map[string]any{"order_id": s.orders[key]}}, nil
}

// Check the illustrative IDs before substituting the actual execution IDs.
func bindExecution(t *testing.T, sample any, id workflow.Execution, rootID string) {
	t.Helper()
	fields, ok := sample.(map[string]any)
	require.True(t, ok)
	require.NotEmpty(t, fields["workflow_id"])
	require.NotEmpty(t, fields["run_id"])
	require.NotEmpty(t, fields["root_workflow_id"])
	fields["workflow_id"], fields["run_id"], fields["root_workflow_id"] = id.ID, id.RunID, rootID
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
			var expected any
			libraryJSON(t, filepath.Join(filepath.Dir(path), "expected-output.json"), &expected)
			suite := testsuite.WorkflowTestSuite{}
			env := suite.NewTestWorkflowEnvironment()
			env.RegisterWorkflow(engine.RunloomWorkflow)
			var rootExecution workflow.Execution
			run := func(ctx workflow.Context, in model.RunInput) (model.RunResult, error) {
				rootExecution = workflow.GetInfo(ctx).WorkflowExecution
				return engine.RunloomWorkflow(ctx, in)
			}
			children := map[string]workflow.Execution{}
			env.SetOnChildWorkflowStartedListener(func(info *workflow.Info, _ workflow.Context, args converter.EncodedValues) {
				var in model.RunInput
				require.NoError(t, args.Get(&in))
				children[fmt.Sprint(in.Input["name"])] = info.WorkflowExecution
			})
			sandbox := &orderSandbox{orders: map[string]string{}}
			env.RegisterActivityWithOptions(sandbox.submit, activity.RegisterOptions{Name: "runloom.internal.http"})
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
						if release.Root.ID == "webhook-callback" {
							status, err := env.QueryWorkflow("status")
							require.NoError(t, err)
							var state model.RunState
							require.NoError(t, status.Get(&state))
							require.NotNil(t, state.WaitingCallback)
							require.Contains(t, state.WaitingCallback.Prompt, rootExecution.RunID)
							require.Contains(t, state.WaitingCallback.Prompt, input["job"])
						}
						env.SignalWorkflow("callback", model.WorkflowEvent{StepID: step.ID, Payload: map[string]any{"status": "ready"}})
					}, time.Minute)
				}
			}
			env.ExecuteWorkflow(run, model.RunInput{TeamID: "examples", Definition: d, Definitions: deps, Input: input})
			require.NoError(t, env.GetWorkflowError())
			var result model.RunResult
			require.NoError(t, env.GetWorkflowResult(&result))
			require.NotEmpty(t, rootExecution.RunID)
			switch release.Root.ID {
			case "webhook-callback", "callback-review-demo", "parallel-children":
				want := expected.(map[string]any)
				bindExecution(t, want["execution"], rootExecution, rootExecution.ID)
				if release.Root.ID == "parallel-children" {
					require.Len(t, children, 2)
					seen := map[string]bool{rootExecution.RunID: true}
					for _, role := range []string{"customer", "reviewer"} {
						child, ok := children[input[role].(string)]
						require.True(t, ok)
						require.NotEmpty(t, child.RunID)
						require.False(t, seen[child.RunID])
						seen[child.RunID] = true
						bindExecution(t, want["child_executions"].(map[string]any)[role], child, rootExecution.ID)
					}
				}
			case "idempotent-order":
				key := "create-order-" + rootExecution.RunID
				require.Len(t, sandbox.requests, 2)
				require.Len(t, sandbox.orders, 1)
				for _, request := range sandbox.requests {
					require.Equal(t, "POST", request.Method)
					require.Equal(t, "https://orders.example.invalid/v1/orders", request.URL)
					require.Equal(t, key, request.Headers["Idempotency-Key"])
					require.Equal(t, input, request.Body)
				}
				want := expected.(map[string]any)
				require.Equal(t, "create-order-"+want["run_id"].(string), want["idempotency_key"])
				want["run_id"], want["idempotency_key"] = rootExecution.RunID, key
			}
			require.Equal(t, expected, result.Output)
		})
	}
}
