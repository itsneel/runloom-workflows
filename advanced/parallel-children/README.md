# Parallel child workflows

Run two instances of one pinned greeting workflow and join their replies.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. As a team administrator, open **Import release**, load [workflow.json](workflow.json) and select **Greeting worker** under **Packaged workflow**. Preview, save the child draft and publish it. Copy its generated definition ID and published version. Use the updated child packaged here because it returns execution details.

2. Import the same file again and select **Parallel child workflows**. Choose **Preview changes**, then **Map references in JSON**. Replace both `definition_id` values with the new child definition ID and set each child step’s `version` to the published version. Preview again and choose **Save draft**.

3. Open the draft. Choose **Test workflow** and supply [sample-input.json](sample-input.json). Both greetings wait five seconds in parallel.

4. Compare the result with [expected-output.json](expected-output.json). The example shows the successful path. If a test fails, inspect the failed step, correct its input or configuration and start a new test.

## Compare the executions

Use Runloom 0.3.0 or later. The `customer` and `reviewer` fields still contain the greetings. Check the IDs in your own result using these relationships.

| Field | What to verify |
| --- | --- |
| `execution` | The parent’s `workflow_id` equals its `root_workflow_id`. |
| `child_executions.customer` | The customer child has its own `workflow_id` and `run_id`. Its `root_workflow_id` equals the parent’s `workflow_id`. |
| `child_executions.reviewer` | The reviewer child has a third distinct `workflow_id` and `run_id`. Its `root_workflow_id` points to the same parent. |

Both child steps reference the same published definition. Each invocation gets a separate execution. The IDs in the example output are illustrative.

[Compatibility and contribution guide](../../CONTRIBUTING.md)
