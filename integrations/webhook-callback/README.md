# Webhook and asynchronous callback

Accept a job ID and wait up to one hour for its external result.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. As a team administrator in Runloom Studio, choose **Import release**, open [workflow.json](workflow.json), select **Import as new workflow**, and check the workflow name. Choose **Preview changes**, resolve any problems and choose **Save draft**.

2. Open the draft. Choose **Test workflow** and supply [sample-input.json](sample-input.json). When `result` is waiting for `job.ready`, deliver the payload `{"status":"ready"}` to that step. A timeout fails the run. The published trigger uses POST on the configured webhook path.

3. Compare the result with [expected-output.json](expected-output.json). The example shows the successful path. If a test fails, inspect the failed step, correct its input or configuration and start a new test.

## Match the callback to the execution

Use Runloom 0.3.0 or later. Record the `workflow_id` and `run_id` returned by the webhook start. The waiting prompt shows `${run.run_id}` alongside the supplied job ID. After delivery, compare the returned `execution.run_id` with the start response. The caller supplies `job` and the callback payload. Runloom supplies the execution IDs independently.

For a webhook start, a Studio editor or administrator can deliver the callback using the [Studio event API](https://github.com/itsneel/runloom/blob/v0.3.0/docs/studio-api.md#runs-and-workflow-events). Send `POST /api/v1/studio/runs/{workflow_id}/callbacks` with the Studio bearer token, team header and `{"step_id":"result","payload":{"status":"ready"}}`. A consumer service account can only deliver callbacks for its own runs and uses the `id` returned by consumer start. The Temporal Run ID alone grants no access.

[Compatibility and contribution guide](../../CONTRIBUTING.md)
