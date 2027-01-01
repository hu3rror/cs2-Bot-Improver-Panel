# Local skins

Local skins manages per-account equipment records and the bundled Inventory Simulator local skin plugin through a single **Enable local skins** switch. Enabling installs the plugin into a hidden store; Bot mode links it into addons, Online mode keeps it stored but unlinked, and disabling uninstalls it while preserving records and Upstream patch files.

## Sub-features

- `local-skins-records` edits account and equipment records behind `Edit skin record`; saving always writes `skins.json` and writes the plugin inventory only when the plugin manifest owns that generated file.
- `local-skins-feature-switch` toggles `Enable local skins`; enabling installs the stored plugin, and disabling uninstalls it automatically without a confirmation dialog.
- `local-skins-online-stored` shows `Stored, not enabled in addons (not loaded in Online mode)` when enabled in Online mode, with no addons links.
- `local-skins-bot-enable-install` links/installs the plugin in Bot mode, reports `Enabled`, and owns `.cs2-panel-skins/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`.
- `local-skins-outdated-repair` shows `Outdated` or `Broken` status with a `Update plugin` action while leaving automatic reconciliation visible instead of silently repairing.
- `local-skins-uninstall` removes plugin-owned files and inventory files, preserves `skins.json` and Upstream patch files, and reports `Local skin plugin uninstalled.`
- `local-skins-online-unlink` switches to Online mode by unlinking addons while keeping the stored plugin and records; the status returns to `Stored, not enabled in addons (not loaded in Online mode)`.
- `local-skins-cs2-running-defer` disables the feature switch with `Close Counter-Strike 2 to change local skin loading.` while CS2 runs and defers reconciliation until it closes.

## How to get to it (user POV)

- Choose `Customize` in the sidebar, then open the `Local skins` tab to see the VAC notice, `Local skins feature` card, `Local skin plugin` card, `Steam account` card, and equipment record editor.
- `Enable local skins` is the only switch. The plugin card shows `Status`, optional `Update plugin` or fixed-status line, `Compatibility`, dependency rows, payload version/checksum, and any status detail.
- Press `Edit skin record` to open the equipment editor, choose an `Equipment slot` and `Preset`, fill fields such as `Item definition` and `Paint`, press `Save skin record`, then `Done editing`.
- Switch mode on `Start` with `Play against bots` or `Online mode`; toggling `Enable local skins` triggers automatic install/uninstall reconciliation.

## Driving it with mygo-automation

Preconditions:

- Build with `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh build`.
- Start the components profile with `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh start proof1 components`, run `doctor proof1`, run `auto proof1 open`, and dismiss the language dialog with `English`.
- Set `V=.agents/skills/verify-cs2-panel/scripts/verify-panel.sh`, `CSGO=/tmp/cs2bi-verify/proof1/instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo`, and `STATE="/tmp/cs2bi-verify/proof1/instance/config/CS2 Bot Improver Panel"`.
- The components profile includes the Upstream patch manifest and synthetic runtime/probe fixture, and `verify-panel.sh` supplies a matching fixture catalog so the patch registers as Installed (Unverified) and the Bot mode switch works.

