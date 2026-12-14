# Greeting example

Use a name from the test input to return a greeting. The workflow runs a local activity without a model or an external connection.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. Ask a team administrator to [import the release](../../README.md#import-a-release) from [workflow.json](workflow.json).
2. Choose **Test workflow** and use [sample-input.json](sample-input.json). Supply a nonempty name if validation fails.
3. Compare the result with [expected-output.json](expected-output.json). Change the name and start a new test to see it in the greeting.

The [library test](../../scripts/library_test.go) runs this example on the [reference revision](../../CONTRIBUTING.md#compatibility).
