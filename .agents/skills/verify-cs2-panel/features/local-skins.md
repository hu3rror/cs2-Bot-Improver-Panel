# Local skins

Local skins manages per-account equipment records and the bundled Inventory Simulator local skin plugin: it edits records, blocks enabling in Online mode, installs and enables the plugin offline in Bot mode, uninstalls it while preserving records, and auto-uninstalls it when switching to Online mode.

## Sub-features

- `local-skins-records` edits account and equipment records and writes `skins.json` plus the plugin default inventory file.
- `local-skins-plan-a-block` blocks enabling the plugin outside Bot mode and switches the profile to Bot mode before enabling it.
- `local-skins-enable-install` installs and enables the plugin in Bot mode and writes the inventory file at the plugin's default path.
- `local-skins-uninstall` confirms uninstall while CS2 is closed, removes plugin-owned files and inventory file, and preserves records and Upstream files.
- `local-skins-online-auto-uninstall` uninstalls the enabled plugin when switching Online and keeps the saved records.

## How to get to it (user POV)

- Open the `Local skins` sidebar item to see the plugin card, Steam account card, and equipment record editor.
- Press `Enable local skin plugin` in Online mode to see the Bot mode requirement dialog.
- Switch to Bot mode on Overview, press `Enable local skin plugin` to install, edit a slot and press `Save skin record`, press `Uninstall` to remove the plugin, or press `Online play` on Overview to switch Online and trigger auto-uninstall.

## Driving it with mygo-automation

Preconditions:

- Build once with `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh build`.
- Start the components profile with `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh start proof1 components`, run `doctor proof1`, run `auto proof1 open`, and dismiss the language dialog with `English`.
- Set `V=.agents/skills/verify-cs2-panel/scripts/verify-panel.sh`, `CSGO=/tmp/cs2bi-verify/proof1/instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo`, and `STATE="/tmp/cs2bi-verify/proof1/instance/config/CS2 Bot Improver Panel"`.

