# Contribution and delivery workflow

This repository uses a small, traceable trunk-based workflow. `master` is always expected to be releasable; normal work happens on short-lived branches and enters `master` through a pull request.

## One-time local setup

Use native Linux tools when the checkout lives in WSL. Windows `go.exe` and `node.exe` are not supported for a repository stored under the WSL filesystem.

```bash
# Install mise first if needed: https://mise.jdx.dev/
./scripts/bootstrap-dev.sh
mise exec -- make check-fast
```

The bootstrap command installs the runtimes and validation tools pinned by `mise.toml`, restores frontend dependencies with the frozen lockfile, and enables the repository Git hooks. GitHub CLI is optional for release monitoring and remains user-local; install it separately, then use `gh auth login` or a shell-provided `GH_TOKEN`, never a tracked token file.

## Branches and pull requests

- Start from an up-to-date `master`.
- Use `feat/<topic>`, `fix/<topic>`, `refactor/<topic>`, `docs/<topic>`, or `chore/<topic>`.
- Agent-created branches may use `codex/<topic>` but follow the same PR requirements.
- Keep one user-visible outcome or infrastructure concern per PR.
- Prefer squash merge. The PR title becomes the final commit subject.
- Delete the branch after merge.
- Do not force-push, delete, or commit directly to `master`.

Recommended branch protection for `master`:

- require a pull request before merging;
- require the `CI / Verify` and `CI / Browser E2E` checks;
- require the `CI / PR title` check;
- require branches to be up to date;
- block force pushes and branch deletion;
- use squash merging and automatically delete merged branches.

## Commit and PR titles

Use Conventional Commits:

```text
<type>(<scope>): <specific outcome>
```

Allowed types are `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `build`, `ci`, `chore`, and `revert`.

Good examples:

```text
feat(behavior-profile): validate cron expressions
fix(api): preserve bot identity after QR login
ci(release): verify source before publishing artifacts
```

Avoid vague descriptions such as `improve configuration`, `update code`, `fix bugs`, or task-number-only subjects. Keep the subject at 72 characters or fewer and describe the result, not the editing process.

Commits should be reviewable and reversible. Separate behavior changes, mechanical refactors, generated files, and release metadata when they can stand independently.

## Validation levels

```bash
make check-fast      # before a small commit or push
make check           # before opening/updating a PR
make release-check   # before creating a release tag
```

`make check-fast` is also run by the pre-push hook. Full logs are written under `.tmp/preflight/`; report the failing step and log path instead of repeatedly rerunning the entire suite.

`make release-check` additionally requires a clean synchronized `master` and a running Docker engine. On WSL, either enable Docker Desktop's WSL integration or install a native Docker-compatible engine; the script can discover the standard Docker Desktop CLI location.

Use `make monitor-ci` or `make monitor-release` to watch the latest GitHub Actions run. Monitoring is bounded to 30 minutes, writes failed-step logs under `.tmp/gha/`, and never retries a job automatically.

When App code uses the sibling Core checkout, `scripts/check-core-ref.sh` requires Core HEAD to match `.release-automation.yml` and requires a clean Core worktree. Update the pinned Core SHA intentionally in its own traceable change.

## Version and release policy

- Git tags are the App version source of truth.
- Use immutable annotated tags matching `vMAJOR.MINOR.PATCH`.
- Only tag a commit on `master` after required CI checks pass.
- Never move or replace a published tag.
- Update the pinned Core SHA before the release when Core changes are required.
- The existing tag-triggered Release workflow builds CLI archives, the GHCR image, checksums, and the GitHub Release.

The App and Core repositories are private. CI checkout of Core requires the existing `GH_PAT` secret with read-only access to the Core repository. Do not place PAT values in workflow files, examples, or local tracked configuration.
