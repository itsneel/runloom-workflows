# Deployment approval

Record a release decision against a specific build and environment.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. As a team administrator in Runloom Studio, choose **Import release**, open [workflow.json](workflow.json), select **Import as new workflow**, and check the workflow name. Choose **Preview changes**, resolve any problems and choose **Save draft**.

2. Open the draft. Choose **Test workflow** and supply [sample-input.json](sample-input.json). Approve within 24 hours for the sample result. Rejection or timeout returns false. No deployment runs.

3. Compare the result with [expected-output.json](expected-output.json). The example shows the successful path. If a test fails, inspect the failed step, correct its input or configuration and start a new test.

[Compatibility and contribution guide](../../CONTRIBUTING.md)
