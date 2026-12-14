# Submit a workflow

1. Fork the library and create a branch. Put one self-contained release in `community/<unique-id>/`. Copy the six files from [Deployment approval](devops/deployment-approval/). Set your GitHub handle as author, use category `community`, and use a new lowercase ID. Keep the release version and metadata in sync.
2. Export a published release. Set `source_team` to `runloom-examples`. Replace private data, endpoints, prompts and account identifiers with synthetic examples. Review every child, screenshot and sample. Remove credentials, even from headers, URLs and embedded code.
3. Include an actual canvas preview, a working input and an illustrative output. Explain setup, permissions, outbound calls, model charges, approvals, recovery and any actions that change data. Test in an isolated project. State which Runloom revision you used.
4. Run `python3 scripts/catalog.py`. Check the resulting catalogue diff. Run `bash scripts/test.sh /path/to/runloom` with Go and the vendored [Runloom reference revision](https://github.com/itsneel/runloom/tree/3718f0b96de7cd21095f7d362415632862fbb3ac). Add deterministic activity fixtures for new integrations in [the import test](scripts/library_test.go). Keep live credentials out of tests.
5. Open a pull request with your test results and any limitations. A maintainer should review permissions, data flows, prompt content, code, identifiers, attribution and external effects before merging. Automated pattern checks only catch some credentials. Submit only material you can distribute under the [Apache License 2.0](LICENSE).

## Compatibility

The initial examples use workflow schema 1.0 and release format v1. Validation checks schema, sample input, pinned children, Studio preview and apply, then runs the workflow in the Temporal Go SDK test environment with synthetic signals and simulated model responses. This verifies the sample path. A live model may produce a different answer. Check your installation’s model capabilities before running a test.
