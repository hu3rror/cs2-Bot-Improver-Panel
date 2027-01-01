---
name: verify-cs2-panel
description: Drive and prove behavior of the CS2 Bot Improver Panel desktop app in a headless, isolated instance. Use when changing panel UI, config handling, CS2 gameinfo/cfg edits, or before claiming a panel feature works.
---

# Verify CS2 Bot Improver Panel

The panel is a native desktop app (mygo, no DOM/WebView on Linux). Verification uses a build with the `e2e` tag, which swaps the desktop backend for mygo's fake desktop and exposes `mygo-automation`. Each run lives in its own directory with its own config, cache, runtime lock, and seeded CS2 fixture, so instances can run side by side. All commands below are run from the repo root.

`RUN_ID` is a name you choose with letters, digits, dot, underscore, or hyphen. Use the same ID for the whole run; examples use `proof1`.

## Launch

Build once per code change:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-panel.sh build
```

This writes `/tmp/cs2bi-verify/tools/cs2bi-panel-e2e` (repo source + `e2e` tag) and `/tmp/cs2bi-verify/tools/mygo-automation` built from the module's pinned mygo (`v1.0.0-beta.17`), plus `/tmp/cs2bi-verify/tools/verifyfixture` for synthetic CS2 fixture profiles.

Start a fresh instance:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-panel.sh start proof1 [baseline|components|legacy]
```

`start <run-id> [profile]` creates `/tmp/cs2bi-verify/proof1/instance/` with private `home`, `config`, `cache`, `runtime`, a seeded CS2 install under `home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo` (realistic `gameinfo.gi`, `pak01_dir.vpk`, three `cfg/my_bot_*_config.cfg`, `overrides/` bot profiles, `addons/counterstrikesharp/configs/core.json`), launches the app, and waits until `/tmp/cs2bi-verify/proof1/instance/automation.sock` exists. The default `baseline` profile has no Steam manifest, `userdata`/`localconfig.vdf`, installed patch, or pre-install backups. The `components` profile additionally seeds `steamapps/appmanifest_730.acf`, `steam.inf`, a Steam login, synthetic PE modules matching compatibility probes, the CounterStrikeSharp runtime file, and an `upstream-patch` component manifest owning a marker and the runtime. The `legacy` profile instead seeds a legacy patch marker and a synthetic e2e-only catalog at `<instance>/fixture/catalog.json` (passed through `CS2BI_E2E_CATALOG`) with no component manifest; the e2e build points catalog fetch at an unreachable localhost URL so it falls back to that seed catalog. Ready means the socket exists and `doctor` passes; the app opens on the language dialog on first run because config starts empty. Output prints the PID, socket, and evidence directory.

The default environment root is `/tmp/cs2bi-verify`; set `CS2BI_VERIFY_ROOT` to move it. Never launch `/tmp/cs2bi-verify/tools/cs2bi-panel-e2e` directly without the instance environment (`HOME`, `XDG_CONFIG_HOME`, `XDG_CACHE_HOME`, private mode-700 `XDG_RUNTIME_DIR`, and `MYGO_AUTOMATION` socket). `start` only refuses when the recorded PID is still alive.

## Doctor

Run this first whenever anything looks off:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-panel.sh doctor proof1
```

It is read-only for app state. It checks that the recorded PID is alive and is the e2e binary, the automation socket exists, `mygo-automation version` matches the module's mygo version, the seeded CS2 fixture is present, and the automation API can attach and list the `CS2 Bot Improver Panel` window. It uses its own `doctor-<run-id>` automation session and does not consume the driving session.

## Drive

Attach the driving session once per instance:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 open
```

All automation commands go through `auto`, which sets the instance environment and session:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot -i
```

Selectors are automation refs from the current snapshot (`@e9`), never role/name strings. Refs change after UI updates; take a fresh snapshot or use the ref from the line that just changed. To get a sidebar ref by label:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot -i | rg -N '"Customize"' | awk '{print $1}'
```

`press <@ref>` works on buttons, radios, checkboxes, switches, menu buttons, and sidebar `treeItem` rows. Use `press @eN --settle` to wait for the resulting frame. `fill <@ref> <text>` works on text fields; pressing Enter or moving focus commits fields wired to submit/blur.

`snapshot -i` lists only interactive controls. Use plain `snapshot` when text, selected counts, status lines, or toasts matter, and `wait --text <text>` for feedback that arrives after a frame.
On first run, dismiss the language dialog by pressing the `English` button ref (snapshot line `[button] "English"`); the `Start` page appears. Typical first actions:

