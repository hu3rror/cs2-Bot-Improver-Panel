# Console commands

Console commands lets a user copy common CS2 console commands, build parameterized bot commands, copy team roster blocks, and copy team-buy commands. It only copies text to the clipboard and never runs commands or changes saved presets.

## Sub-features

- `cmd-quick` copies fixed quick commands from the `MATCH MODE`, `SERVER LINK`, and `RESTART MATCH` rows.
- `cmd-bot-kick` copies `bot_kick` with an optional bot name, or fixed split-menu variants `bot_kick t` / `bot_kick ct`.
- `cmd-bot-add` copies `bot_add` with an optional bot name, or fixed split-menu variants `bot_add_t` / `bot_add_ct`.
- `cmd-bot-quota` copies `bot_quota` with a numeric amount.
- `cmd-team` copies a roster block for CT or T with the selected roster.
- `cmd-buy` copies the team-buy command for the selected `TEAM BUY` weapon value.
- `cmd-aim-nades` copies fixed aim and nade commands.

## How to get to it (user POV)

- Choose `Commands` in the sidebar; the page heading is `Console commands`.
- Use quick-copy buttons, parameterized bot command fields and buttons, roster controls, team-buy controls, and aim/nade buttons.
- Most command buttons have the label `Copy {cmd}`; the roster block button is `Copy block`, and the split-menu triggers are `bot_kick t / bot_kick ct` and `bot_add_t / bot_add_ct`.

## Driving it with mygo-automation

Preconditions:

- Instance `proof1` is healthy and the language dialog has been dismissed with `English`.
- The seeded fixture has `core.json` and the three bot cfg files.

- **Open page.** Press the `Commands` sidebar tree item. The heading is `Console commands`; quick buttons are `Copy scouts_on`, `Copy scouts_off`, `Copy status`, `Copy mp_restartgame 1`; `BOT CONTROL` has two `Bot name` text fields, `Amount`, disabled `Copy bot_kick`, `Copy bot_add`, `Copy bot_quota`, and menu buttons `bot_kick t / bot_kick ct` and `bot_add_t / bot_add_ct`; `ADD ROSTERS` has `Roster` value `1win`, radios `CT` checked and `T`, button `Copy block`; `TEAM BUY` has popUpButton value `elite` and `Copy bot_buy`; `BOT AIM TARGET` has `Copy bot_aim head`/`mixed`/`body`; `GRENADE PRESET` has `Copy bot_nades max`/`more`/`normal`/`less`/`off`.
- **Quick copy.** Press `Copy scouts_on`, settle, and wait for the toast text `Copied. In CS2, press ~ to open the console, then Ctrl+V and Enter.` (not `Copied to clipboard`); failure text is `Could not copy`.
- **Parameterized kick and quota.** Fill the first `Bot name` field with `bot1` and press `Copy bot_kick`; the button enables and the same copy toast appears. Open the split-menu button (`bot_kick t / bot_kick ct`) and choose a variant item; the same copy toast appears and the variant copies only its fixed text. Fill `Amount` with `5`, press `Copy bot_quota`, and wait for the copy toast. Non-digit input is filtered.
- **Team block and team buy.** Keep `CT` selected and press `Copy block`; wait for the copy toast. Press `T`, press `Copy block`, and confirm the copy toast again. Keep `TEAM BUY` at `elite` and press `Copy bot_buy`; confirm the copy toast.
- **Aim and nade commands.** Press `Copy bot_aim head` and `Copy bot_nades more`; each shows the copy toast.
- **Proof.** Save snapshots and screenshots under `<run>/evidence/console-commands/`, including the copy toast text.

## Gotchas

- The headless fake desktop clipboard is a stub. Copy success is proven by the toast text, not by reading clipboard contents; only a real desktop run can verify the exact copied text.
- `Copy bot_kick`, `Copy bot_add`, and `Copy bot_quota` stay disabled until their field has non-whitespace or numeric content; fill the field, then re-snapshot for fresh refs.
- Split-menu variants (`bot_kick t`, `bot_kick ct`, `bot_add_t`, `bot_add_ct`) copy fixed text only; the optional bot name applies to the main `Copy bot_kick` / `Copy bot_add` buttons.
- Split menu buttons open with `press`; read popup items from the resulting diff.
- Toast feedback can arrive after the action settles; use `wait --text "Copied. In CS2, press ~ to open the console, then Ctrl+V and Enter."` instead of assuming the first frame.
- Offscreen items in the aim and nade cards still appear in a full snapshot with an `offscreen` marker and can be pressed by ref; use plain `snapshot` when a compact `snapshot -i` omits them.