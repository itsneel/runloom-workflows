# Parallel child workflows

Run two instances of one pinned greeting workflow and join their replies.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. As a team administrator, open **Import release**, load [workflow.json](workflow.json) and select **Greeting worker** under **Packaged workflow**. Preview, save the child draft and publish it. Copy its generated workflow ID and published version.

2. Import the same file again and select **Parallel child workflows**. Choose **Preview changes**, then **Map references in JSON**. Replace both `definition_id` values with the new child ID and set each child step’s `version` to the published version. Preview again and choose **Save draft**.

3. Open the draft. Choose **Test workflow** and supply [sample-input.json](sample-input.json). Both greetings wait five seconds in parallel.

4. Compare the result with [expected-output.json](expected-output.json). The example shows the successful path. If a test fails, inspect the failed step, correct its input or configuration and start a new test.

[Compatibility and contribution guide](../../CONTRIBUTING.md)
