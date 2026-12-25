# CS2 Bot Improver Panel verification map

This directory is the maintained source for verifying the user-facing behavior of CS2 Bot Improver Panel. Read the index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Build the e2e app and matching automation CLI once: `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh build`.
- Start a fresh isolated instance: `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh start proof1`.
- Run `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh doctor proof1` and require `doctor: OK`.
- Open the driving session once: `.agents/skills/verify-cs2-panel/scripts/verify-panel.sh auto proof1 open`.
- Dismiss the first-run language dialog by pressing the `English` button; the Overview page then shows the seeded CS2 install.
- Seeds: a fake CS2 install under `home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo` with realistic `gameinfo.gi` (online mode), three `cfg/my_bot_*_config.cfg` files, `overrides/` bot profiles, and `addons/counterstrikesharp/configs/core.json` with `FollowCS2ServerGuidelines: true`. No real CS2, Steam manifest, or installed patch exists.
- Never drive an instance that was not started by this verification run. Each run id has its own config, cache, runtime lock, and fixture, so separate run ids can run side by side.

## Driving conventions

- Start every recipe from the baseline state unless its preconditions say otherwise.
- Set `V=.agents/skills/verify-cs2-panel/scripts/verify-panel.sh` for the `$V` commands in the feature files. `$V auto <run-id> <args...>` runs automation against that instance.
- Selectors are automation refs (`@eN`) from the latest snapshot or diff. Refs go stale when an element leaves the UI, so take a fresh snapshot when in doubt.
- Prefer `press` and `fill` over coordinates. Read the diff returned by `--settle` after every action.
- For async feedback (toasts), use `wait --text <text>` rather than sleeping.
- Treat every command as literal. Keep quoted labels and flags unchanged.
- Read instance files read-only for side-effect proof; do not edit them with shell commands. Paths are under `/tmp/cs2bi-verify/<run-id>/instance/`.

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

- [Drop Knives](./drop-knives.md) covers enabling knife drops, selecting knives, capturing the bind key, and persisting to config and cfg files.
- [Bot loadout](./bot-loadout.md) covers bot item category toggles, server-guidelines gating, and persistence.
- [Rules](./rules.md) covers rule checkboxes, C4 timer and molotov multiplier fields, validation limits, and reset.
- [Console commands](./console-commands.md) covers quick copy commands, parameterized bot commands, roster/team buy controls, and copy feedback.
- [Panel settings](./panel-settings.md) covers language, appearance, installation paths, backups, and update checking.
