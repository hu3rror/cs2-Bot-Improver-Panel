# Panel settings

Panel settings lets a user change language and appearance, inspect the detected CS2 installation, check Upstream patch status and backups, check for updates, and open repository links.

## Sub-features

- `settings-language` switches the panel language and persists it.
- `settings-appearance` switches appearance mode between System, Light, and Dark.
- `settings-paths` shows the detected CS2 path and `Choose folder` / `Open folder` actions.
- `settings-backups` shows pre-install file backup count/latest and `Open backup folder`.
- `settings-updates` checks for panel and patch updates and exposes repository/upstream links in About and Patch & maintenance.

## How to get to it (user POV)

- Choose `Settings` in the sidebar.
- Use the language selector, appearance radios, `Choose folder`/`Open folder`, `Upstream patch check`, `Adopt legacy install` when applicable, `Open backup folder`, `Check for updates`, and repository links.
- Cards are `General`, `Installation`, `Patch & maintenance`, and `About`; the sidebar footer shows the panel version.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- Set `STATE="/tmp/cs2bi-verify/proof1/instance/config/CS2 Bot Improver Panel"`.
- The seeded fixture has no `appmanifest_730.acf`, no installed patch, and no pre-install backups.

- **Open page.** Press the `Settings` sidebar tree item. The page shows `General` with `Language` popUpButton value `English` and appearance radios `System` checked / `Light` / `Dark`; `Installation` with the fixture path, `Choose folder`, `Open folder`; `Patch & maintenance` with a standalone `Not installed` status text, `Upstream patch check`, `Installed Upstream patch: Not installed`, `No verified Upstream patch for this CS2 build.`, `CS2 platform: Windows`, `Pre-install file backups`, `Backups: 0`, `No pre-install file backups yet.`, and disabled `Open backup folder`; `About` with disabled `Check for updates`, `Version 0.8.0`, `Panel software repository`, `Panel updates are managed by your package manager.`, `ed0ard/CS2-Bot-Improver`, `Upstream patch repository`, and `Contributors`. The sidebar footer shows `v0.8.0`.
- **Appearance.** Press `Dark`; confirm `Dark` becomes checked and `$STATE/config.json` shows `appearance: "dark"`. Press `System` to restore; the fake desktop may not repaint a visible theme change, so assert the selected radio and stored value.
- **Language.** Press the `Language` popUpButton, snapshot the open popup, and press a list item such as `Deutsch`. The labels change (`Sprache`, `Hell`/`Dunkel`, `Ordner auswählen`, sidebar `Anpassen`) and `$STATE/config.json` shows `"language": "german"`. The Language control is now labeled `Sprache`, so reopen it by popup ref (not the literal label `Language`) and choose `English` to restore `"language": "english"` before other recipes.
- **Backups.** Read the backups card; in the seeded state it shows `Backups: 0`, `No pre-install file backups yet.`, and disabled `Open backup folder`. Verify `instance/config/com.cs2botimprover.panel/backups/upstream/` with a read-only `ls` (absent or empty). Pre-install backups are created only by an Upstream patch install/update, not by mode or cfg edits.
- **Paths and updates.** Record the shown CS2 path and assert `Check for updates` is disabled with `Panel updates are managed by your package manager.` in this Linux headless build. Startup automatically runs the panel update check and latest upstream tag lookup, so optional upstream tags and `Open release page` depend on network access. Do not press `Choose folder`, `Open folder`, `Open backup folder`, `Check for updates`, or repository links in headless runs; they open native dialogs, external apps, browsers, or network access.
- **Proof.** Save snapshots and screenshots under `<run>/evidence/panel-settings/`, plus `$STATE/config.json` excerpts for language/appearance.

## Gotchas

- `Choose folder` opens a native directory dialog that the headless fake desktop cannot drive. `Open folder` and `Open backup folder` launch an external file manager. Do not press them in headless runs.
- Repository links open an external browser. They are offscreen or require a real desktop; do not claim them from automation.
- The panel version is `0.8.0` (`Version 0.8.0` in About, `v0.8.0` in the sidebar footer), not `0.7.3`.
- Installed/verified/platform labels, `Adopt legacy install`, `Open release page`, and backups live in `Patch & maintenance`, not in About; About holds the panel version, repository links, upstream slug/tag/link, and contributors.
- The seeded fixture has no Steam manifest (`steamapps/appmanifest_730.acf`) and no installed patch, so settings show `Installed Upstream patch: Not installed`, `No verified Upstream patch for this CS2 build.`, `CS2 platform: Windows`, and `Upstream patch check`; `components`/`legacy` show fixture patch states instead.
- Pre-install backups are counted only for `pre-install-file-backup-*.zip` under `instance/config/com.cs2botimprover.panel/backups/upstream/`; one-time edit backups, uninstall archives (`uninstall-file-backup-*.zip`), and legacy-adoption snapshots in that folder are not counted, so `Backups: 0` can coexist with files there.
- Switching language changes every label used by other recipes; restore `English` before continuing.
- Appearance changes are persisted, but the headless fake desktop may not render a visible theme change. Prove the stored value and selected radio, not pixel colors.