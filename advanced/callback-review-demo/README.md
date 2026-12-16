# Callback and review

Prepare an access request, wait for a provisioning callback, pause for an operator, then wait for documents and manager approval. This example records the decision without granting access.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. Ask a team administrator to [import the release](../../README.md#import-a-release) from [workflow.json](workflow.json). Check the webhook path and configure the default model before testing. A test sends the request to your model provider and may incur charges. Use synthetic data.
2. Choose **Test workflow** with [sample-input.json](sample-input.json). After the summary and five-second wait, deliver the callback to step `provisioning-callback` for `provisioning.ready` with `{"status":"ready"}`.
3. Resume the review pause, send the named signal `documents.ready` with `{"count":3}` and approve the manager request. Compare the result with [expected-output.json](expected-output.json). The simulated summary can differ from a live response.
4. A missed callback or signal fails the run after 24 hours. Approval times out as a rejection after 24 hours. Check the waiting step and start a new test if the run has ended.

## Follow the same execution

Use Runloom 0.3.0 or later. Save the `workflow_id` and `run_id` from the start response. The final `execution` object includes both IDs and `root_workflow_id`. The callback, manual resume, signal and approval all belong to the same execution. Compare its `run_id` with the one you saved, even if the same employee has several active requests. For this top-level example, `root_workflow_id` matches `workflow_id`.

The [library test](../../scripts/library_test.go) uses the [reference revision](../../CONTRIBUTING.md#compatibility) with a simulated model and synthetic events.
