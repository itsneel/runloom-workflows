# Webhook and asynchronous callback

Accept a job ID and wait up to one hour for its external result.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. As a team administrator in Runloom Studio, choose **Import release**, open [workflow.json](workflow.json), select **Import as new workflow**, and check the workflow name. Choose **Preview changes**, resolve any problems and choose **Save draft**.

2. Open the draft. Choose **Test workflow** and supply [sample-input.json](sample-input.json). While waiting, deliver a callback to this run at step `result` with key `job.ready` and payload `{"status":"ready"}`. A timeout fails the run. The published trigger uses POST on the configured webhook path.

3. Compare the result with [expected-output.json](expected-output.json). The example shows the successful path. If a test fails, inspect the failed step, correct its input or configuration and start a new test.

[Compatibility and contribution guide](../../CONTRIBUTING.md)
