# Manual real-CS2 validation guide

This guide covers the checks that the isolated headless Panel harness cannot prove. The headless harness verifies the real Panel app through its real internal/core wiring and records files, snapshots, and screenshots in `/tmp/cs2bi-verify/`. It does not launch real Counter-Strike 2 or prove real in-game plugin behavior.

**Status of all real-CS2 checks in this document: unverified.** Mark a check verified only after a human executes it against a real CS2 install and records the evidence named below. The headless results do not upgrade any row to verified.

The bundled local skin plugin is a Panel-patched Inventory Simulator v3.8.4 build from fork branch `panel-local` and tag `panel-local-v3.8.4` (upstream source commit `0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6`, patch commit `e0b8d56a5b0aa1d086abbc463711f63142064188`, artifact commit `147b1cab1c68409f208bbc9b8b0f801046262300`), built against CounterStrikeSharp API 1.0.380. The patch defers connected-player refresh until hot reload so initial plugin load does not call `Utilities.GetPlayers()` before CS2 globals are initialized when `inventories.json` exists. The baseline Upstream patch ships CounterStrikeSharp 1.0.381. Runtime API compatibility is therefore unverified until the load check below passes. Treat VAC and platform protection as risk reduction, not a guarantee; do not run this in a competitive or VAC-protected online match.

## Preconditions

- Use a real Steam/CS2 installation supported by the Panel Upstream patch catalog (current fixture targets Build ID `27459479`, `PatchVersion=1.42.0.2`, `SourceRevision=11349698`).
- Install or repair the Upstream patch from the Panel while CS2 is closed. Confirm Panel settings shows the installed Upstream patch and the CounterStrikeSharp runtime is present.
- Use an offline Bot match so the local human player is not a bot and no online server is joined.
- Record the operating system, CS2 build ID, Upstream patch tag, CounterStrikeSharp version/API, Panel version, and plugin payload version (`3.8.4`).
- Close CS2 before installing or uninstalling the plugin.

## Checklist

Mark each row `UNVERIFIED` until executed. Expected evidence is required for a pass; a failure needs the same evidence plus the observed error text or log excerpt.

### 1. Plugin load and unload

Steps:

1. In Panel `Local skins`, switch to Bot mode, enable the local skin plugin, save at least one skin record for the selected SteamID64, and start CS2 from the Panel.
2. Before starting CS2, confirm `<csgo>/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json` exists and contains the saved record. Start CS2 into an offline Bot match. Capture the CounterStrikeSharp startup log and a CS2 console/log excerpt showing `Finished loading plugin InventorySimulator` with no `Failed to load plugin InventorySimulator` or `Global Variables not initialized yet` error.
3. Confirm CS2 does not freeze or crash during its startup animation while the local skin plugin is installed.
4. Exit CS2. In Panel `Local skins`, uninstall the local skin plugin. Relaunch CS2 into an offline Bot match and capture the CounterStrikeSharp startup output again.
5. Confirm the second launch does not load `InventorySimulator` and shows no missing-plugin dependency error for it.

Expected evidence: startup log excerpts from both launches (including the full `Failed to load plugin` exception block if any), `inventories.json` present before launch, screenshots of the Panel before uninstall and after uninstall, a screenshot or recording of the game reaching the main menu/offline match without freezing, and the CS2 build/plugin version record. Windows and Linux each need their own row.

Status: **UNVERIFIED**

### 2. Skin application for the non-Bot local player

Steps:

1. With the plugin enabled in Bot mode, select the local account SteamID64 and save a distinctive knife or weapon record (for example knife item def `500`, paint `1`).
2. Inspect `<state-dir>/skins.json` and `<csgo>/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`; both must contain the selected SteamID64 entry and `knives["3"]` for CT (or `knives["2"]` for T).
3. Fully exit CS2, then start an offline Bot match and verify the human local player, not a bot, receives the saved skin when holding the edited item/team. The bundled plugin reads its inventory file only during plugin load at startup; saving a record in the Panel does not hot-reload the running plugin.
4. Restart CS2 and repeat to confirm the saved record survives a restart.

