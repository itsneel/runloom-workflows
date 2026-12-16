# Submit a workflow

1. Fork the library and create a branch. Put one self-contained release in `community/<unique-id>/`. Copy the six files from [Deployment approval](devops/deployment-approval/). Set your GitHub handle as author, use category `community`, and use a new lowercase ID. Keep the release version and metadata in sync.
2. Export a published release. Set `source_team` to `runloom-examples`. Replace private data, endpoints, prompts and account identifiers with synthetic examples. Review every child, screenshot and sample. Remove credentials, even from headers, URLs and embedded code.
3. Include an actual canvas preview, a working input and an illustrative output. Explain setup, permissions, outbound calls, model charges, approvals, recovery and any actions that change data. Test in an isolated project. State which Runloom revision you used.
4. Run `python3 scripts/catalog.py`. Check the resulting catalogue diff. Run `bash scripts/test.sh /path/to/runloom` with Go and the vendored [Runloom v0.3.0 reference revision](https://github.com/itsneel/runloom/tree/bbdece0f42b10e6688521458411130d1a5d24062). Add deterministic activity fixtures for new integrations in [the import test](scripts/library_test.go). Keep live credentials out of tests.
5. Open a pull request with your test results and any limitations. A maintainer should review permissions, data flows, prompt content, code, identifiers, attribution and external effects before merging. Automated pattern checks only catch some credentials. Submit only material you can distribute under the [Apache License 2.0](LICENSE).

## Compatibility

The initial examples use workflow schema 1.0 and release format v1. Validation checks schema, sample input, pinned children, Studio preview and apply, then runs the workflow in the Temporal Go SDK test environment with synthetic signals, simulated model responses and a simulated order API. The execution ID examples require Runloom 0.3.0 or later. Use the release pinned in the validation workflow when running these tests. This verifies the sample path. A live model may produce a different answer. Check your installation’s model capabilities before running a test.

## Pull request review

Open a pull request against `master`. The [code owner](.github/CODEOWNERS) reviews every path, including the catalogue and GitHub Actions configuration. Keep your branch up to date and wait for the **import** check to pass. New commits dismiss stale approvals. Address feedback and request a fresh review after pushing changes.

The [branch rules](.github/rulesets/owner-review.json) cover `master` and `release`. They require one code owner approval and the GitHub Actions import check, restrict force pushes and deletion, and allow an explicit bypass for the repository owner, @itsneel. Use squash or rebase to merge. GitHub deletes merged head branches when eligible.

Follow the [code of conduct](CODE_OF_CONDUCT.md). Report sensitive issues through the [security policy](SECURITY.md).