- **Open the page.** Press sidebar `Customize`, then the `Local skins` tab radio; wait for `Compatible`. Assert `Enable local skins` exists and unchecked, `Status` shows `Not installed`, `Steam account` shows `76561198000000001`, and no `Enable local skins in Bot mode`, `Install now`, or `Uninstall` button exists.
- **Enable in Online mode (stored).** Press `Enable local skins`; wait for `Local skin plugin installed.` and assert `Stored, not enabled in addons (not loaded in Online mode)`. Confirm `"$STATE/components/local-skin-plugin/manifest.json"` has `enabled == false`, `version == "3.8.4"`, `.dependencies` includes `"upstream-patch"`, and its single generated file is `.cs2-panel-skins/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`. Confirm that stored inventory exists under `$CSGO/.cs2-panel-skins/...` and `$CSGO/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json` does not exist.
- **Switch to Bot mode (enabled and linked).** Press `Start`, then `Play against bots`; wait for `Mode changed` and `mode: "bots"` in `config.json`. Return to `Customize` > `Local skins`; wait for `Enabled` and `Compatible`. Confirm `$CSGO/addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll`, `$CSGO/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`, and `$CSGO/addons/counterstrikesharp/gamedata/inventory-simulator.json` exist and the manifest shows `enabled == true`.
- **Edit a record.** Press `Edit skin record`, fill `Item definition` with `500` and `Paint` with `1`, press `Save skin record`, wait for `Skin record saved.`, then press `Done editing`. Check `.records["76561198000000001"].knives["3"].def == 500` and `.paint == 1` in `$STATE/skins.json` and in the linked `$CSGO/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json`. Copy `skins.json` for later hash comparison.
- **Outdated and broken repair (fixture mutation).** With the plugin enabled in Bot mode, change the manifest version/tag to `3.8.3` and `payload_sha256` to 64 `c` characters, wait about a second for refresh, and assert `Outdated`, `The installed Local Skin plugin is outdated. Enable it to update to the bundled version.`, and `Update plugin`. Press `Update plugin`; wait for `Local skin plugin installed.` and `Enabled`; confirm manifest version/tag return to `3.8.4`. Then add `"user_marker": true` to the linked `inventories.json`, wait for `Broken` and `Repair or reinstall the Local skin plugin.`, press `Update plugin` again, and confirm `user_marker` disappears while the saved knife record remains.
- **Disable (automatic uninstall).** Press `Enable local skins`; wait for `Local skin plugin uninstalled.` and assert `Not installed`. Confirm the plugin manifest, addons plugin directory, linked `inventories.json`, and stored `.cs2-panel-skins` inventory are gone; `skins.json` still contains the record; the Upstream manifest and `$CSGO/addons/counterstrikesharp/bin/win64/counterstrikesharp.dll` remain; and `config.json` has feature and bot-load false.
- **Enable in Bot mode, then switch Online (unlink).** Press `Enable local skins`; wait for `Local skin plugin installed.` and `Enabled`. Press `Start`, then `Online mode`; wait for `Mode changed` and `mode: "online"`. Confirm the manifest and stored inventory remain with `enabled == false`, addons links/file are gone, `skins.json` is unchanged, and the status is `Stored, not enabled in addons (not loaded in Online mode)`.
- **Proof.** Save snapshots, screenshots, and file listings under `<run>/evidence/local-skins/`. `.agents/skills/verify-cs2-panel/scripts/verify-release.sh` runs this full flow automatically with evidence under `/tmp/cs2bi-verify/release-components/evidence`.

## Gotchas

- There is no separate bot-load preference, Plan A dialog, manual `Install now`, `Uninstall`, or uninstall-confirmation dialog in the current UI; enabling Online stores the plugin, enabling in Bot mode links it, and disabling uninstalls automatically.
- `Edit skin record` must be pressed before the equipment fields appear; the editor stays collapsed by default. Saving writes plugin inventory only when the plugin manifest exists and owns the generated file.
- Outdated and broken states require mutating the fixture manifest/inventory as test setup; do not treat that mutation as a user action or copy it into production code.
- The `components` and `legacy` profiles are synthetic fixtures for headless verification; real CS2 plugin loading, in-game skin rendering, runtime inventory reading, network activity, and Windows/Linux behavior remain unverified until the manual checklist in `docs/manual-cs2-validation.md` is executed.
- Legacy profile has no Upstream component manifest, so its Local skins page shows `Install the verified Upstream patch before enabling Local skins.` and cannot enable the feature until Upstream is component-managed.
- Headless tests cannot claim real Steam/CS2 launching, native dialogs, real clipboard content, system tray, or OS theme behavior.