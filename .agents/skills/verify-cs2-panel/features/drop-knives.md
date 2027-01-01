# Knife hotkey

Knife hotkey lets a user enable the knife-drop bind, choose which knife subclasses the bind cycles through, assign the key that triggers it, and save the result into the panel config and the CS2 bot config files.

## Sub-features

- `knives-enable` toggles knife drops on and off.
- `knives-select` toggles individual knife subclasses in the drop list.
- `knives-bind` captures a replacement bind key from the keyboard.
- `knives-persist` persists the selection and bind into `config.json` and the bot cfg files.

## How to get to it (user POV)

- Choose `Customize` in the sidebar, then choose the `Knife hotkey` tab.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded CS2 fixture has the three `my_bot_*_config.cfg` files, so the controls are enabled.

- **Open page.** Find the `Customize` sidebar ref, press it, then press the `Knife hotkey` radio. The page shows `Knife hotkey`, the switch `Knife hotkey enabled` checked, `Trigger key`, search field `Search knives`, `Clear`, `Select all shown`, the 20 knife buttons from `Bayonet (500)` to `Kukri Knife (526)`, `Bayonet (500)` and `Classic Knife (503)` checked, and `2 selected`.
- **Select a knife.** Press `Karambit (507)`. Run `$V auto proof1 snapshot -i` for its ref, then press it. The button shows checked and the count shows `3 selected`. Read `$STATE/config.json` and confirm `drop_knife_subclasses` includes `"507"`; read `$CSGO/cfg/my_bot_normal_config.cfg` and confirm the bind line includes `subclass_create 507`.
- **Disable hotkey.** Press the `Knife hotkey enabled` switch. The switch becomes unchecked; `config.json` shows `drop_knives_enabled: false`, all three cfg files show `mp_drop_knife_enable 0`, and the cfg bind line remains with an `unbind <key>` line.
- **Re-enable and capture bind key.** Press `Knife hotkey enabled` again; the switch becomes checked. Press `Trigger key`, then send `key a` (`$V auto proof1 key a --settle`). Capture mode ends (`Press any key…` and `Cancel` disappear), `Trigger key` displays `a`, `config.json` shows `"drop_knife_bind": "a"`, and the cfg bind line starts with `bind a` while the old `unbind` lines are removed.
- **Proof.** Save the final page snapshot and screenshot under `<run>/evidence/drop-knives/`, and copy read-only excerpts of `config.json` and the three `cfg/my_bot_*_config.cfg` files.

## Gotchas

- Use the switch role/label `Knife hotkey enabled` (a switch, not a checkbox), and use the button label `Trigger key` rather than `Bind key`.
- With a minimal fixture that lacks the cfg files, the page shows `No knives selected`, the switch is disabled, and knife tiles no-op; use the seeded baseline fixture.
- Knife labels include the subclass id in parentheses, for example `Karambit (507)`. Match the full label.
- Letter keys are stored lowercase: sending `key a` writes `"drop_knife_bind": "a"` and `bind a ...`, not uppercase `A`.
- While capture mode is active, ordinary keys change the bind instead of triggering shortcuts. Press `Escape` to cancel capture.
- Sidebar and list refs change when the page redraws; re-snapshot before each new control.
- The bind key written to config and cfg is only verified by reading both files; the UI label alone is not persistence proof.