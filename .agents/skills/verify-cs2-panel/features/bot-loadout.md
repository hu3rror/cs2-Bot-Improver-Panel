# Bot items

Bot items lets a user choose which bot item categories the panel randomizes and shows whether the CS2 server-guidelines file allows skins.

## Sub-features

- `items-toggle` toggles individual bot item categories.
- `items-guidelines` gates `Weapon skins` on `FollowCS2ServerGuidelines` in `core.json` and confirms before turning it off.
- `items-persist` saves enabled categories into `config.json`, the bot cfg files, or `core.json` depending on the category.
- `items-status` shows a per-category status indicator and a warning banner while the guideline check is off.

## How to get to it (user POV)

- Choose `Customize` in the sidebar, then choose the `Bot items` tab and use the category checkboxes.
- Hover an info icon to read the config hint; turning `Weapon skins` on opens the `Enable random weapon skins?` confirmation dialog.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has the three `my_bot_*_config.cfg` files and `core.json` with `FollowCS2ServerGuidelines: true`.

- **Open page.** Press sidebar `Customize`, then the `Bot items` tab radio. The page shows `Bot items` and category checkboxes: `Weapon skins` unchecked, and `Bot profiles`, `Agent models`, `Music packs`, `Weapons`, `Knives`, `Gloves`, `Stickers`, `Charms` checked, each with `On`/`Off` text and a status dot.
- **Guidelines gate and confirmation.** Read `$CSGO/addons/counterstrikesharp/configs/core.json`: seeded value is `"FollowCS2ServerGuidelines": true`. Press `Weapon skins`; the dialog shows `Enable random weapon skins?` with `Cancel` and `Turn off guideline check and enable`. Press `Cancel` and confirm the checkbox stays unchecked and `core.json` is unchanged. Press `Weapon skins` again and confirm with `Turn off guideline check and enable`; wait for `Bot items changed`. Confirm `Weapon skins` is checked and `Off` changes to `On`, `core.json` shows `"FollowCS2ServerGuidelines": false`, `config.json` shows `bot_items.skins: true`, and the warning `Server-guideline check is OFF. Weapon skins are enabled; some servers may flag this configuration.` appears. Press `Weapon skins` again to turn it off; it writes `true` back without a confirmation dialog and shows unchecked / `Off` / `bot_items.skins: false`.
- **Toggle cfg-backed category.** Press `Stickers`; wait for `Bot items changed`. The checkbox becomes unchecked and `Off`; read `$STATE/config.json` for `bot_items.stickers: false` and the existing `cfg/my_bot_*_config.cfg` files (all three in the seeded fixture) for `bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer stickers 0`. Press `Stickers` again to restore `stickers 1` and checked / `On`.
- **Toggle Bot profiles.** Press `Bot profiles` to off; confirm `bot_items.profiles: false` and the existing cfg files show `bh_identity_mode bot`. Press again to restore `On` with `bh_identity_mode player`.
- **Proof.** Save snapshots and screenshots under `<run>/evidence/bot-loadout/`, plus read-only excerpts of `$STATE/config.json`, `core.json`, and the cfg files.

## Gotchas

- `Weapon skins` is the only category that writes `core.json` and shows a confirmation dialog when enabling; `Bot profiles` writes `bh_identity_mode player` when on and `bot` when off; the other categories write `bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer <key> 0|1` to every existing bot cfg file (missing files are skipped).
- `Weapon skins` is disabled when `core.json` is missing or invalid; with `FollowCS2ServerGuidelines: true` the checkbox is enabled and unchecked.
- Status dots are visual only (green, red, yellow pending restart when CS2 is running); use a screenshot when the dot color matters. With no CS2 folder selected the page shows the choose-directory prompt instead of the category list, so the grey `off` dot is not reachable in a headless recipe.
- Refs change after each toggle because the page redraws; re-snapshot before pressing another checkbox.
- The seeded cfgs have no `stickers` line initially, so the first toggle appends the line to all three files.