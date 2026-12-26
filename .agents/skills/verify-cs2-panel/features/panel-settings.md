# Panel settings

Panel settings lets a user change language and appearance, inspect the detected CS2 installation, open the backup folder, check for updates, and open repository links.

## Sub-features

- `settings-language` switches the panel language and persists it.
- `settings-appearance` switches appearance mode between System, Light, and Dark.
- `settings-paths` shows the detected CS2 path and folder actions.
- `settings-backups` shows pre-install file backup count/latest and opens the backup folder.
- `settings-updates` checks for panel and patch updates and exposes repository links.

## How to get to it (user POV)

- Choose `Panel settings` in the sidebar.
- Use the language selector, appearance radios, `Choose folder`/`Open folder`, `Open backup folder`, `Check for updates`, and repository links.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.

- **Open page.** Press the `Panel settings` sidebar tree item. Run `$V auto proof1 snapshot -i | rg -N '"Panel settings"' | awk '{print $1}'` then `$V auto proof1 press @eN --settle`. The diff shows the installation section with the fixture path, `Choose folder`, `Open folder`; `Language` popUpButton value `English`; appearance radios `System` checked, `Light`, `Dark`; `Pre-install file backups` with `Backups: 0`, `No pre-install file backups yet.`, and `Open backup folder` disabled; and About with disabled `Check for updates`, `Version 0.7.3`, `Panel software repository` link, `Panel updates are managed by your package manager.`, upstream slug `ed0ard/CS2-Bot-Improver`, optional `Version v1.4.10`, `Upstream patch repository` link, `Installed Upstream patch: Not installed`, `No verified Upstream patch for this CS2 build.`, `CS2 platform: Windows`, optional `Open release page` button, and `Contributors`. The sidebar footer shows `v0.7.3` on every page.
- **Appearance.** Press `Dark`. Run `$V auto proof1 press @eN --settle`. `Dark` becomes checked and `config.json` shows `appearance: "dark"`. Press `System` or `Light` to restore; the fake desktop may not repaint a visible theme change, so assert the selected radio and stored value.
- **Language.** Press the `Language` pop-up button, snapshot the popup items, and press another language such as `Deutsch`. The panel labels change and `config.json` shows the language code (`"german"`). Switch back to `English` through the same selector before running other recipes; `config.json` then shows `"english"`.
- **Backups.** Read the backups card. The seeded state shows `Backups: 0`, `No pre-install file backups yet.`, and disabled `Open backup folder`; no pre-install backups exist. Pre-install backups are created only by an upstream patch install/update, not by switching mode on Overview. Verify the pre-install folder directly under `instance/config/com.cs2botimprover.panel/backups/upstream/` with a read-only `ls` (absent or empty in the seed); do not press `Open backup folder` in headless runs. One-time per-file edit backups live under `instance/config/com.cs2botimprover.panel/backups/` at the seeded csgo path without its leading slash, and are not listed by this card.
- **Paths and updates.** Record the shown CS2 path and the `Check for updates` state. On this Linux headless build `Check for updates` is disabled and About shows `Panel updates are managed by your package manager.`; on builds where panel updates are managed by the updater, the button is only disabled while an update check is running and toggles between `Check for updates` and `Checking...`, with `Could not check for Panel software updates.` on failure. Startup automatically runs the panel update check and latest upstream tag lookup, so `Version v1.4.10` and `Open release page` depend on network access. Do not press `Choose folder`, `Open folder`, `Check for updates`, or repository links in headless runs; they open native dialogs, external apps, browsers, or perform network access.
- **Proof.** Save the page snapshot and screenshot:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot > /tmp/cs2bi-verify/proof1/evidence/panel-settings/final.txt`
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/panel-settings/final.png`

## Gotchas

- `Choose folder` opens a native directory dialog that the headless fake desktop cannot drive. `Open folder` and `Open backup folder` launch an external file manager. Do not press them in headless runs.
- Repository links open an external browser. They are offscreen or require a real desktop; do not claim them from automation.
- The About card shows `Version 0.7.3`; the text `v0.7.3` is the sidebar footer present on every page.
- The seeded fixture has no Steam manifest (`steamapps/appmanifest_730.acf`) and no installed patch, so settings show `Installed Upstream patch: Not installed`, `No verified Upstream patch for this CS2 build.`, `CS2 platform: Windows`, and no `Install` button; the log records a missing manifest read. This is expected fixture state, not a failed feature.
- The pre-install backups card reports only upstream-install backups (`backups/upstream/`); the one-time edit backups under `backups/tmp/cs2bi-verify/proof1/instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/` are separate and the card stays at `Backups: 0` after mode, cfg, or core edits.
- Switching language changes every label used by other recipes; restore `English` before continuing.
- Appearance changes are persisted, but the headless fake desktop may not render a visible theme change. Prove the stored value and selected radio, not pixel colors.
