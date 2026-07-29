# Release procedure

App releases keep the existing immutable tag-driven delivery chain. A valid `vMAJOR.MINOR.PATCH` tag on `master` triggers `.github/workflows/release.yml`, which verifies the source, builds six CLI archives, publishes the multi-architecture GHCR image, and creates the GitHub Release.

## 1. Prepare a release PR

1. Confirm the target changes are already represented by focused commits/PRs.
2. If Core changed, commit and push Core first, then update `core.ref` in `.release-automation.yml` to its full 40-character SHA.
3. Run `make check` using the clean pinned Core checkout.
4. Open a PR whose title follows Conventional Commits, for example `chore(release): pin Core revision for v1.11.0`.
5. Merge only after the required CI checks pass.

## 2. Validate and tag

From an up-to-date, clean `master`:

```bash
git switch master
git pull --ff-only origin master
make release-check
git tag -s v1.11.0 -m "Release v1.11.0"
git push origin v1.11.0
```

`make release-check` requires a running Docker engine. On WSL with Docker Desktop, start Docker Desktop and enable integration for the current distribution before running it.

If signed tags are not configured yet, use an annotated tag (`git tag -a`) and configure signing before a later release. Never reuse, move, or force-push a release tag.

## 3. Monitor and verify

When GitHub CLI authentication is available:

```bash
make monitor-release
```

Verify that the release contains:

- six platform archives;
- `SHA256SUMS`;
- `BUILD-PROVENANCE.txt` with the App and Core commits;
- the expected `ghcr.io/fengyi-cs/bilibili-danmu-robot` tags.

Do not retry a deterministic test/build failure. Fix it on a branch, merge the fix through CI, and create a new patch version. Only rerun an existing job for a demonstrated transient network or service failure.
