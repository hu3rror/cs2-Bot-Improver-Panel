# Drop Knives

Drop Knives lets a user enable the knife-drop bind, choose which knife subclasses the bind cycles through, assign the key that triggers it, and save the result into the panel config and the CS2 bot config files.

## Sub-features

- `knives-enable` toggles knife drops on and off.
- `knives-select` toggles individual knife subclasses in the drop list.
- `knives-bind` captures a replacement bind key from the keyboard.
- `knives-persist` persists the selection and bind into `config.json` and the bot cfg files.

## How to get to it (user POV)

- Choose `Drop Knives` in the sidebar.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded CS2 fixture is present; it has the three `my_bot_*_config.cfg` files, so the controls are enabled.

- **Open page.** Find the sidebar ref and press it. Run:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot -i | rg -N '"Drop Knives"' | awk '{print $1}'`
  then `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 press @eN --settle`.
  The diff shows the heading `Drop Knives`, the switch `Drop knives enabled` checked, `Bind key`, the 20 knife buttons from `Bayonet (500)` to `Kukri Knife (526)`, `Bayonet (500)` and `Classic Knife (503)` checked, and `2 selected`.
- **Select a knife.** Press `Karambit (507)`. Run `$V auto proof1 snapshot -i` to get its ref, then `$V auto proof1 press @eN --settle`. The button shows checked and the count reads `3 selected`. Read `instance/config/CS2 Bot Improver Panel/config.json` and confirm `drop_knife_subclasses` includes `507`; read `instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo/cfg/my_bot_normal_config.cfg` and confirm the bind line includes `subclass_create 507`.
- **Disable drops.** Press the `Drop knives enabled` switch. Run `$V auto proof1 press @eN --settle`. The switch becomes unchecked; `config.json` shows `drop_knives_enabled: false` and the cfg files show `mp_drop_knife_enable 0`.
- **Capture bind key.** Re-enable drops, press the `Bind key` button, then send a key. Run `$V auto proof1 press @eN --settle`, then `$V auto proof1 key a --settle`. Capture mode ends (the `Cancel` button and checked state on `Bind key` disappear), the `Bind key` field displays `a`, `config.json` shows `"drop_knife_bind": "a"`, and the cfg bind line starts with `bind a` and uses that key.
- **Proof.** Save the final page snapshot and screenshot:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot > /tmp/cs2bi-verify/proof1/evidence/drop-knives/final.txt`
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/drop-knives/final.png`
  Also copy the relevant read-only config and cfg excerpts into the evidence directory.

## Gotchas

- With a minimal fixture that lacks the `cfg` files, the page shows `No knives selected`, the switch is disabled, and nothing can be verified; use the seeded baseline fixture.
- Knife labels include the subclass id in parentheses, for example `Karambit (507)`. Match the full label.
- Letter keys are stored lowercase: sending `key a` writes `"drop_knife_bind": "a"` and `bind a ...`, not uppercase `A`.
- While capture mode is active, ordinary keys change the bind instead of triggering shortcuts. Press `Escape` to cancel capture.
- Sidebar and list refs change when the page redraws; re-snapshot before each new control.
- The bind key written to config and cfg is only verified by reading both files; the UI label alone is not persistence proof.
