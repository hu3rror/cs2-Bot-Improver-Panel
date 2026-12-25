# Bot loadout

Bot loadout lets a user choose which bot item categories the panel randomizes and shows whether the CS2 server-guidelines file allows skins.

## Sub-features

- `items-toggle` toggles individual bot item categories.
- `items-guidelines` gates skin randomization on the guidelines setting in the server core config.
- `items-persist` saves enabled categories into `config.json` and the bot cfg files.
- `items-status` shows a per-category status indicator.

## How to get to it (user POV)

- Choose `Bot loadout` in the sidebar and use the category checkboxes.
- Hover or focus an info icon to read the config hint.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has the three `my_bot_*_config.cfg` files and `core.json`.

- **Open page.** Press the `Bot loadout` sidebar tree item. Run `$V auto proof1 snapshot -i | rg -N '"Bot loadout"' | awk '{print $1}'` then `$V auto proof1 press @eN --settle`. The diff shows the heading `Bot loadout` and category checkboxes: `Weapon skins`, `Bot profiles`, `Agent models`, `Music packs`, `Weapons`, `Knives`, `Gloves`, `Stickers`, `Charms`.
- **Toggle a category.** Press `Stickers`. Run `$V auto proof1 snapshot -i` for its ref, then `$V auto proof1 press @eN --settle`. The checkbox changes state. Read `instance/config/CS2 Bot Improver Panel/config.json` and confirm `bot_items` changed; read the three `cfg/my_bot_*_config.cfg` files and confirm the matching `bot_randomizer` lines changed. Restore the checkbox afterward.
- **Guidelines gate.** Read `instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/addons/counterstrikesharp/configs/core.json`. The seeded value `FollowCS2ServerGuidelines: true` means `Weapon skins` is shown disabled or forced off; do not claim skins are toggleable in this fixture. To test the other gate, use a fresh fixture or seed with the flag set to false, then restart the instance and confirm `Weapon skins` is toggleable only when skins are available.
- **Proof.** Save the page snapshot and screenshot:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot > /tmp/cs2bi-verify/proof1/evidence/bot-loadout/final.txt`
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/bot-loadout/final.png`
  Record the checkbox state before and after, the config excerpt, and the cfg excerpt.

## Gotchas

- `Weapon skins` is disabled when `core.json` is missing or invalid, or when `FollowCS2ServerGuidelines` is true. The seeded fixture uses true.
- `bot_items` toggles write all three bot cfg files; check the normal, ffa, and rush files rather than only one.
- The status dot (green, red, yellow) is visual only and may not appear in a text-only snapshot. Use the screenshot when status color matters.
- Refs change after each toggle because the page redraws; re-snapshot before pressing another checkbox.
