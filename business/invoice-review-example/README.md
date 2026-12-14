# Invoice discrepancy review

Compare an invoice total with its purchase order and send only discrepancies to a reviewer. The workflow records the decision without sending a payment or calling a model.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. Ask a team administrator to [import the release](../../README.md#import-a-release) from [workflow.json](workflow.json). Assign a reviewer to the `finance` group or change the approval step to a group with a reviewer in your team.
2. Choose **Test workflow** with [sample-input.json](sample-input.json). The invoice total of 120 differs from the expected 100. This creates a task in the Review inbox. If the task is missing, check the group and reviewer membership.
3. As the assigned reviewer, claim the task. Change **Verified total** to 100, explain the correction, choose **Incorrect charge** and approve. Compare the result with [expected-output.json](expected-output.json).
4. To skip review, start another test with `amount` set to 100. The workflow returns `matched`.

The [library test](../../scripts/library_test.go) uses the [reference revision](../../CONTRIBUTING.md#compatibility) and simulates claiming and approving the task.
