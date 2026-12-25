# Rules

Rules lets a user toggle gameplay rules and set numeric timers, then writes the values into every bot config file and resets all rules to defaults.

## Sub-features

- `rules-toggle` toggles Overtime, Friendly fire, Boosting / solid enemies, and Bunny hopping.
- `rules-fields` edits the C4 timer and molotov multiplier with validation.
- `rules-reset` restores all rule defaults.
- `rules-persist` saves changes to `config.json` and all three bot cfg files.

## How to get to it (user POV)

- Choose `Rules` in the sidebar and use the checkboxes, numeric fields, and `Reset all rules`.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has the three `my_bot_*_config.cfg` files; rule controls are disabled without them.

- **Open page.** Press the `Rules` sidebar tree item. Run `$V auto proof1 snapshot -i | rg -N '"Rules"' | awk '{print $1}'` then `$V auto proof1 press @eN --settle`. The diff shows checkboxes `Overtime` checked, `Friendly fire`, `Boosting / solid enemies`, `Bunny hopping`, text fields `C4 timer` value `40` and `Molotov multiplier` value `0.5`, and the button `Reset all rules`.
- **Toggle a rule.** Press `Overtime`. Run `$V auto proof1 press @eN --settle`. The checkbox becomes unchecked; `config.json` shows `rules.overtime: false` and all three cfg files show `mp_overtime_enable 0`.
- **Edit C4 timer.** Get the `C4 timer` field ref and fill it, then commit with Enter:
  `$V auto proof1 fill @eN "90"` then `$V auto proof1 key Enter --settle`.
  The field shows `90`; `config.json` shows `rules.c4_timer: 90`; all three cfg files show `mp_c4timer 90`.
- **Edit molotov multiplier.** Fill the `Molotov multiplier` field with `1.5` and press Enter. The field shows `1.5`, config shows `rules.molotov_multiplier: 1.5`, and the cfg files show `inferno_damage 30` and `inferno_damage_ct 30`.
- **Reset.** Press `Reset all rules`. Run `$V auto proof1 press @eN --settle`. Overtime is checked, C4 timer is `50`, Molotov multiplier is `0.5`, config matches defaults, and the cfg files show `mp_overtime_enable 1`, `mp_c4timer 50`, and inferno damage `20`.
- **Proof.** Save the final snapshot, screenshot, and read-only config/cfg excerpts:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot > /tmp/cs2bi-verify/proof1/evidence/rules/final.txt`
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/rules/final.png`

## Gotchas

- Filling a numeric field alone does not persist it. Commit with `key Enter --settle` or move focus to another control; the field's submit/blur handler writes the value.
- C4 timer must be between 10 and 999; molotov multiplier must be 0 or greater. Out-of-range values raise a panel error dialog and are not written. Verify validation separately, then restore a valid value.
- Rule edits update all three bot cfg files (normal, ffa, rush); check them all.
- The seeded fixture gives `C4 timer` value `40` and `Molotov multiplier` value `0.5`; reset changes them to `50` and `0.5`.
- Controls are disabled if the seeded cfg files are missing; report the fixture gap instead of pressing disabled controls.
