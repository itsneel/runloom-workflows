# Invoice extraction and approval

Extract the invoice number, total and currency from text for a reviewer.

![Workflow canvas](preview.png)

## Try it in Runloom Studio

1. As a team administrator in Runloom Studio, choose **Import release**, open [workflow.json](workflow.json), select **Import as new workflow**, and check the workflow name. Choose **Preview changes**, resolve any problems and choose **Save draft**.

2. Configure the worker’s model endpoint (`RUNLOOM_LLM_BASE_URL`), default model (`RUNLOOM_LLM_DEFAULT_MODEL`) and API key file (`RUNLOOM_LLM_API_KEY_FILE`). Testing sends input to the configured provider and can incur charges. This sample uses 1 model step(s). Use synthetic data.

3. Open the draft. Choose **Test workflow** and supply [sample-input.json](sample-input.json). Inspect the model output and approve the review to reproduce the example. Rejection or a 24-hour timeout returns approved=false. This workflow only records the decision.

4. Compare the result with [expected-output.json](expected-output.json). Model responses vary. Check the fields and review flags. If a test fails, inspect the failed step, correct its input or configuration and start a new test.

[Compatibility and contribution guide](../../CONTRIBUTING.md)
