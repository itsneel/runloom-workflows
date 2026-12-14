# Two-stage expense approval

Collect manager and finance decisions in order. A rejection ends the request.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. As a team administrator in Runloom Studio, choose **Import release**, open [workflow.json](workflow.json), select **Import as new workflow**, and check the workflow name. Choose **Preview changes**, resolve any problems and choose **Save draft**.

2. Open the draft. Choose **Test workflow** and supply [sample-input.json](sample-input.json). Approve both steps. Retry with a rejection to see the blocking stage. Each gate expires after 24 hours. No payment is made.

3. Compare the result with [expected-output.json](expected-output.json). The example shows the successful path. If a test fails, inspect the failed step, correct its input or configuration and start a new test.

[Compatibility and contribution guide](../../CONTRIBUTING.md)
