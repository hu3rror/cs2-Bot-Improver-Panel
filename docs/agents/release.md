# Releases

Pushing a `v*` tag runs `.github/workflows/release.yml`. The tag must match the `version` in `mygo.json` with a `v` prefix.

The workflow creates a draft GitHub Release with generated notes. Then it builds Windows (`windows/amd64`) and Linux (`linux/amd64`) with `go tool mygo build -platform <platform> -version "$GITHUB_REF_NAME" -upload` using the `MYGO_UPDATER_PRIVATE_KEY` secret. The Windows build uploads its tarball, NSIS installer, `install.ps1`, update manifest, and `SHA256SUMS`; the Linux build uploads its tarball, deb, rpm, AppImage, `install.sh`, update manifest, and `SHA256SUMS`. A final job downloads the Linux build artifact with `PKGBUILD` and its icon sources, adds their SHA-256 sums to `SHA256SUMS`, and uploads `PKGBUILD`, `cs2bi-panel-256x256.png`, and `cs2bi-panel-512x512.png`. The release stays a draft until a maintainer edits and publishes it.

## Verification before release

Run `.agents/skills/verify-cs2-panel/scripts/verify-release.sh` and record the full test pass/fail/skip counts, packaged notice check, and headless component/legacy flow results. Real in-game behavior is validated manually with `docs/manual-cs2-validation.md`; keep its real-CS2 results unverified until a human executes the checklist.

## Release steps

1. Bump `version` in `mygo.json` and the expected panel version in `updates_test.go`. Commit as `chore(release): vX.Y.Z`.
2. Add a top `## X.Y.Z` section to `CHANGELOG.md`. Commit as `docs: add X.Y.Z changelog notes`.
3. Create a signed annotated tag on the changelog commit: `git tag -a vX.Y.Z -m "vX.Y.Z"`. Do not bypass `tag.gpgsign=true`.
4. After per-turn user confirmation, push `main` and the tag: `git push origin main` and `git push origin refs/tags/vX.Y.Z`.
5. Wait for the Release workflow to succeed. Verify the draft release has all assets.
6. Replace the draft's generated notes with categorized English notes (Highlights / Features / Fixes / Docs & Chore / Full Changelog) per the `write-release-notes` skill. After user confirmation, publish the draft.

The published `v0.2.0` release is the reference precedent. `v0.1.0` stayed a draft.
