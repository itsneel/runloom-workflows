# Runloom workflows

[![Apache License 2.0](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE) [![Validate workflow library](https://github.com/itsneel/runloom-workflows/actions/workflows/validate.yml/badge.svg?branch=master)](https://github.com/itsneel/runloom-workflows/actions/workflows/validate.yml)

Download a workflow, import it into [Runloom Studio](https://github.com/itsneel/runloom) and try it with the included sample data. Each folder contains a versioned release, a canvas preview, setup instructions and example input and output.

**Start without an AI provider** with [Deployment approval](devops/deployment-approval/). For a first AI workflow, try [Document summary](ai/document-summary/).

## Import a release

1. Choose a guide below. Download its JSON file using the download button on GitHub. For offline use, download the repository ZIP and extract it first.
2. As a team administrator, open **Import release** in Runloom Studio. Select the example’s `workflow.json`, choose **Import as new workflow** and select your destination project.
3. Choose **Preview changes**. Resolve missing requirements, review the proposed workflow and choose **Save draft**. The [parallel child example](advanced/parallel-children/) requires an additional child publish and mapping step.
4. Use **Test workflow** with the folder’s `sample-input.json`. Compare the result with `expected-output.json`. Publish the draft only when you want a release in your own installation.

The two callback examples, parallel child workflows and idempotent order submission use [Runloom 0.3.0](https://github.com/itsneel/runloom/releases/tag/v0.3.0) execution IDs. The IDs in their expected outputs are illustrative. To try updated examples in an existing installation, import them as new drafts or preview an upgrade. Importing a release leaves previously published versions unchanged.

Use synthetic data. AI tests send text to your configured model provider and may incur charges. The [order example](integrations/idempotent-order/) sends a real POST after you configure a destination. Use a sandbox that supports idempotency.

## Browse the library

| Guide and preview | Purpose | Release |
|---|---|---|
| [Callback and review](advanced/callback-review-demo/) | Trace a request through a callback, pause, signal and approval using its execution IDs. | [JSON](advanced/callback-review-demo/workflow.json) |
| [Parallel child workflows](advanced/parallel-children/) | Compare two child executions with their parent and shared root workflow ID. | [JSON](advanced/parallel-children/workflow.json) |
| [Content drafting and review](ai/content-review/) | Prepare a short announcement and collect editorial approval before use. | [JSON](ai/content-review/workflow.json) |
| [Document summary](ai/document-summary/) | Condense a document into a brief and key points. | [JSON](ai/document-summary/workflow.json) |
| [Email classification](ai/email-classification/) | Categorize a message and explain the label. | [JSON](ai/email-classification/workflow.json) |
| [Invoice extraction and approval](ai/invoice-review/) | Extract the invoice number, total and currency from text for a reviewer. | [JSON](ai/invoice-review/workflow.json) |
| [Meeting action items](ai/meeting-actions/) | Identify action owners and deadlines in meeting notes. | [JSON](ai/meeting-actions/workflow.json) |
| [Structured order extraction](ai/order-extraction/) | Turn a purchase request into typed order fields. | [JSON](ai/order-extraction/workflow.json) |
| [Support ticket routing](ai/support-routing/) | Route outages to incident triage and other requests to the service desk. Uncertain results go to review. | [JSON](ai/support-routing/workflow.json) |
| [Generator and evaluator](ai-patterns/generator-evaluator/) | Check a generated answer against its original source with a second model call. | [JSON](ai-patterns/generator-evaluator/workflow.json) |
| [Human review of an AI reply](ai-patterns/human-review/) | Draft a response to a customer and record an explicit human decision. | [JSON](ai-patterns/human-review/workflow.json) |
| [Parallel text analysis](ai-patterns/parallel-analysis/) | Combine an independent summary and sentiment assessment of the same feedback. | [JSON](ai-patterns/parallel-analysis/workflow.json) |
| [Greeting example](basics/greeting-example/) | Return a local greeting with a name from the input. | [JSON](basics/greeting-example/workflow.json) |
| [Employee onboarding checklist](business/employee-onboarding/) | Prepare IT and mentoring tasks in parallel after manager approval. | [JSON](business/employee-onboarding/workflow.json) |
| [Invoice discrepancy review](business/invoice-review-example/) | Route mismatched totals to a review group. | [JSON](business/invoice-review-example/workflow.json) |
| [Two-stage expense approval](business/expense-approval/) | Collect manager and finance decisions in order. A rejection ends the request. | [JSON](business/expense-approval/workflow.json) |
| [Deployment approval](devops/deployment-approval/) | Record a release decision against a specific build and environment. | [JSON](devops/deployment-approval/workflow.json) |
| [Idempotent order submission](integrations/idempotent-order/) | Retry a single order POST with the same Idempotency-Key after a lost response. | [JSON](integrations/idempotent-order/workflow.json) |
| [Webhook and asynchronous callback](integrations/webhook-callback/) | Match a callback to the job and workflow execution that received it. | [JSON](integrations/webhook-callback/workflow.json) |

## Build on these examples

The [catalogue](catalog.json) includes the author, category, setup notes, model step count and SHA-256 digests of each release and its sample input. To suggest another example, follow the [contribution guide](CONTRIBUTING.md). The import tests simulate model responses and the order API. They run without provider keys.

Released under the [Apache License 2.0](LICENSE). The greeting child adapts [Runloom’s parallel greeting](https://github.com/itsneel/runloom/blob/3718f0b96de7cd21095f7d362415632862fbb3ac/examples/parallel-greeting.json) with a new name, identifier and published version.
