# Upstream patch

Upstream patch shows whether the CS2 install has an installed or verified Upstream patch, opens a check-details dialog with install/update/uninstall actions when their preconditions are met, and exposes maintenance status, backup, legacy-adoption, and release links on the Settings page.

## Sub-features

- `patch-status` shows the patch state in the status bar (`Patch: {state} · open check details`) and opens check details.
- `patch-details` shows installed state, CS2 build ID, metadata match, probe counts, failed checks, and contextual footer actions.
- `patch-upstream-row` shows installed/verified labels, platform, `Upstream patch check`, `Adopt legacy install` when applicable, `Open release page` when a newer tag is known, and the pre-install backups card in `Settings` > `Patch & maintenance`.
- `patch-install` confirms an install/update and requires a verified compatible catalog entry plus downloadable archive; the confirmation dialog can appear after legacy adoption, but the fixture archive URL is unreachable.
- `patch-release` opens the upstream release page when a newer upstream tag is known; the fetched tag is persisted after first lookup.
- `patch-uninstall` confirms and uninstalls a manifest-owned Upstream patch while preserving unowned files; requires Online mode, CS2 not running, and no dependent components.
- `patch-legacy-adoption` confirms adoption of a legacy Upstream install and uninstalls it after snapshotting current files; requires Online mode, CS2 not running, and no dependent components.

## How to get to it (user POV)

- Press the `Patch: ... · open check details` item in the bottom status bar, or press `Upstream patch check` in `Settings` > `Patch & maintenance`, to open `Upstream patch check`.
- Open `Settings` in the sidebar to read `Patch & maintenance`, `Installed Upstream patch: ...`, `CS2 platform: Windows`, backups, and optional `Adopt legacy install` or `Open release page`.
- Use footer actions in the check-details dialog such as `Uninstall patch`, or `Install {tag}`/`Update to {tag}` when available.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded baseline has no Steam manifest (`steamapps/appmanifest_730.acf`) and no installed patch; it reports `Not installed`, `Build ID: Unknown`, `Not matched`, and `0/0 passed`.
- Use the `components` profile for manifest-owned uninstall; its generated fixture catalog registers the patch as Installed (Unverified) and `File check 1/1 present`. Use `legacy` for verified legacy adoption.

- **Status bar entry point.** Run `$V auto proof1 snapshot -i`; the status bar contains `Patch: Not installed · open check details`. Press it, settle, and snapshot: the dialog shows `Upstream patch check`, `Installed Upstream patch: Not installed`, `CS2 build ID: Unknown`, `Build metadata match: Not matched`, `Probes: 0/0 passed`, `No failed checks.`, and `Got it`. Save the snapshot, then press `Got it`.
- **Settings maintenance row.** Press sidebar `Settings`. Confirm `Patch & maintenance` contains `Upstream patch check`, `Installed Upstream patch: Not installed`, `No verified Upstream patch for this CS2 build.`, `CS2 platform: Windows`, `Backups: 0`, `No pre-install file backups yet.`, and disabled `Open backup folder`. About contains `Version 0.8.0`, `ed0ard/CS2-Bot-Improver`, `Upstream patch repository`, and `Contributors`. Read the backups directory `instance/config/com.cs2botimprover.panel/backups/upstream/` (absent or empty) and check `app.log` for missing `appmanifest_730.acf`.
- **Uninstall (components).** Start `components` in Online mode, dismiss language, open `Settings`, press `Upstream patch check`, then footer `Uninstall patch`. The dialog shows `Uninstall Upstream patch v1.4.10-fixture?` and `Close CS2 before continuing. Only files owned by the Upstream patch are removed; pre-existing originals are restored when backups exist, modified owned files are saved to the Panel backup area, and unowned files are left untouched.` If Local skins is enabled, it also warns `Uninstalling also turns off the Local skins feature and removes the Local skin plugin hidden store. Skin records are kept.` Confirm `Uninstall patch` and wait for `Upstream patch v1.4.10-fixture uninstalled.` Confirm the fixture marker, runtime, and `components/upstream-patch/manifest.json` are gone.
- **Legacy adoption (legacy).** Start `legacy` (Online mode), dismiss language, open `Settings`; assert `Installed Upstream patch: v1.4.11-fixture`, `Verified for this CS2 build: v1.4.11-fixture`, and `Adopt legacy install`. Press `Adopt legacy install`; the dialog shows `Legacy Upstream patch v1.4.11-fixture detected without a component manifest.`, `Installed patch files`, `Matching: addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll`, `Original pre-install files are unavailable for 7 files and cannot be restored after removal:`, `Adopt legacy Upstream patch v1.4.11-fixture?`, and `Back up current files`. Press `Adopt and uninstall`; the fixture then prompts `Install Upstream patch v1.4.11-fixture?` — press `Cancel`, then wait for `Legacy Upstream patch v1.4.11-fixture adopted and uninstalled.` Confirm the fixture marker and manifest are gone, pre-existing `core.json`, `cfg/my_bot_rush_config.cfg`, `overrides/botprofile.vpk`, and `gameinfo.gi` remain, and an `uninstall-file-backup-*-v1.4.11-fixture.zip` archive exists under the Panel backup directory. Press `Got it`.
- **Blocked uninstall/adoption.** With Bot mode selected, `CS2` reported running, or a dependent component installed, the uninstall/adoption dialog replaces the confirm button with `Dismiss` and shows `Switch CS2 to Online mode before uninstalling the Upstream patch.` / `Close Counter-Strike 2 before uninstalling the Upstream patch.` / a dependent-components message. Switch to Online on `Start` (the dialog hint still says `Open the Overview page`) and retry to reach the confirm action.
- **Proof.** Save snapshots/screenshots of the status-bar dialog, Settings maintenance row, uninstall confirmation/result, and legacy adoption dialog/result under `<run>/evidence/upstream-patch/`.

## Gotchas

- On `components`, the patch is Installed but Unverified because the synthetic probe does not match the fixture module; uninstall still works through the component manifest.
- `Install {tag}`/`Update to {tag}` is available in the check-details footer only when a verified compatible entry differs from the installed patch. The fixture catalog asset URL is `example.invalid`, so an actual download/progress/backup success path cannot complete headless. After legacy adoption the app can still show `Install Upstream patch v1.4.11-fixture?`; dismiss it with `Cancel`.
- `Version <tag>` in About and `Open release page` come from the startup GitHub latest-release lookup (`upstreamTag`), not from the fixture catalog; the fixture patch tag appears in `Installed Upstream patch: {tag}` and `Verified for this CS2 build: {tag}`. A second startup with the same fetched tag hides `Open release page` but still shows the fetched `Version <tag>`. On the legacy profile the blocked-dialog hint says `Open the Overview page` although the page is now `Start`.
- When Local skins is enabled or installed, install/update and uninstall confirmations add the Local skins reset warning; after uninstall the plugin hidden store is removed while `skins.json` remains.
- Uninstall eligibility requires Online mode, CS2 not running, and no dependent components; a blocked dialog only offers `Dismiss`.
- Pre-install backups are counted under `instance/config/com.cs2botimprover.panel/backups/upstream/` only for `pre-install-file-backup-*.zip`; uninstall and legacy snapshot archives use `uninstall-file-backup-*.zip` in the same folder and are not included in the card count.
- Startup automatically runs the panel update check and upstream tag lookup, so Settings is not fully network-free even without pressing anything. Do not press external links or install a real patch in headless runs.
- `components` and `legacy` are synthetic fixture profiles for headless verification only; they do not prove real CS2 install/uninstall or legacy adoption behavior.