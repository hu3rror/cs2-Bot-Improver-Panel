# Overview

Overview is the landing page that shows the game mode, bot difficulty, aim style, grenade style, start button, and the global status bar with file-check and patch shortcuts. It covers the dashboard cards and status-bar dialogs that other recipes rely on.

## Sub-features

- `overview-mode` switches between `Online play` and `Play against bots`, provides `Start CS2`, and shows the Bot-only `Enable local skins` checkbox below the mode row.
- `overview-local-skins` reflects feature, preference, plugin installation, and CS2 run state, opens the Local skins page, and never installs or uninstalls directly.
- `overview-difficulty` switches bot difficulty between `Low`, `Medium`, and `High`.
- `overview-aim` switches aim style between `Head`, `Mixed`, and `Body`.
- `overview-nades` switches grenade style between `Max`, `More`, `Normal`, `Less`, and `Off`.
- `overview-files` shows the file-check count and opens the `Files not found` dialog.
- `overview-status` shows CS2 run state and opens the patch check details.

## How to get to it (user POV)

- After choosing a language on first run, the panel opens on `Overview`; choose `Overview` in the sidebar to return.
- Use the segmented controls on the four cards, the Bot-only `Enable local skins` checkbox, the `Start CS2` button, and the status-bar buttons `Show missing files` and `Patch: ... · open check details`.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has an online `gameinfo.gi`, bot profiles, and the three `my_bot_*_config.cfg` files; no real Steam/CS2 is running.

- **Open page.** The default page after dismissing the language dialog is Overview. Run `$V auto proof1 snapshot`; the diff shows `Overview`, `Game mode` with radios `Online play` checked and `Play against bots`, `Start CS2`, `Bot difficulty` with `Medium` checked, `Aim style` with `Head` checked, `Grenade style` with `More` checked, and the status bar `CS2 Not running Show missing files Patch: Not installed · open check details`.
- **Switch game mode.** Press `Play against bots`. Run `$V auto proof1 press @eN --settle`, then `$V auto proof1 wait --text "Mode changed"`. Confirm the `Enable local skins` checkbox appears below the mode row, is unchecked, and is disabled with `Turn on the Local skins feature on the Local skins page.` and `Open Local skins`; pressing the link opens the Local skins page while Online hides the checkbox. Read `instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/gameinfo.gi` and confirm the bot search paths (`Game csgo/overrides/botprofile.vpk` and `Game csgo/addons/metamod`) appear, and `config.json` shows `mode: "bots"`, `insecure: true`. Press `Online play` to restore the seeded gameinfo and `mode: "online"`, `insecure: false`.
- **Switch difficulty.** Press `High`; confirm `Bot difficulty changed`, `overrides/botprofile.vpk` contains `profile High`, and `config.json` shows `difficulty: "High"`. Press `Medium` to restore `profile Medium` and `"Medium"`.
- **Overview local skins states.** On a fresh profile, switch to Bot mode while the feature is off: the checkbox is visible, unchecked, and disabled, with the feature-off hint and `Open Local skins`. Press `Open Local skins` and confirm the Local skins page opens. In Local skins, turn `Enable local skins` on and `Enable local skins in Bot mode` on; the plugin installs unless CS2 is reported running. Return to Overview and confirm the checkbox is checked and disabled. With the feature on and preference off, the checkbox is unchecked, disabled, and offers `Open Local skins`. If the plugin is not installed while both are on, the checkbox is checked and disabled with `Not installed` and `Open Local skins`. When a fixture reports CS2 running, the checkbox is disabled with `Close Counter-Strike 2 to change local skins loading.`; the headless baseline never reports CS2 running, so use the unit/integration tests for that state.
- **Switch aim style.** Press `Body`; confirm `Aim preset changed`, all three `cfg/my_bot_*_config.cfg` files show `bot_aim body`, and `config.json` shows `aim: "body"`. Press `Head` to restore.
- **Switch grenade style.** Press `Normal`; confirm `Grenade preset changed`, all three `cfg/my_bot_*_config.cfg` files show `bot_nades normal`, and `config.json` shows `nades: "normal"`. Press `More` to restore.
- **File check dialog.** Press `Show missing files`; the dialog shows `Files not found (557)`, a list whose first item is `Panel.exe`, and `Got it`. Press `Got it` to close.
- **Patch details dialog.** Press `Patch: Not installed · open check details`; the dialog shows `Upstream patch check`, `Installed Upstream patch: Not installed`, `CS2 build ID: Unknown`, `Build metadata match: Not matched`, `Probes: 0/0 passed`, `No failed checks.`, and `Got it`. Press `Got it` to close.
- **Proof.** Save snapshots and a screenshot in `/tmp/cs2bi-verify/proof1/evidence/overview/`, plus read-only excerpts of `config.json`, `gameinfo.gi`, `overrides/botprofile.vpk`, and the three `cfg/my_bot_*_config.cfg` files.

## Gotchas

- Do not press `Start CS2` in headless runs; it launches an external Steam/CS2 process and is not observable. The panel always shows `CS2 Not running` because no real CS2 process exists.
- After first-run dismissal, `config.json` may still hold its default `mode: "bots"`, `insecure: true` even though Overview selects `Online play` from the seeded `gameinfo.gi`; the stored mode matches the card after the first mode selection.
- The seeded fixture has no `backup/Online` or `backup/WithBots` files and no Steam `userdata`/`localconfig.vdf`; the mode tooltip reports `No online or bot gameinfo backup was found.`, and launch-options writes cannot be proven headless (no file to update).
- Notice banners, the inconsistent bot-config warning, and the choose-directory prompt are absent in the seeded baseline; the notice banner becomes reachable via an invalid Rules edit, but the other two need a modified fixture.
- The seeded baseline starts with `local_skins_feature_enabled: false` and `local_skins_bot_load: true`; the Overview local-skins checkbox is absent in Online mode and only appears in Bot mode.
- The file-check count comes from the catalog entry for the detected platform (`CS2 platform: Windows`, 566 files with 9 present in the seed, so `557 not found`); it may change when the catalog updates.
- Refs change after each card action; re-snapshot before pressing the next control.
