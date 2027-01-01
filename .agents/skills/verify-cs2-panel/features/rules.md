# Rules

Rules lets a user toggle gameplay rules and set numeric timers, then writes the values into every bot config file and resets all rules to defaults after confirmation.

## Sub-features

- `rules-toggle` toggles Overtime, Friendly fire, Boosting / solid teammates, and Bunny hopping.
- `rules-fields` edits C4 timer and Molotov damage multiplier with validation.
- `rules-reset` shows a confirmation dialog and restores defaults only after confirmation.
- `rules-persist` saves changes to `config.json` and all three bot cfg files.

## How to get to it (user POV)

- Choose `Customize` in the sidebar, then choose the `Rules` tab and use the checkboxes, numeric fields, and `Reset all rules`.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has the three `my_bot_*_config.cfg` files; controls are disabled only when `my_bot_normal_config.cfg` is missing.

- **Open page.** Press the `Customize` sidebar tree item, then press the `Rules` tab radio. The page shows `Game rules`, checkboxes `Overtime` checked, `Friendly fire`, `Boosting / solid teammates`, `Bunny hopping`, visible labels `C4 timer (seconds)` with textField `C4 timer` value `40`, `Molotov damage multiplier` with textField `Molotov multiplier` value `0.5`, and `Reset all rules`.
- **Toggle a rule.** Press `Overtime`; the checkbox becomes unchecked, `config.json` shows `rules.overtime: false`, and all three cfg files show `mp_overtime_enable 0` with toast `Rules changed`.
- **Edit C4 timer.** Get the `C4 timer` field ref, fill it with `90`, then commit with `key Enter` (`--settle`). The field shows `90`, `config.json` shows `rules.c4_timer: 90` and `rules.molotov_multiplier: 0.5`, and all three cfg files show `mp_c4timer 90`.
- **Edit molotov multiplier.** Fill `Molotov multiplier` with `1.5` and press Enter. The field shows `1.5`, config shows `rules.molotov_multiplier: 1.5`, and the cfg files show `inferno_damage 60` and `inferno_damage_ct 60`.
- **Validation.** Fill `C4 timer` with `5` and press Enter; a top notice banner shows `C4 timer must be a whole number from 10 to 999.` with `Dismiss`, the field returns to `90`, and no bad value is written. Press `Dismiss` to clear it. Molotov values below 0 show `Molotov damage must be a number of 0 or more.`
- **Reset with confirmation.** Press `Reset all rules`; the dialog shows `Reset all rules?` with `Cancel` and `Reset all rules`. Press `Cancel` and confirm values stay unchanged. Press `Reset all rules` again, then press the dialog's `Reset all rules` button; wait for `Rules reset`. Overtime becomes checked, `C4 timer` shows `50`, `Molotov multiplier` shows `0.5`, config matches defaults, and all three cfg files show `mp_overtime_enable 1`, `mp_c4timer 50`, `inferno_damage 20`, and `inferno_damage_ct 20`.
- **Proof.** Save the final snapshot, screenshot, reset dialog snapshot, and read-only config/cfg excerpts under `<run>/evidence/rules/`.

## Gotchas

- Filling a numeric field alone does not persist it. Commit with `key Enter --settle` or move focus to another control; the field's submit/blur handler writes the value.
- C4 timer must be 10–999; molotov multiplier must be 0 or greater. Validation shows a top inline notice banner with `Dismiss` (not a modal) and restores the previous value.
- Rule edits update every existing bot cfg file (normal, ffa, rush); check them all. Controls are disabled only when `my_bot_normal_config.cfg` is missing; missing ffa or rush files are skipped.
- The visible field labels are `C4 timer (seconds)` and `Molotov damage multiplier`; their accessible textField names are `C4 timer` and `Molotov multiplier`. The English checkbox label is `Boosting / solid teammates`.
- `Reset all rules` opens a confirmation dialog first; pressing the page button alone does not reset. Confirm with the dialog button, and note reset defaults are C4 `50`, Molotov `0.5` even though the seeded fixture starts at `40` and `0.5`.
- If CS2 is reported running, rule edits defer with `Saved — restart CS2` and the yellow card status instead of showing the `Rules changed` toast; the seeded fixture has CS2 not running so the recipe above still sees the toast.