- **Open the page.** Run `$V auto proof1 snapshot -i`, find the `Local skins` sidebar tree item, run `$V auto proof1 press @eN --settle`, and run `$V auto proof1 wait --text "Compatible"`. The plugin card shows `Not installed` and the first-run account `76561198000000001` is selected.
- **Online enable blocking.** Run `$V auto proof1 snapshot -i`, press the `Enable local skin plugin` checkbox with `$V auto proof1 press @eN --settle`, and run `$V auto proof1 wait --text "Switch to Bot mode"`. The dialog shows `The local skin plugin only works in Bot mode. Switch this profile to Bot mode before enabling it. No changes were made.` Run `$V auto proof1 press @eN --settle` on `Dismiss`. Run `test ! -e "$STATE/components/local-skin-plugin/manifest.json"` and `test ! -e "$CSGO/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"`; both pass and `gameinfo.gi` keeps Online search paths.
- **Bot enable and install.** Run `$V auto proof1 press @eN --settle` on the `Play against bots` radio on Overview, wait for `Mode changed`, return to `Local skins`, press the `Enable local skin plugin` checkbox, and run `$V auto proof1 wait --text "Local skin plugin installed and enabled."`. Run `jq -e '.enabled == true and .dependencies == ["upstream-patch"] and (.generated_files | length == 1) and .generated_files[0].path == "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"' "$STATE/components/local-skin-plugin/manifest.json"`; it passes, the plugin default `inventories.json` exists, and no `InventorySimulator.json` is generated (CounterStrikeSharp does not read plugin JSON for FakeConVars).
- **Record edit.** Run `$V auto proof1 snapshot -i`, fill `Item def` with `$V auto proof1 fill @eN "500"` and `Paint` with `$V auto proof1 fill @eN "1"`, press `Save skin record`, and run `$V auto proof1 wait --text "Skin record saved."`. Run `jq -e '.records["76561198000000001"].knives["3"] | .def == 500 and .paint == 1' "$STATE/skins.json"` and `jq -e '.["76561198000000001"].knives["3"] | .def == 500 and .paint == 1' "$CSGO/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"`; both pass. Selecting a preset on T keeps T selected and saves under `knives["2"]` without removing `knives["3"]`.
- **Uninstall preserving records.** Run `$V auto proof1 snapshot -i`, press `Uninstall`, wait for `Uninstall local skin plugin`, press `Uninstall plugin`, and run `$V auto proof1 wait --text "Local skin plugin uninstalled."`. Confirm the local skin manifest, plugin directory, generated plugin default `inventories.json`, and its created directory are gone (`test ! -e ...`), `jq` on `$STATE/skins.json` still finds the record, and `$STATE/components/upstream-patch/manifest.json` plus `$CSGO/addons/counterstrikesharp/bin/win64/counterstrikesharp.dll` remain.
- **Online auto-uninstall.** Re-enable the plugin with `$V auto proof1 press @eN --settle` on the checkbox and wait for `Local skin plugin installed and enabled.`, then press `Online play` on Overview and wait for `Mode changed`. Confirm the local skin manifest, plugin directory/file, generated plugin default `inventories.json`, and its created directory are gone while `$STATE/skins.json` and the Upstream manifest/runtime remain.
- **Upstream uninstall and legacy adoption.** On the same components instance run `$V auto proof1 press @eN --settle` on `Panel settings`, `Uninstall patch`, and `Uninstall patch` in the dialog, then wait for `Upstream patch v1.4.10-fixture uninstalled.` and confirm the marker and Upstream manifest are gone. On a fresh `legacy` instance open `Panel settings`, press `Adopt legacy install`, press `Adopt and uninstall`, wait for `Legacy Upstream patch v1.4.11-fixture adopted and uninstalled.`, and confirm the marker and Upstream manifest are gone with a snapshot archive under `/tmp/cs2bi-verify/<run-id>/instance/config/com.cs2botimprover.panel/backups/upstream/`.
- **Proof.** Save snapshots, screenshots, file copies, and hashes with `$V auto proof1 snapshot --full > /tmp/cs2bi-verify/proof1/evidence/local-skins/<step>.txt`, `$V auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/local-skins/<step>.png`, and `$V auto proof1 snapshot --json > /tmp/cs2bi-verify/proof1/evidence/local-skins/<step>.json`. `.agents/skills/verify-cs2-panel/scripts/verify-release.sh` runs these checks automatically with evidence under `/tmp/cs2bi-verify/release-components/evidence` and `/tmp/cs2bi-verify/release-legacy/evidence`.

## Gotchas

- The plugin only installs and stays enabled in Bot mode. Startup uses the actual mode in `gameinfo.gi` without writing game files, so a fresh Online profile blocks enabling with the Plan A dialog until Bot mode is selected explicitly; switching Online uninstalls an enabled plugin.
- The `components` and `legacy` profiles are synthetic fixtures for headless verification; real CS2 plugin loading, in-game skin rendering, plugin default inventory file reading at runtime, network activity, and Windows/Linux behavior remain unverified until the manual checklist in `docs/manual-cs2-validation.md` is executed.
- The components and legacy profiles are headless fixture profiles; do not use them as a substitute for production behavior.
- Legacy adoption snapshots pre-existing files and uninstalls owned patch files; pre-existing patch-setting files are preserved or restored, while modified owned files are archived under the Panel backup directory. Start a fresh instance for each legacy run and keep the recorded evidence before cleanup.
- When `gameinfo.gi` is Online, startup removes stale `-insecure` from an existing `localconfig.vdf` without writing `gameinfo.gi`; a fresh profile with no `localconfig.vdf` still gets no launch-options file written.
- Headless tests cannot claim real Steam/CS2 launching, native dialogs, real clipboard content, system tray, or OS theme behavior.