Expected evidence: Panel record snapshot, `<state-dir>/skins.json`, the plugin default `inventories.json`, CounterStrikeSharp startup/runtime log, CS2 `-condebug` console log, and a match screenshot of the local player holding the skinned item. If the item has no visible skin or only bots show it, mark failed with a screenshot and log.

Status: **UNVERIFIED**

### 2a. CT/T knife assignment with local skins

Steps:

1. Close CS2. In Panel `Local skins`, switch to Bot mode, enable the local skin plugin, select the local SteamID64, choose slot `Knives`, team `CT`, preset `Custom`, item def `500` (or another distinctive knife), and click `Save skin record`.
2. Inspect `<state-dir>/skins.json` and `<csgo>/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`: confirm the knife is under `knives["3"]` (CT), not `knives["2"]`.
3. With CT still saved, switch to team `T`, choose preset `Butterfly Knife | Fade` (or `Karambit | Doppler`), confirm the Panel remains on `T`, and click `Save skin record`; confirm `knives["2"]` is written and `knives["3"]` remains.
4. Fully exit and restart CS2 (the plugin reads `inventories.json` only at startup; saving a record does not hot-reload it), start an offline Bot match, and verify the local human player receives the CT knife on CT and the T knife on T.
5. If no knife appears, collect the same evidence below without editing files. Also record the output of `invsim_file` and `invsim_url` from the CS2 console if available.

Expected evidence: Panel snapshots/screenshots showing the CT/T selection and saved notice; copies of `<state-dir>/skins.json`, the plugin default `<csgo>/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`, and a directory listing showing no reliance on `InventorySimulator.json`; CounterStrikeSharp startup/runtime log excerpts showing `InventorySimulator` loaded and any inventory load/error lines (for example `Error when processing "inventories.json".`); CS2 `-condebug` console log; in-match screenshots of the local human player holding each team's knife in an offline Bot match. Also record OS, CS2 build ID, Upstream patch version, CounterStrikeSharp version/API, Panel version, plugin payload version (`3.8.4`), and the `game/csgo/steam.inf` contents.

Status: **UNVERIFIED**

### 3. Plugin default inventory path loading

Steps:

1. Inspect `<csgo>/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`.
2. Confirm it is a JSON object keyed by the selected SteamID64 and contains `knives["3"]` for CT and `knives["2"]` for T. The Panel plugin manifest must list the same relative path in `generated_files` with its current SHA-256.
3. Confirm the Panel install does not create `InventorySimulator.json`. CounterStrikeSharp only applies plugin JSON configuration to plugins implementing `IPluginConfig<T>`; Inventory Simulator v3.8.4 registers `FakeConVar`s and reads its default `inventories.json` from the path in step 1, not from the old Panel config file. If a leftover `InventorySimulator.json` exists, record it for cleanup; the plugin does not read it.
4. Save a changed record in the Panel, fully restart CS2 into an offline Bot match, and confirm the changed value is applied. Saving updates the generated file and manifest hash, but the running plugin does not hot-reload it.

Expected evidence: copies of `inventories.json`, the plugin manifest excerpt, the panel-owned file listing showing no generated `InventorySimulator.json`, the CounterStrikeSharp log, and the changed in-game result. On Windows record the drive-letter path; on Linux record the leading `/`.

Status: **UNVERIFIED**

### 4. No network requests from the local skin plugin

Steps:

1. Panel does not override the plugin's FakeConVars through `InventorySimulator.json`; the plugin ignores that JSON. Record `invsim_url`, `invsim_ws_enabled`, and `invsim_wslogin` from the CS2 console or CounterStrikeSharp log if the plugin exposes them. The upstream default URL may remain an external inventory host even when the Panel plugin is enabled.
2. Start the offline Bot match while observing network activity for the CS2 process with the OS firewall, Resource Monitor, `ss -tunp`, or a local packet capture. Note that Steam, CS2, and the Panel's own update check can make unrelated requests; attribute connections to the game/plugin and record the distinction.
3. With the local account's inventory file loaded, the plugin's `FetchInventory` returns without HTTP because the player state already has an inventory. Play for several minutes with the local skin applied and confirm no request goes to an external inventory API or WebSocket host.

