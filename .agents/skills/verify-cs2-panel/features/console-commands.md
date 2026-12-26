# Console commands

Console commands lets a user copy common CS2 console commands, build parameterized bot commands, copy team roster blocks, and copy team-buy commands.

## Sub-features

- `cmd-quick` copies fixed quick commands.
- `cmd-bot-kick` copies `bot_kick` with an optional bot name, or fixed split-menu variants `bot_kick t` / `bot_kick ct`.
- `cmd-bot-add` copies `bot_add` with an optional bot name, or fixed split-menu variants `bot_add_t` / `bot_add_ct`.
- `cmd-bot-quota` copies `bot_quota` with a numeric amount.
- `cmd-team` copies a roster block for CT or T and copies a coordinator team-buy command.
- `cmd-aim-nades` copies fixed aim and nade commands.

## How to get to it (user POV)

- Choose `Console commands` in the sidebar.
- Use quick-copy buttons, parameterized bot command fields and buttons, roster controls, team-buy controls, and aim/nade buttons.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has `core.json` and the three bot cfg files.

- **Open page.** Press the `Console commands` sidebar tree item. Run `$V auto proof1 snapshot -i | rg -N '"Console commands"' | awk '{print $1}'` then `$V auto proof1 press @eN --settle`. The diff shows quick-copy buttons `scouts_on`, `scouts_off`, `status`, `mp_restartgame 1`; bot inputs: two `Bot name` fields, `Amount`, disabled buttons `bot_kick`, `bot_add`, `bot_quota`, and menu buttons `bot_kick t / bot_kick ct` and `bot_add_t / bot_add_ct`; roster `Roster` value `1win`, radios `CT` checked and `T`, button `Copy block`; team-buy `TEAM BUY` value `elite`, button `bot_buy`; aim buttons `bot_aim head`, `bot_aim mixed`, `bot_aim body`; and nade buttons `bot_nades max`, `bot_nades more`, `bot_nades normal`, `bot_nades less`, `bot_nades off`.
- **Quick copy.** Press `scouts_on`. Run `$V auto proof1 press @eN --settle`. The automation reports a toast or announcement with the copied confirmation (`Copied to clipboard`); failure shows `Could not copy`. Use `$V auto proof1 wait --text "Copied to clipboard"` if the toast is delayed.
- **Parameterized kick.** Fill the first `Bot name` field with `bot1` and press `bot_kick`:
  `$V auto proof1 snapshot -i` to get refs, `$V auto proof1 fill @eN "bot1"`, then `$V auto proof1 press @eN --settle`.
  The `bot_kick` button becomes enabled after non-whitespace input; pressing it shows the copied confirmation. Open the split-menu arrow with `press` on its `menuButton` ref; the menu items are `bot_kick t` and `bot_kick ct`, and choosing one shows the copied confirmation. Split-menu variants copy only the variant text, not the entered bot name.
- **Quota.** Fill `Amount` with `5`; the `bot_quota` button enables, and pressing it shows the copied confirmation. Non-digit input is filtered by the field.
- **Team block and team buy.** Keep `CT` selected and press `Copy block`; the copied confirmation appears. Switch to `T`, press `Copy block`, and confirm the copied confirmation again. Keep `TEAM BUY` at `elite` and press `bot_buy`; the copied confirmation appears.
- **Aim and nade commands.** Press `bot_aim head` and `bot_nades more`; each shows the copied confirmation.
- **Proof.** Save the page snapshot, a screenshot, and the copy toast/announcement text:
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 snapshot > /tmp/cs2bi-verify/proof1/evidence/console-commands/final.txt`
  `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 screenshot /tmp/cs2bi-verify/proof1/evidence/console-commands/final.png`

## Gotchas

- The headless fake desktop clipboard is a stub. Copy success is proven by the toast/announcement, not by reading clipboard contents; only a real desktop run can verify the exact copied text.
- `bot_kick`, `bot_add`, and `bot_quota` buttons stay disabled until their field has non-whitespace content. Fill the field, then re-snapshot or use the changed ref.
- Split-menu variants (`bot_kick t`, `bot_kick ct`, `bot_add_t`, `bot_add_ct`) copy the fixed variant string only; the optional bot name applies to the main `bot_kick` / `bot_add` buttons.
- Split menu buttons are opened with `press`; use the popup items from the resulting diff.
- Toast feedback can arrive after the action settles; use `wait --text "Copied to clipboard"` instead of assuming the first frame.
- Offscreen items in the nade and team-buy cards still appear in a full snapshot with an `offscreen` marker and can be pressed by ref; use plain `snapshot` when a compact `snapshot -i` omits them.
