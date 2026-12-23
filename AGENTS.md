# Terraform Provider for Linode - AI Agent Instructions

## Priorities

- **Stay within scope.** Solve only the requested problem. Preserve unrelated
  behavior, keep tests focused, and remove unnecessary changes. Fix unrelated
  issues only when they block the requested work. Never edit during read-only
  reviews or diagnoses.
- **Favor simplicity and maintainability.** Write readable, well-structured
  code. Reuse existing functionality and avoid unnecessary abstractions,
  overengineering, and speculative features.
- **Suggest follow-ups in chat.** For unrelated, non-blocking issues, propose
  separate PRs or tickets in chat. Do not implement or open them unless asked.

## Validation and Side Effects

- Start with `make PKG_NAME=instance test-unit` for one package or `make test-unit`
  for all provider packages. Use `*_unit_test.go` with `//go:build unit` for
  tests that do not call the API.
- **`make test` includes live smoke and integration tests.** Run live tests only
  with approval for billable resources, account changes, and cleanup. Export
  `LINODE_TOKEN` explicitly; the [Makefile](Makefile) does not load `.env`.
- Before either live target, verify the `E2E_SCRIPT` named in the Makefile is
  present and executable. An empty `e2e_scripts/` directory skips automatic
  initialization and breaks IP file generation. If needed, follow the
  [README](README.md): `git submodule update --init --recursive`.
- Select a live suite by build tag with `make TEST_SUITE=vpcsubnet test-int` or
  narrow it to one test with `make PKG_NAME=volume TEST_CASE=TestAccResourceVolume_basic_smoke test-int`.
  Check that the expected test ran, respect opt-in guards, and verify cleanup.
- `make lint` checks Go code. `make format` runs `golangci-lint fmt` and rewrites
  files; `make build` also runs it. Check for unrelated diffs. When testing a
  local provider, confirm Terraform's `dev_overrides` points to the directory
  containing the intended binary. A build alone does not verify which binary ran.

## Resource Implementation

- The provider combines SDKv2 and Plugin Framework. Prefer Framework for new
  work. Check registration in [framework_provider.go](linode/framework_provider.go)
  and [provider.go](linode/provider.go) before editing: a package such as
  [instance](linode/instance/) can have an SDKv2 resource and a Framework data source.
- Follow [volume](linode/volume/) for a new Framework package. Define schemas in
  `framework_schema_resource.go` or `framework_schema_datasource.go`, state
  models in `framework_models.go`, and operations in `framework_resource.go`
  or `framework_datasource.go`. Register the constructor in `Resources()` or
  `DataSources()` and update the matching docs under `docs/`.
- Reuse [shared helpers](linode/helper/) for base resources, conversions and plan
  modifiers. Use `github.com/hashicorp/go-set/v3` for sets. Access the Linode Go
  client through `r.Meta.Client` in Framework or `meta.(*helper.ProviderMeta).Client`
  in SDKv2.
- Use `tflog.Debug` for resource logging. `TF_LOG_PROVIDER=DEBUG` enables provider
  logs; `TF_LOG_PROVIDER_LINODE_REQUESTS=DEBUG` enables API request logging.
  Keep credentials and sensitive state out of logs and reports.
- Trace values from schema and plan through request expansion, API calls, and
  refresh. Distinguish unknown, null, and explicit zero or empty values. Send
  only appropriate writable fields and test both inclusion and omission.
- Follow the package's `Flatten*`, `Parse*`, and `CopyFrom` conventions. Use
  [KeepOrUpdate helpers](linode/helper/framework_data.go) when `preserveKnown`
  should retain known plan values. Check follow-up actions and final state, not
  just the first API response. Cover partial failures in multi-step updates.

## Acceptance Test Patterns

- Use `framework_resource_test.go` and `framework_datasource_test.go` for new
  Framework tests. Match the package build tags (typically `integration || <resource>`).
  Keep suite-specific setup and opt-in instructions near the tests, not in the
  repository README.
- Put HCL in `tmpl/*.gotf` and render named templates with
  `acceptance.ExecuteTemplate` from [tmpl/template.go](linode/volume/tmpl/template.go).
  Use `acceptance.NewRegionSelector` with the capabilities and availability
  required by the fixture, rather than hardcoding a region.
- Prefer `ConfigStateChecks` with `statecheck`, `tfjsonpath`, and `knownvalue`
  over legacy `Check` assertions. See [firewall tests](linode/firewall/framework_resource_test.go).
  Include update, refresh, and import checks where relevant. For account-wide
  settings, guard existing state and restore it even if destroy does not.

## Maintaining This File

If guidance is or becomes stale, report the evidence and propose a correction. Edit this file only with explicit user approval.
