# Idempotent order submission

A vendor can create an order even if the response never reaches Runloom. This example sends the same `Idempotency-Key` on each attempt so a vendor that supports this header can return the original order.

![Studio canvas showing a manual trigger and the Create order HTTP step](preview.png)

## Try it in Runloom Studio

1. Use Runloom 0.3.0 or later. Ask a team administrator to [import the release](../../README.md#import-a-release) from [workflow.json](workflow.json). The placeholder URL `https://orders.example.invalid/v1/orders` intentionally cannot receive orders.
2. In **Create order**, replace the URL with your HTTPS sandbox endpoint. It must accept a JSON body containing `sku` and `quantity`, deduplicate matching requests by `Idempotency-Key`, and return a successful JSON response containing `order_id`. If it needs authentication, configure a team secret in the node. Keep credentials out of the release and sample input.
3. Save the draft. **Test workflow** sends a real POST to the configured service and can create a sandbox order. Use [sample-input.json](sample-input.json) only with a test account. Avoid production endpoints.
4. To exercise retries, configure the sandbox to save the order and return HTTP 503 on the first request. On the next attempt it should return the stored order. Confirm the sandbox recorded two requests with identical keys and bodies and created one order. The node allows up to three attempts with a 15-second timeout per attempt.
5. Compare the result with [expected-output.json](expected-output.json). The sample shows a 201 response. Your order ID, status and execution ID may differ. If the run fails, check the sandbox for an existing order before starting another run.

## What the key protects

The header value is `create-order-${run.run_id}`. The prefix identifies this operation. The Temporal Run ID stays the same across activity retries. The provider must retain keys for the entire retry window and reject reuse with a different body.

A new test, a workflow-level retry or Continue-As-New gets a new Run ID and can create another order. If the same business order must survive separate executions, use a stable order identifier validated by your application instead. A Run ID alone does not authenticate the request.

The [library test](../../scripts/library_test.go) simulates a lost response and a deduplicated retry without calling an external service.
