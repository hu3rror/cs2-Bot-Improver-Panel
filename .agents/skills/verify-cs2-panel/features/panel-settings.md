# Panel settings

Panel settings lets a user change language and appearance, inspect the detected CS2 installation, open the backup folder, check for updates, and open repository links.

## Sub-features

- `settings-language` switches the panel language and persists it.
- `settings-appearance` switches appearance mode between System, Light, and Dark.
- `settings-paths` shows the detected CS2 path and folder actions.
- `settings-backups` shows backup count/latest and opens the backup folder.
- `settings-updates` checks for panel and patch updates and exposes repository links.

## How to get to it (user POV)

- Choose `Panel settings` in the sidebar.
- Use the language selector, appearance radios, `Choose folder`/`Open folder`, `Open backup folder`, `Check for updates`, and repository links.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.

- **Open page.** Press the `Panel settings` sidebar tree item. Run `$V auto proof1 snapshot -i | rg -N '"Panel settings"' | awk '{print $1}'` then `$V auto proof1 press @eN --settle`. The diff shows the installation section with the fixture path, `Choose folder`, `Open folder`, language `popUpButton "Language" value="English"`, appearance radios `System` checked, `Light`, `Dark`, the backups section with `Open backup folder` (disabled when count is 0), `Check for updates`, repository links, and `v0.7.3`.
- **Appearance.** Press `Dark`. Run `$V auto proof1 press @eN --settle`. `Dark` becomes checked and `config.json` shows `appearance: "dark"`. Press `System` or `Light` to restore; the fake desktop may not repaint a visible theme change, so assert the selected radio and stored value.
- **Language.** Press the `Language` pop-up button, snapshot the popup items, and press another language such as `Deutsch`. The panel labels change and `config.json` shows the new `language`. Switch back to `English` through the same selector before running other recipes.
- **Backups.** Read the backups text. Create a one-time backup by switching mode once on Overview first, or confirm the seeded state shows no backups and `Open backup folder` is disabled. Verify the backup folder contents directly under `instance/config/com.cs2botimprover.panel/backups/` with a read-only `ls`; do not press `Open backup folder` in headless runs.
- **Paths and updates.** Record the shown CS2 path and the `Check for updates` state. Do not press `Choose folder`, `Open folder`, or repository links in headless runs; they open native dialogs, external apps, or browsers. `Check for updates` is disabled while an update check is running and may perform network access; verify the displayed version and button state, and verify real network behavior only on a desktop run.
- **Proof.** Save the page snapshot and screenshot:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot > /tmp/cs2bi-verify/proof1/evidence/panel-settings/final.txt`
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/panel-settings/final.png`

## Gotchas

- `Choose folder` opens a native directory dialog that the headless fake desktop cannot drive. `Open folder` and `Open backup folder` launch an external file manager. Do not press them in headless runs.
- Repository links open an external browser. They are offscreen or require a real desktop; do not claim them from automation.
- The seeded fixture has no Steam manifest (`steamapps/appmanifest_730.acf`) and no installed patch, so patch/update sections show not-installed/disabled states and the log records a missing manifest read. This is expected fixture state, not a failed feature.
- Switching language changes every label used by other recipes; restore `English` before continuing.
- Appearance changes are persisted, but the headless fake desktop may not render a visible theme change. Prove the stored value and selected radio, not pixel colors.