- Switch mode: press the `@ref` of `Play against bots` or `Online mode` on `Start`, then confirm the `Mode changed` text and the `gameinfo.gi` side effect. Bot mode requires an installed Upstream patch; use the `components` or `legacy` profile.
- Navigate: press the sidebar tree item by label (`Start`, `Customize`, `Commands`, `Settings`). Inside Customize, press the subtab radio by label (`Rules`, `Local skins`, `Knife hotkey`, `Bot items`).
- Copy commands: press a `Copy ...` command button, then inspect the toast text. The headless backend has a clipboard stub; side-effect proof is the toast (`Copied. In CS2, press ~ to open the console, then Ctrl+V and Enter.` or `Could not copy`).

The automation CLI skills doc is available with `/tmp/cs2bi-verify/tools/mygo-automation skills`; command help is `mygo-automation help <command>`. Global flags such as `--session` must come after the subcommand (the wrapper already sets the session).

## Evidence

Evidence lives at `/tmp/cs2bi-verify/proof1/evidence/` (created by `start`, echoed by `evidence proof1`). Create per-feature subdirectories there.

Proof standards:

- Exercise the real user path: press the visible control (button, tree item, checkbox, field submit), not an internal setter or test-only endpoint.
- Capture the action and the resulting state, not only the final screen: a snapshot/diff after the action plus a `screenshot <file>.png` when the user-visible result matters.
- Verify side effects on disk alongside the UI. Read-only checks on the instance files are valid evidence:
  - config: `/tmp/cs2bi-verify/proof1/instance/config/CS2 Bot Improver Panel/config.json`
  - CS2 files: `/tmp/cs2bi-verify/proof1/instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/`
  - one-time edit backups: `/tmp/cs2bi-verify/proof1/instance/config/com.cs2botimprover.panel/backups/tmp/cs2bi-verify/proof1/instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/` (the seeded install path without its leading slash)
  - pre-install patch backups: `/tmp/cs2bi-verify/proof1/instance/config/com.cs2botimprover.panel/backups/upstream/` (absent in the seeded fixture)
- Record the feature ID and entry point with every artifact. Redirect snapshot output to a text file:
  ```bash
  .agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot -i > /tmp/cs2bi-verify/proof1/evidence/<feature>/<step>.txt
  .agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/<feature>/<step>.png
  ```
- If a journey is blocked by fixture state, record the exact command, the dialog/status shown, and the failed precondition; do not weaken the journey or claim a different entry point proves it.
- The fixture is minimal (synthetic bot profiles/cfg, no installed CS2 patch, no Steam manifest). Features that depend on a real CS2 install or patch manifest will show missing/disabled states; report that as fixture limitation unless you seed the dependency.

## Cleanup

```bash
.agents/skills/verify-cs2-panel/scripts/verify-panel.sh stop proof1
```

`stop` closes the automation session, sends `SIGTERM` to the recorded PID (then `SIGKILL` if needed), and deletes `/tmp/cs2bi-verify/proof1/instance/`. It preserves `/tmp/cs2bi-verify/proof1/evidence/`. After cleanup, confirm the evidence files still exist. To remove the preserved proof directory too, remove it explicitly after recording the result. To remove build tools, delete `/tmp/cs2bi-verify/tools/`. Never kill by process name.

## Helpers

- `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh` — all commands above:
  `build`, `start <id> [profile]`, `doctor <id>`, `auto <id> <mygo-automation args...>`, `evidence <id>`, `stop <id>`.
  State is stored in `/tmp/cs2bi-verify/<id>` (or under `CS2BI_VERIFY_ROOT`).
- `.agents/skills/verify-cs2-panel/scripts/verify-release.sh` runs `go vet` and builds, records full test pass/fail/skip counts, verifies the packaged Linux archive and Windows package contain `THIRD_PARTY_NOTICES.md` and `License.txt`, and drives the real app through the real `components` and `legacy` headless flows with evidence under `/tmp/cs2bi-verify/`.
- Root-level `automation_e2e.go` (build tag `e2e`) is the opt-in that installs mygo's fake desktop and automation plugin. `internal/core/catalog_seed_e2e.go` and `catalog_source_url_e2e.go` are the matching e2e-only fixture catalog override. None affects normal builds.
- Not verified in this headless stand-in: real Steam/CS2 launching (`Start CS2`), native folder picker (`Choose folder`), system tray, real clipboard contents, external link opening, update download/install, and OS theme/appearance rendering. Real in-game plugin load/unload, local non-Bot skin application, absolute inventory path reading, no network requests, clean uninstall with CS2 closed, and Windows/Linux behavior are covered by `docs/manual-cs2-validation.md` and stay unverified until a human executes it. Do not claim them from an e2e run.