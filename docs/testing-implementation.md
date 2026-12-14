# Adding Tests to Your PRs

## Requirements

All new contributors **MUST** add tests for their resources and have them pass before PRs can be merged.

## Test Structure

### Location
Place your tests in `testing/payloads/[resource_name]/`

### Naming Convention
- The folder name in `testing/payloads/` **MUST** match the resource name
- The resource folder in `internal/services/` **MUST** also match the resource name
- Example: `jamfpro_building` resource needs:
  - `testing/payloads/jamfpro_building/` folder
  - `internal/services/building/` folder

### Test Content
Each test folder should contain Terraform modules that will be executed automatically by the integration testing workflow.

## Automated Testing

Tests are run by the `provider-integration-test.yml` GitHub workflow on:
- A pull request, when a maintainer comments `/test` on it (see `pr-internal-checks.yml`). Nothing runs by itself. `/bypass` marks the internal checks as passed without running them
- A pull request from a fork, when a maintainer who has read the code comments `/test` and the full commit on it. `/bypass` needs the full commit there too
- Manual workflow dispatch

The workflow will:
1. Generate test targets based on changed files: a change under `internal/services/[name]/` or `testing/payloads/jamfpro_[name]/` targets `jamfpro_[name]`, and any other change under `internal/` or `testing/`, or to `go.mod`, `go.sum` or `main.go`, adds the targets in `testing/action_scripts/smoke_targets.txt`
2. Compile the provider binary once
3. Run one job for each target that has a folder in `testing/payloads/`, up to 5 at the same time. A job is named `Test jamfpro_[name]`, or `Smoke test jamfpro_[name]` when the target is there only because the pull request changes shared code. Each job downloads the binary, executes the Terraform modules of its target and cleans up the resources it made

The limit is 5 because each job makes one API call at a time and Jamf asks for no more than 5 connections at once. Only one run uses the sandbox at a time; a second run waits for the first.

On a pull request, the reply names the targets that were tested and the ones that have no test folder.

The run belongs to the default branch, so the pull request does not list its jobs. When the run ends, each test is added to the pull request's checks as a commit status named after its job, for example `Test jamfpro_building`, with a link to that job's log. `Internal checks` is still the one overall result, and the only one to require in a branch protection rule.

A pull request from a fork cannot change `testing/action_scripts/`: its internal checks fail and `/test` is refused. A maintainer has to make that change from a branch in this repository.

## Getting Started

1. Create your test folder: `testing/payloads/[your_resource_name]/`
2. Add your Terraform configuration files
3. Ensure your resource implementation exists in `internal/services/[resource_name]/`
4. Submit your PR - a maintainer starts the tests once they have read it
