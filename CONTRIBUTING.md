# Contributing to TapePilot

Review the [architecture decisions](docs/adr/) and [development guide](docs/runbooks/development.md) before changing behavior. Keep changes focused and preserve recovery of completed archives with GNU tar, dd and mt-st. Use synthetic fixtures and simulator mode for development and CI.

Select Go from go.mod and Node from .node-version. Install the locked frontend dependencies with `make install`. Run `make test test-race lint build compose-check` before requesting review. Frontend browser acceptance uses `cd web && npm run test:e2e` with an available Chromium executable. The harness creates only its own private simulator fixture and refuses occupied test ports.

GitHub Actions runs these checks on standard Ubuntu 24.04 workers. Separate jobs exercise Chromium, Firefox and WebKit, the native review package, Compose and LAN lifecycles, and independent TAR recovery. Go and npm dependency audits block CI on their configured findings. The image jobs retain SBOMs and vulnerability reports for seven days. High or critical image matches produce warnings for release review. Scanner execution errors fail CI.

Behavior changes need unit, integration, failure-injection and recovery coverage. Describe the behavior change, commands run, results and limitations in the pull request. Use the independent reviewer cycle for changes to media contracts, write authority, resource ownership, persistence, restoration and authentication.

Preserve Go's standard-library-first architecture, the single SQLite owner/scheduler and the two-service deployment. Keep executable arguments fixed and request paths allowlisted. Every pipeline child, record write and close affects the result. Exact independent readback precedes successful managed publication.

Dependency changes preserve exact pins, lockfiles, notices and supported toolchain compatibility. Review advisories and actual redistribution terms. The project license still requires maintainer approval.

Physical tests require a separately authorized operator, confirmed drive identity, matching profile and sacrificial media. Capture real observations and retain incomplete or failed tests. Simulator results provide software evidence. Follow the qualification worksheet and release gates before proposing physical support or a release.