Expected evidence: plugin convar values/log excerpts, the capture/firewall observation method and excerpt, and a statement of any unrelated Steam/CS2 connections observed. A plugin connection to an external inventory host is a failure; lack of observation is not a pass.

Status: **UNVERIFIED**

### 5. Clean uninstall with CS2 closed

Steps:

1. Close CS2 completely and confirm no CS2 process remains.
2. In Panel `Local skins`, uninstall the local skin plugin and record the confirmation and result.
3. Verify plugin-owned files under `addons/counterstrikesharp/plugins/InventorySimulator/` and `addons/counterstrikesharp/gamedata/inventory-simulator.json`, the generated `addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`, and any Panel-owned generated directories are gone.
4. Verify `skins.json` still contains the saved record, and the Upstream patch manifest, shared CounterStrikeSharp runtime, and unowned files remain.
5. Relaunch CS2 into an offline Bot match. Confirm the game starts and CounterStrikeSharp does not load or report a missing `InventorySimulator` plugin.

Expected evidence: before/after file listings, Panel result snapshot, preserved `skins.json` excerpt, preserved Upstream files, and the clean relaunch log/screenshot.

Status: **UNVERIFIED**

### 6. Windows and Linux behavior

Repeat checks 1–5 on each target operating system.

- **Windows:** confirm absolute paths use the expected drive-letter/backslash form, file removal succeeds with CS2 closed, and CS2 loads the DLL plugin from the Windows Win64 path.
- **Linux:** confirm absolute paths use `/`, CS2 loads the Linux build from the expected path, and note the in-game result separately because Linux in-game plugin behavior is unverified. Record any Wine/Proton or native Linux detail in the evidence.

Expected evidence: a separate completed table for each OS with OS version, path excerpts, logs, screenshots, and any platform-specific failure. Do not infer Linux behavior from a Windows or headless run.

Status: **UNVERIFIED** (Windows) / **UNVERIFIED** (Linux)

## Result record

| Check | OS | Status | Date | Evidence path / notes |
| --- | --- | --- | --- | --- |
| Plugin load/unload | Windows | UNVERIFIED | | |
| Local non-Bot player skin application | Windows | UNVERIFIED | | |
| CT/T knife assignment | Windows | UNVERIFIED | | |
| Absolute inventory path reading | Windows | UNVERIFIED | | |
| No network requests | Windows | UNVERIFIED | | |
| Clean uninstall with CS2 closed | Windows | UNVERIFIED | | |
| Startup with inventories.json present | Windows | UNVERIFIED | | |
| Plugin load/unload | Linux | UNVERIFIED | | |
| Local non-Bot player skin application | Linux | UNVERIFIED | | |
| CT/T knife assignment | Linux | UNVERIFIED | | |
| Absolute inventory path reading | Linux | UNVERIFIED | | |
| No network requests | Linux | UNVERIFIED | | |
| Clean uninstall with CS2 closed | Linux | UNVERIFIED | | |
| Startup with inventories.json present | Linux | UNVERIFIED | | |

## Automated verification that can run before the manual pass

Run:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-release.sh
```

It runs `go vet` and builds, records the full `go test ./... -count=1 -v` pass/fail/skip counts, verifies the packaged Linux archive and Windows package contain unchanged `THIRD_PARTY_NOTICES.md` and `License.txt` with the Valve and Inventory Simulator notices, and drives the real Panel app through the real component lifecycle service for record editing, Online enable blocking, Bot install, uninstall preserving records, Online auto-uninstall, Upstream uninstall, and legacy Upstream adoption. Evidence is written under `/tmp/cs2bi-verify/` (`release-evidence`, `release-components/evidence`, `release-legacy/evidence`). This automated run does not satisfy any row above.
