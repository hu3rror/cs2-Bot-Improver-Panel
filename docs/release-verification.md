# Release verification record — issue #45

Last automated run: 2026-12-29 on branch `feat/local-skin-plugin`, executing:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-release.sh
```

## Automated test suite

Command: `go test ./... -count=1 -v`

- Exit code: `0`
- Top-level tests: `pass=394`, `fail=0`, `skip=0`
- Subtests: `subtest_pass=260`, `subtest_fail=0`, `subtest_skip=0`

The run also passed `go vet ./...`, `go build ./...`, and `go build -tags e2e ./...`. Evidence: `/tmp/cs2bi-verify/release-evidence/test-summary.txt`, `go-test.log`, and `go-checks.log`.

## Packaged payload and third-party notices

`go tool mygo build` produced both `linux/amd64` and `windows/amd64` packages with version from `mygo.json` (`0.8.0`). For both packages:

- `THIRD_PARTY_NOTICES.md` matches the repository copy byte-for-byte (SHA-256 `6d3c5d274489fa4521487e3919cc1ca7698b6108c0c4775218fb2eb1381779ce`) and contains the Valve Corporation notice plus Inventory Simulator MIT license and copyright notice.
- `License.txt` matches `internal/core/local_skin_plugin/License.txt` byte-for-byte (SHA-256 `6a86b76d8990a9ea81a839d4426971831e34a4413ce9aa50ad052b1c21e638c8`) and contains the MIT license and copyright notice.
- Each package contains its executable.

Evidence: `/tmp/cs2bi-verify/release-evidence/package-summary.txt`, `package-linux-build.log`, and `package-windows-build.log`.

## Isolated headless Panel flows

The harness drove the real `App` through the real `internal/core` component lifecycle service using synthetic fixtures in isolated instance directories.

Components profile (`/tmp/cs2bi-verify/release-components/evidence/`):

- Fresh profile startup (`components-online-local-skins.*`): UI, radio, and saved config follow `gameinfo.gi` Online without writing `gameinfo.gi` or launch options.
- Online enable blocking (`components-enable-blocked.*`): Plan A dialog shown, no plugin manifest or config written, mode unchanged.
- Bot mode plugin install (`components-bots-mode.*`, `components-bot-installed.*`): switch to Bot mode, enable succeeds, local-skin manifest enabled with upstream dependency, offline config with localhost URL and absolute runtime inventory path, runtime inventory present.
- Record editing (`components-record-saved.*`): saved record appears in `skins.json` and runtime inventory.
- Uninstall preserving records (`components-uninstall-dialog.*`, `components-uninstalled-complete.*`, `components-uninstalled-records-preserved.*`): plugin files/config/runtime inventory removed, `skins.json` preserved, Upstream manifest/runtime preserved.
- Online auto-uninstall (`components-online-auto-uninstalled.*`): enabled plugin removed on Online switch, records preserved.
- Upstream uninstall (`components-upstream-uninstall-dialog.*`, `components-upstream-uninstalled.*`, `components-upstream-uninstalled-page.*`): marker, owned files, and Upstream manifest removed.

Legacy profile (`/tmp/cs2bi-verify/release-legacy/evidence/`):

- Legacy Upstream adoption (`legacy-detected.*`, `legacy-adopt-dialog.*`, `legacy-adopted.*`): legacy marker detected, adoption dialog confirms missing originals, adoption reports success, marker and manifest removed, snapshot archive created.

## Real CS2 checks

All real-CS2 checks remain **UNVERIFIED** until a human executes `docs/manual-cs2-validation.md`. The headless run does not prove real plugin loading, in-game skin application, real network behavior, or Windows/Linux in-game behavior.

## Official runtime provenance

CounterStrikeSharp `v1.0.381` release assets from `roflmuffin/CounterStrikeSharp` were independently downloaded on 2026-12-29 and checked against the GitHub release asset SHA-256 digests:

- `counterstrikesharp-windows-1.0.381.zip` SHA-256 `7ca708482ba22ffb71084d160ef862dd9d95fa68b066836a2b7c495e76849e32` contains `addons/counterstrikesharp/bin/win64/counterstrikesharp.dll` SHA-256 `dba4ff1ac77816873dff4a17c9f1c4fd35cf08c9df4104cd3e7c73208bc12bb8`.
- `counterstrikesharp-linux-1.0.381.zip` SHA-256 `87c13df341639f733790913ff788582c70cd9172ae5bcd03740db1844b4f14131` contains `addons/counterstrikesharp/bin/linuxsteamrt64/counterstrikesharp.so` SHA-256 `0834ef4bf2f50c22b5bbe7501cc8c31d2e1893af7cc39c218f4942b6e8ee9a15`.

Linux runtime verification accepts only the official SHA-256; public ELF metadata strings are rejected. Windows verification accepts the official SHA-256 or PE version metadata.
