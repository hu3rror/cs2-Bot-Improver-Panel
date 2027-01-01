# Overview

The `Start` page is the landing dashboard. It shows the game-mode card with mode switching, `Start CS2`, a fixed status row when a status message applies, and the Bot-only Local skin plugin status row, plus Bot difficulty, Aim target, and Grenade preset cards and the global status bar with file-check and patch shortcuts.

## Sub-features

- `overview-mode` switches between `Online mode` and `Play against bots`, shows status text below the mode selector only when a message applies (`Switching mode...`, a blocked reason, `CS2 is running`, or a pending restart message), hides that row while ready, and enables `Start CS2` only when the current mode can start.
- `overview-local-skins` shows the Bot-only `Local skin plugin` status link row below the status area, opens the Local skins page, and never installs or uninstalls directly.
- `overview-difficulty` switches bot difficulty between `Low`, `Medium`, and `High`; `Custom` is disabled without an installed custom difficulty profile.
- `overview-aim` switches aim target between `Head`, `Mixed`, and `Body`.
- `overview-nades` switches grenade preset between `Max`, `More`, `Normal`, `Less`, and `Off`.
- `overview-files` shows `Show missing files` when the file check is red and opens the `Files not found` dialog.
- `overview-status` shows CS2 run state and opens the patch check details.

## How to get to it (user POV)

- After choosing a language on first run, the panel opens on `Start`; choose `Start` in the sidebar to return.
- Use the mode segmented control, the Bot-only `Local skin plugin` link row, `Start CS2`, the difficulty/aim/grenade segmented controls, and the status-bar buttons `Show missing files` and `Patch: ... · open check details`.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The baseline fixture has an online `gameinfo.gi`, bot profiles, and the three `my_bot_*_config.cfg` files; no real Steam/CS2 is running.
- Bot-mode checks need the `legacy` or `components` profile because switching from Online to Bot mode requires an installed Upstream patch; the baseline profile shows the `Install the Upstream patch before switching to Bot mode.` error instead.

- **Open page.** Run `$V auto proof1 snapshot`. The sidebar and heading are `Start`, with `Game mode`, radios `Online mode` checked and `Play against bots`, no status text row on the Online ready state, `Start CS2`, `Bot difficulty` with `Medium` checked and `Custom` disabled with `Custom difficulty requires installed Low/Medium or Medium/High profiles.`, `Aim target` with `Head` checked, `Grenade preset` with `More` checked, and the status bar `CS2 Not running Show missing files Patch: Not installed · open check details`.
- **Switch game mode (legacy/components).** Press `Play against bots`; the segmented radio moves immediately and the status row below the selector can show `Switching mode...` while the switch runs asynchronously. Wait for `Mode changed`. On `legacy`, the status row hides when ready, the Bot-only row `Local skin plugin: Feature off` appears below it, and pressing the `Local skin plugin` link opens `Customize` > `Local skins`. On `components`, the status row below the selector shows `Upstream patch not verified` with `Open Settings` at the right and disabled `Start CS2`; its `Local skin plugin` link still opens `Customize` > `Local skins`. Read `gameinfo.gi` for `Game csgo/overrides/botprofile.vpk` and `Game csgo/addons/metamod`, and `$STATE/config.json` for `mode: "bots"`, `insecure: true`. Press `Online mode` to restore the seeded gameinfo and `mode: "online"`, `insecure: false`. On the baseline profile, pressing `Play against bots` shows transient `Switching mode...`, then a `Panel error` dialog with `Install the Upstream patch before switching to Bot mode.`; press `Got it`, confirm the radio returns to `Online mode`, and dismiss the inline notice banner with `Dismiss`.
- **Blocked readiness.** With Bot mode selected and a missing file or unverified/missing patch, the mode card shows the reason text on the status row below the selector (for example `1 not found`, `Upstream patch not installed`, or on `components` `Upstream patch not verified` with `Open Settings` at the right) and disables `Start CS2`. With CS2 reported running or a pending mode switch it shows `CS2 is running` or `Current: ...; restart CS2 to switch to ...` on the same row and disables `Start CS2`; during an async switch it shows `Switching mode...`.
- **Switch difficulty.** Press `High`; confirm `Bot difficulty changed`, `overrides/botprofile.vpk` contains `profile High`, and `config.json` shows `difficulty: "High"`. Press `Medium` to restore `profile Medium` and `"Medium"`.
- **Switch aim style.** Press `Body`; confirm `Aim preset changed`, all three `cfg/my_bot_*_config.cfg` files show `bot_aim body`, and `config.json` shows `aim: "body"`. Press `Head` to restore.
- **Switch grenade style.** Press `Normal`; confirm `Grenade preset changed`, all three `cfg/my_bot_*_config.cfg` files show `bot_nades normal`, and `config.json` shows `nades: "normal"`. Press `More` to restore.
- **File check dialog.** Press `Show missing files`; the baseline dialog shows `Files not found (557)`, a list whose first item is `Panel.exe`, and `Got it`. Press `Got it` to close.
- **Patch details dialog.** Press `Patch: Not installed · open check details`; the baseline dialog shows `Upstream patch check`, `Installed Upstream patch: Not installed`, `CS2 build ID: Unknown`, `Build metadata match: Not matched`, `Probes: 0/0 passed`, `No failed checks.`, and `Got it`. Press `Got it` to close.
- **Proof.** Save snapshots and screenshots in `<run>/evidence/overview/`, plus read-only excerpts of `config.json`, `gameinfo.gi`, `overrides/botprofile.vpk`, and the three `cfg/my_bot_*_config.cfg` files.

## Gotchas

- Do not press `Start CS2` in headless runs; it launches an external Steam/CS2 process and is not observable. The panel always shows `CS2 Not running` unless a fixture or test reports CS2 running.
- Readiness follows the current mode: Online is ready with no status text even when files or the Upstream patch are missing or unverified; missing files and patch problems only block Bot mode. The status bar still shows file-check and patch state independently.
- The mode tooltip only shows `Online mode keeps the normal game mode. Bot mode loads the bot addons and uses -insecure.` The seeded fixture has no `backup/Online` or `backup/WithBots` files and no Steam `userdata`/`localconfig.vdf`; launch-options writes cannot be proven headless (no file to update).
- Notice banners are absent on the seeded Start page but appear after an invalid Rules edit or a failed baseline mode switch (`Install the Upstream patch before switching to Bot mode.` with `Dismiss`). The inconsistent bot-config warning and the choose-directory prompt need a modified fixture.
- `components` and `legacy` differ in Bot-mode readiness: only `legacy` reaches the ready state with no status text; `components` shows `Upstream patch not verified` because its synthetic probe does not match.
- The baseline file check reports 557 of 566 catalog files missing; the `components` and `legacy` fixture catalogs report `File check 1/1 present`. The count follows the active catalog entry for the detected platform (`CS2 platform: Windows`).
- Refs change after each card action; re-snapshot before pressing the next control.