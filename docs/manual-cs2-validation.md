# Manual real-CS2 validation guide

This guide covers the checks that the isolated headless Panel harness cannot prove. The headless harness verifies the real Panel app through its real internal/core wiring and records files, snapshots, and screenshots in `/tmp/cs2bi-verify/`. It does not launch real Counter-Strike 2 or prove real in-game plugin behavior.

**Status of all real-CS2 checks in this document: unverified.** Mark a check verified only after a human executes it against a real CS2 install and records the evidence named below. The headless results do not upgrade any row to verified.

The bundled local skin plugin is Inventory Simulator v3.8.4, built against CounterStrikeSharp API 1.0.380. The baseline Upstream patch ships CounterStrikeSharp 1.0.381. Runtime API compatibility is therefore unverified until the load check below passes. Treat VAC and platform protection as risk reduction, not a guarantee; do not run this in a competitive or VAC-protected online match.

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
2. Enter an offline Bot match. Capture the CounterStrikeSharp startup log and a CS2 console/log excerpt showing `InventorySimulator` loaded without a load error.
3. Exit CS2. In Panel `Local skins`, uninstall the local skin plugin. Relaunch CS2 into an offline Bot match and capture the CounterStrikeSharp startup output again.
4. Confirm the second launch does not load `InventorySimulator` and shows no missing-plugin dependency error for it.

Expected evidence: startup log excerpts from both launches, screenshots of the Panel before uninstall and after uninstall, and the CS2 build/plugin version record. Windows and Linux each need their own row.

Status: **UNVERIFIED**

### 2. Skin application for the non-Bot local player

Steps:

1. With the plugin enabled in Bot mode, select the local account SteamID64 and save a distinctive knife or weapon record (for example knife item def `500`, paint `1`).
2. Start an offline Bot match and verify the human local player, not a bot, receives the saved skin when holding the edited item/team.
3. Restart CS2 and repeat to confirm the saved record survives a restart.

Expected evidence: Panel record snapshot, runtime inventory file excerpt, CS2 screenshot of the local player holding the skinned item, and log lines showing the plugin read the inventory. If the item has no visible skin or only bots show it, mark failed with a screenshot and log.

Status: **UNVERIFIED**

### 3. Absolute inventory path reading

Steps:

1. Inspect `game/csgo/addons/counterstrikesharp/configs/plugins/InventorySimulator/InventorySimulator.json`.
2. Confirm `invsim_file` is an absolute path to `<state-dir>/components/local-skin-plugin/runtime/inventories.json` and `invsim_url` is the offline placeholder `http://127.0.0.1:9`.
3. Confirm the runtime inventory file exists and contains the selected SteamID64 record.
4. Save a changed record in the Panel, restart the offline Bot match, and confirm the changed value is applied. Launch CS2 from a different working directory if possible to confirm the plugin still finds the absolute file.

Expected evidence: screenshots/copies of `InventorySimulator.json`, the runtime inventory file, and the changed in-game result or plugin log. On Windows record the drive-letter path; on Linux record the leading `/`.

Status: **UNVERIFIED**

### 4. No network requests from the local skin plugin

Steps:

1. Inspect the plugin config: confirm `invsim_url` is `http://127.0.0.1:9`, `invsim_ws_enabled` is `false`, and `invsim_wslogin` is `false`.
2. Start the offline Bot match while observing network activity for the CS2 process with the OS firewall, Resource Monitor, `ss -tunp`, or a local packet capture. Note that Steam, CS2, and the Panel's own update check can make unrelated requests; attribute connections to the game/plugin and record the distinction.
3. Play for several minutes with the local skin applied. Confirm no requests go to an external inventory API or WebSocket host from the plugin.

Expected evidence: plugin config screenshot/file copy, the capture/firewall observation method and excerpt, and a statement of any unrelated Steam/CS2 connections observed. A plugin connection to an external host is a failure; lack of observation is not a pass.

Status: **UNVERIFIED**

### 5. Clean uninstall with CS2 closed

Steps:

1. Close CS2 completely and confirm no CS2 process remains.
2. In Panel `Local skins`, uninstall the local skin plugin and record the confirmation and result.
3. Verify plugin-owned files under `addons/counterstrikesharp/plugins/InventorySimulator/` and `addons/counterstrikesharp/gamedata/inventory-simulator.json`, the dedicated `InventorySimulator.json` config, and the generated runtime inventory are gone.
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
| Absolute inventory path reading | Windows | UNVERIFIED | | |
| No network requests | Windows | UNVERIFIED | | |
| Clean uninstall with CS2 closed | Windows | UNVERIFIED | | |
| Plugin load/unload | Linux | UNVERIFIED | | |
| Local non-Bot player skin application | Linux | UNVERIFIED | | |
| Absolute inventory path reading | Linux | UNVERIFIED | | |
| No network requests | Linux | UNVERIFIED | | |
| Clean uninstall with CS2 closed | Linux | UNVERIFIED | | |

## Automated verification that can run before the manual pass

Run:

```bash
.agents/skills/verify-cs2-panel/scripts/verify-release.sh
```

It runs `go vet` and builds, records the full `go test ./... -count=1 -v` pass/fail/skip counts, verifies the packaged Linux archive and Windows package contain unchanged `THIRD_PARTY_NOTICES.md` and `License.txt` with the Valve and Inventory Simulator notices, and drives the real Panel app through the real component lifecycle service for record editing, Online enable blocking, Bot install, uninstall preserving records, Online auto-uninstall, Upstream uninstall, and legacy Upstream adoption. Evidence is written under `/tmp/cs2bi-verify/` (`release-evidence`, `release-components/evidence`, `release-legacy/evidence`). This automated run does not satisfy any row above.
