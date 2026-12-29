# Upstream patch

Upstream patch shows whether the CS2 install has an installed or verified Upstream patch, opens a read-only check-details dialog, and exposes install/update and release-page actions when a verified patch exists, and exposes uninstall and legacy-adoption actions when their preconditions are met.

## Sub-features

- `patch-status` shows the patch state in the status bar and opens check details.
- `patch-details` shows installed state, CS2 build ID, metadata match, probe counts, and failed checks for the current build.
- `patch-upstream-row` shows the upstream repository, installed/verified labels, platform, and install/update or release-page action in Panel settings.
- `patch-install` confirms and runs an install/update, writes modified non-binary files to a pre-install backup archive, and reports the backup location (not reachable in the seeded fixture).
- `patch-release` opens the upstream release page when a newer upstream tag is known.
- `patch-uninstall` confirms and uninstalls a manifest-owned Upstream patch while preserving unowned files.
- `patch-legacy-adoption` confirms adoption of a legacy Upstream install and uninstalls it after snapshotting the current files.

## How to get to it (user POV)

- Press the `Patch` item in the bottom status bar to open `Upstream patch check`.
- Open `Panel settings` and read the upstream row in the About card; use its `Install {tag}`/`Update to {tag}` button when a verified patch is available, or `Open release page` when a newer tag is known.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded baseline fixture has no Steam manifest (`steamapps/appmanifest_730.acf`) and no installed patch; network access determines the optional latest upstream tag. Use the `components` profile for `patch-uninstall` and the `legacy` profile for `patch-legacy-adoption`, as described in `local-skins.md`.

- **Status bar entry point.** On any page, run `$V auto proof1 snapshot -i`; the status bar contains `Patch: Not installed · open check details`. Press it with `$V auto proof1 press @eN --settle`; the dialog shows `Upstream patch check`, `Installed Upstream patch: Not installed`, `CS2 build ID: Unknown`, `Build metadata match: Not matched`, `Probes: 0/0 passed`, `No failed checks.`, and `Got it`. Save the snapshot and press `Got it` to close.
- **Upstream row in settings.** Press the `Panel settings` sidebar tree item. The About card shows `ed0ard/CS2-Bot-Improver`, optional `Version v1.4.10`, `Upstream patch repository`, `Installed Upstream patch: Not installed`, `No verified Upstream patch for this CS2 build.`, `CS2 platform: Windows`, and `Open release page` when a newer upstream tag is known. No `Install`/`Update` button appears because there is no verified patch for this build.
- **Install/update path (unreachable in this fixture).** A verified entry is required for the install/update action. In the seeded run no `Install {tag}`/`Update to {tag}` button exists, so the confirmation dialog (`Install Upstream patch {tag}?`/`Update Upstream patch to {tag}?`, requirement text, `Install patch` button), progress notice, and success message with backup count/path cannot be reached. Record the missing verified-entry precondition instead of forcing an install.
- **Backups read-only check.** Run `ls` on `instance/config/com.cs2botimprover.panel/backups/upstream/`; the seeded run has no such directory (Settings shows `Backups: 0`, `No pre-install file backups yet.`, and disabled `Open backup folder`). The log at `instance/app.log` contains a missing `appmanifest_730.acf` read from the installed-patch check.
- **Uninstall and legacy adoption.** Start `components` profile, open `Panel settings`, press `Uninstall patch`, confirm `Uninstall Upstream patch v1.4.10-fixture?` with `Uninstall patch`, and wait for `Upstream patch v1.4.10-fixture uninstalled.` Confirm the marker and manifest are gone. Start `legacy` profile, open `Panel settings`, press `Adopt legacy install`, press `Adopt and uninstall` on `Adopt legacy Upstream patch v1.4.11-fixture?`, wait for `Legacy Upstream patch v1.4.11-fixture adopted and uninstalled.`, and confirm the marker/manifest are gone with a snapshot archive under `/tmp/cs2bi-verify/<run-id>/instance/config/com.cs2botimprover.panel/backups/upstream/` (see `local-skins.md`).
- **Proof.** Save the settings snapshot, the patch-details dialog snapshot, the settings excerpt, the backups listing, and the log excerpt under `/tmp/cs2bi-verify/proof1/evidence/upstream-patch/`.

## Gotchas

- The clamp on what can be verified is fixture state: without `steamapps/appmanifest_730.acf` and an installed patch, the panel reports `Not installed`, `Build ID: Unknown`, `Not matched`, `0/0 passed`, and offers no install action.
- `Version v1.4.10` and the `Open release page` button depend on the startup network lookup of the latest upstream tag; if the lookup fails they may not appear. The patch state and platform labels do not depend on that lookup.
- `CS2 platform: Windows` is shown because the seeded install has no Linux marker; install/update behavior and pre-install backup creation depend on the actual patch files and should only be exercised in a fixture with a matching build manifest and verified catalog entry.
- Pre-install backup archives are stored under `instance/config/com.cs2botimprover.panel/backups/upstream/` and retain the 3 newest; do not confuse them with the one-time edit backups under `backups/tmp/cs2bi-verify/proof1/instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/`.
- Startup automatically runs the panel update check and upstream tag lookup, so the Settings page is not fully network-free even without pressing anything.
- `components` and `legacy` are synthetic fixture profiles for headless verification only; they do not prove real CS2 install/uninstall or legacy adoption behavior.
