# Bot loadout

Bot loadout lets a user choose which bot item categories the panel randomizes and shows whether the CS2 server-guidelines file allows skins.

## Sub-features

- `items-toggle` toggles individual bot item categories.
- `items-guidelines` gates skin randomization on the guidelines setting in the server core config.
- `items-persist` saves enabled categories into `config.json` and the bot cfg files.
- `items-status` shows a per-category status indicator.

## How to get to it (user POV)

- Choose `Bot loadout` in the sidebar and use the category checkboxes.
- Hover an info icon to read the config hint.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has the three `my_bot_*_config.cfg` files and `core.json`.

- **Open page.** Press the `Bot loadout` sidebar tree item. Run `$V auto proof1 snapshot -i | rg -N '"Bot loadout"' | awk '{print $1}'` then `$V auto proof1 press @eN --settle`. The diff shows the heading `Bot loadout` and category checkboxes: `Weapon skins` unchecked, and `Bot profiles`, `Agent models`, `Music packs`, `Weapons`, `Knives`, `Gloves`, `Stickers`, `Charms` checked.
- **Toggle a category.** Press `Stickers`. Run `$V auto proof1 snapshot -i` for its ref, then `$V auto proof1 press @eN --settle`. The checkbox becomes unchecked. Read `instance/config/CS2 Bot Improver Panel/config.json` and confirm `bot_items.stickers: false`; read the three `cfg/my_bot_*_config.cfg` files and confirm each has `bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer stickers 0` (the seeded cfgs have no stickers line, so the line is appended). Press `Stickers` again to restore checked and `... stickers 1`. Toggling `Bot profiles` writes `bh_identity_mode player`/`bot` instead of a `bot_randomizer` line.
- **Guidelines gate.** Read `instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/addons/counterstrikesharp/configs/core.json`. The seeded value `FollowCS2ServerGuidelines: true` leaves `Weapon skins` enabled and unchecked. Press `Weapon skins`: it becomes checked, `core.json` shows `"FollowCS2ServerGuidelines": false`, and `config.json` shows `bot_items.skins: true`. Press it again to restore `FollowCS2ServerGuidelines: true`, unchecked, and `bot_items.skins: false`.
- **Proof.** Save the page snapshot and screenshot:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot > /tmp/cs2bi-verify/proof1/evidence/bot-loadout/final.txt`
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/bot-loadout/final.png`
  Record the checkbox state before and after, the config excerpt, and the cfg/core.json excerpt.

## Gotchas

- `Weapon skins` is disabled only when `core.json` is missing or invalid, or when no CS2 folder is selected. With `FollowCS2ServerGuidelines: true` the checkbox is enabled and unchecked, and pressing it writes `false`.
- `Weapon skins` changes only `core.json` and `bot_items.skins`; `Bot profiles` writes `bh_identity_mode`; the other categories write `bot_randomizer` lines. Check all three cfg files for the cfg-backed categories.
- The status dot has four states (green ok, red missing cfg or invalid core, yellow pending restart while CS2 is running, grey/off when no CS2 folder is set) and is visual only; use the screenshot when status color matters.
- Refs change after each toggle because the page redraws; re-snapshot before pressing another checkbox.
