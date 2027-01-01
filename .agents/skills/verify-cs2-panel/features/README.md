# CS2 Bot Improver Panel verification map

This directory is the maintained source for verifying the user-facing behavior of CS2 Bot Improver Panel. Read the index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Build the e2e app and matching automation CLI once: `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh build`.
- Start a fresh isolated instance: `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh start proof1 [baseline|components|legacy]`. The default `baseline` profile is described below; recipes that need an installed component or legacy patch say so in their preconditions.
- Run `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh doctor proof1` and require `doctor: OK`.
- Open the driving session once: `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 open`.
- Dismiss the first-run language dialog by pressing the `English` button; the `Start` page then shows the seeded CS2 install.
- Seeds: a fake CS2 install under `home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo` with realistic `gameinfo.gi` (online mode), `pak01_dir.vpk`, three `cfg/my_bot_*_config.cfg` files (seed state: `bot_aim head`, `bot_nades more`, select `weapons` only; rules overtime on, C4 40, molotov 0.5), `overrides/<Low|Medium|High>/botprofile.vpk` plus `overrides/botprofile.vpk` at Medium, and `addons/counterstrikesharp/configs/core.json` with `FollowCS2ServerGuidelines: true`. Baseline has no real CS2, Steam manifest (`appmanifest_730.acf`), `userdata`/`localconfig.vdf`, installed patch, or pre-install backups; the file check reports 557 of 566 catalog files missing and patch status `Not installed`. `components` and `legacy` extend the fixture with CS2 build metadata, Steam login, synthetic probe modules, the CounterStrikeSharp runtime, and an `upstream-patch` manifest plus marker (`components`, with a generated fixture catalog so the patch is Installed/Unverified and the Bot mode switch works) or a legacy marker matched by the fixture verification catalog (`legacy`, Verified); both report `File check 1/1 present`.
- Never drive an instance that was not started by this verification run. Each run id has its own config, cache, runtime lock, and fixture, so separate run ids can run side by side.

## Driving conventions

- Start every recipe from the baseline state unless its preconditions say otherwise.
- Set `V=.agents/skills/verify-cs2-panel/scripts/verify-panel.sh` for the `$V` commands in the feature files. `$V auto <run-id> <args...>` runs automation against that instance.
- For `proof1`, set `CSGO=/tmp/cs2bi-verify/proof1/instance/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo` and `STATE="/tmp/cs2bi-verify/proof1/instance/config/CS2 Bot Improver Panel"` when a recipe reads files. The editable panel state lives under `$STATE`; `instance/config/com.cs2botimprover.panel/` is only the legacy config/backup root.
- Selectors are automation refs (`@eN`) from the latest snapshot or diff. Refs go stale when an element leaves the UI, so take a fresh snapshot when in doubt.
- Prefer `press` and `fill` over coordinates. Read the diff returned by `--settle` after every action.
- For async feedback (toasts), use `wait --text <text>` rather than sleeping.
- Treat every command as literal. Keep quoted labels and flags unchanged.
- Read instance files read-only for side-effect proof. Do not edit them with shell commands except where a recipe explicitly needs external fixture mutation to simulate a state (for example Local skins outdated/broken); limit such mutations to the named file. Paths are under `/tmp/cs2bi-verify/<run-id>/instance/`.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final screen.
- UI proof includes a snapshot (or diff saved from the action) and a screenshot in `/tmp/cs2bi-verify/<run-id>/evidence/<feature>/`.
- Mutation proof includes a read-only view of the stored value in `config.json`, the three `cfg/my_bot_*_config.cfg` files, or `gameinfo.gi`.
- Record the feature ID and entry point used with every artifact.
- Report an unreachable path with the attempted command and the unmet precondition. Do not report a skipped entry point as verified through a different path.
- Native dialogs, external app launches, clipboard contents, tray, and real CS2/Steam actions are not observable in the headless fake desktop. Do not claim them from an e2e run.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior. It then uses exactly four H2 sections in this order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with mygo-automation` starts with `Preconditions:` and uses labeled bullets that pair each user action with an exact command and observable result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

Keep implementation details out of the map. Name only user paths, stable handles, required state, commands, and observable proof.

## Features

- [Knife hotkey](./drop-knives.md) covers enabling the knife hotkey, selecting knives, capturing the trigger key, and persisting to config and cfg files.
- [Bot items](./bot-loadout.md) covers bot item category toggles, server-guidelines gating, and persistence.
- [Rules](./rules.md) covers rule checkboxes, C4 timer and molotov multiplier fields, validation limits, and reset.
- [Console commands](./console-commands.md) covers quick copy commands, parameterized bot commands, roster/team buy controls, and copy feedback.
- [Overview](./overview.md) covers the `Start` page: game mode with readiness/Start CS2 state, Bot-only `Local skin plugin` link row, difficulty, aim and grenade cards, file-check and patch status entries, and their dialogs.
- [Local skins](./local-skins.md) covers the `Steam account` dropdown and manual SteamID64 entry, equipment records, the single `Enable local skins` switch, Online stored state, Bot mode linking, outdated/broken repair, automatic uninstall/unlink reconciliation, record preservation, and CS2 running deferral.
- [Upstream patch](./upstream-patch.md) covers patch status and check details, the upstream row in settings, install/update confirmation, pre-install backups, uninstall, and legacy adoption.
- [Panel settings](./panel-settings.md) covers language, appearance, installation paths, backup locations, update checking, and the About card.
