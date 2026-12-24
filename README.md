<div align="center">
  <img src="resources/icon.png" width="96" alt="CS2 Bot Improver Panel icon">

  # CS2 Bot Improver Panel

  Native Windows and Linux desktop panel for managing and installing CS2 Bot Improver in your Counter-Strike 2 installation.

  [English](README.md) | [简体中文](README_zh-CN.md)
</div>

[![CI](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml/badge.svg)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/hu3rror/cs2-Bot-Improver-Panel)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest)

## Overview

CS2 Bot Improver Panel is a Go desktop application built with
[mygo](https://github.com/egoist/mygo). It manages
[CS2 Bot Improver](https://github.com/ed0ard/CS2-Bot-Improver), a mod that
improves bots in Counter-Strike 2. The panel installs and updates verified
Upstream patches, detects the installed Upstream patch tag, and provides
controls for its modes, presets, bot items, and rules.

The Upstream patch is the CS2 Bot Improver mod itself. Panel software releases
and Upstream patch releases are tracked separately. The panel only installs
Upstream patches listed in a signed verification catalog for the current CS2
build; it does not promise to install a newly published Upstream release before
maintainers verify it in game.

## Features

- **Game folder detection**: finds CS2 installations from Steam libraries, accepts custom paths, and checks for the expected CS2 Bot Improver files and misplaced files. On Linux it covers native Steam roots, Flatpak Steam, and Steam Deck library locations.
- **Verified Upstream patch install/update**: shows the installed Upstream patch tag (or Not installed / Unknown), the newest catalog entry verified for the current CS2 build, and an Install or Update action. Preflight checks the CS2 build, metadata, content probes, archive size and hash, and safe target paths; installation downloads, stages, and verifies the archive against the exact catalog manifest, rechecks that CS2 is not running before writing and before reapplying settings, preserves panel-managed settings, and rolls back on failure. If an existing CounterStrikeSharp `core.json` cannot be read, the update stops before writing. Files outside the catalog manifest, such as `autoexec.cfg`, remain untouched.
- **Compatibility catalog**: uses signed catalog entries with per-build metadata, expected probe results, and exact file manifests. Catalog validation rejects unsafe paths, duplicate entries, malformed patterns, all-wildcard `expected_original` values, incomplete patch data, and hash mismatches; archive inspection rejects unsafe entries, symlinks, duplicates, and case collisions. Failed or invalid remote catalog downloads keep the embedded seed catalog and are logged. Probe extraction excludes CounterStrikeSharp shared gamedata.
- **Game mode**: switches between Online mode and Bot mode, updates `gameinfo.gi` and the Steam `-insecure` launch option, reapplies launch options if Steam is running, and launches CS2.
- **Bot difficulty**: switches the active bot profile between Low, Medium, and High by copying the matching `botprofile.vpk` override.
- **Presets**: sets bot aim style and grenade throwing behavior across all three bot config files.
- **Drop Knives**: selects Knife subclasses with preview images, captures the Bind key, and writes the drop knife commands and enable flag.
- **Bot loadout**: toggles skins, profiles, agents, music kits, weapons, knives, gloves, stickers, and charms in the bot configs.
- **Rules**: controls overtime, friendly fire, boosting, bunny hopping, C4 timer, and molotov multiplier, with a reset action.
- **Console commands**: browses and copies console commands, parameterized commands, team setup blocks, and coordinated buy commands.
- **Languages**: includes 29 interface languages and a first-run language picker.
- **Updates**: checks for and installs signed Panel software updates on Windows and AppImage/install-script Linux builds; deb, rpm, and PKGBUILD packages are updated by their package manager and the panel explains that instead of self-updating. Shows the latest Upstream patch tag from [ed0ard/CS2-Bot-Improver](https://github.com/ed0ard/CS2-Bot-Improver). The upstream release button appears only when a new Upstream patch tag is detected, including releases not yet verified in the catalog.
- **Tray and single instance**: closing the window hides it to the system tray; launching a second instance focuses the running panel.

## Installation

Windows amd64 and Linux amd64 builds are published on the
[Releases](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest)
page. Download the Windows installer (`cs2bi-panel-setup-<version>-amd64.exe`) or the `.tar.gz` archive. Linux releases include deb, rpm, PKGBUILD, AppImage, and the archive with `install.sh`. AppImage and the install script self-update through the signed Panel software update channel. deb, rpm, and PKGBUILD installations are owned by the package manager: the panel detects that and disables self-update.
`.tar.gz` archive.

Before installing an Upstream patch from the panel, install CS2 and choose its game/csgo folder. The panel detects the CS2 platform from its module layout: a native Linux installation selects Linux catalog entries and launches with the `steam` command or falls back to Flatpak Steam, while a Windows or Proton layout selects Windows entries. If the current CS2 build has no verified catalog entry for its platform, the panel blocks installation and keeps the release link so you can inspect the upstream release.
`game/csgo` folder. If the current CS2 build has no verified catalog entry, the
panel blocks installation and keeps the release link so you can inspect the
upstream release.

## Usage

1. Start the panel and choose an interface language.
2. Confirm the detected `game/csgo` folder, or choose it manually if detection finds no folder or multiple installations.
3. In Settings, check the installed Upstream patch state and the verified entry for the current CS2 build. Close CS2, then use Install or Update and confirm the target tag.
4. Use the Overview page to switch mode, select difficulty, adjust aim and nade presets, and launch CS2.
5. Use Drop Knives, Bot loadout, and Rules to edit the bot configuration, and Console commands to copy commands.
6. Restart CS2 after changes marked as requiring a restart.

> [!NOTE]
> The panel writes directly to files in the selected CS2 folder and updates
> Steam launch options. Upstream patch installation replaces only cataloged
> files and keeps an automatic rollback snapshot during the transaction. The
> panel keeps a one-time `.bak` backup of files it modifies. Review the CS2
> folder and restart CS2 when required.

## Development

Requires Go 1.27.3 or newer.

```sh
go tool mygo build -platform windows/amd64
go tool mygo build -platform linux/amd64
```

Builds the Windows executable and the Linux packages into `dist/` with the application icon. On Linux the build writes deb, rpm, PKGBUILD, AppImage, and the archive with `install.sh`.

Run the test suite:

```sh
go test ./... -count=1 -v
```

Regenerate the application and tray icons:

```sh
go run ./tools/genicon
```

CI runs tests, `go vet ./...`, and `go build ./...` on Ubuntu and Windows, and builds the Linux panel artifact. Pushing a `v*` tag builds the Windows and Linux release artifacts through the Release workflow.
Pushing a `v*` tag builds the Windows release artifacts through the
Release workflow.

### Upstream patch catalog workflow

The panel reads `verified.json` and `verified.json.sig` from the
`upstream-catalog` branch through
`https://raw.githubusercontent.com/hu3rror/cs2-Bot-Improver-Panel/upstream-catalog/verified.json`.
The panel embeds the catalog public key and the initial seed catalog.

Maintainers publish entries with the `Upstream catalog` workflow
(`.github/workflows/upstream-catalog.yml`):

1. Verify the Upstream patch in game on the recorded CS2 build.
2. Configure the repository's protected `upstream-verified` GitHub Environment
   with required reviewers, deployment restricted to the default branch, and
   an `UPSTREAM_CATALOG_PRIVATE_KEY` secret separate from
   `MYGO_UPDATER_PRIVATE_KEY`.
3. Dispatch the workflow with the release tag, platform (windows or linux, default windows), build ID, optional `steam.inf` fields, and the manual in-game verification confirmation. The default archive asset is `CS2BotImprover.zip` for Windows and `CS2BotImprover_for_Linux.zip` for Linux.
   `steam.inf` fields, and the manual in-game verification confirmation.
4. Approve the protected `publish` job. It merges the prepared entry, signs the
   exact catalog bytes, verifies the signature with the embedded public key,
   and pushes only `verified.json` and `verified.json.sig` to the
   `upstream-catalog` branch.

Catalog tooling uses the same core validation as the panel:

```sh
go run ./tools/catalog prepare -archive patch.zip -tag v1.4.10 -platform windows -build-id 27459479 -out entry.json
go run ./tools/catalog merge -base verified.json -update entry.json -out verified.json
go run ./tools/catalog sign -catalog verified.json -out verified.json.sig
go run ./tools/catalog verify -catalog verified.json -signature verified.json.sig
go run ./tools/catalog keygen -private-out private.key -public-out public.key
```

`sign` reads `UPSTREAM_CATALOG_PRIVATE_KEY`; `verify` uses the embedded public
key unless `-public-key` is passed.

### Project layout

- `main.go`, `pages.go`, `view.go`, `i18n.go`, `commands.go`: UI and app flow
- `tray.go`: tray icon, single-instance activation, close-to-tray
- `updates.go`: Panel software updates, Upstream patch catalog, and install flow
- `internal/core`: config, catalog, archive inspection, compatibility probes, installation transaction, game files, Steam discovery, launch options, backups, maintenance
- `data`: embedded command list, locale dictionaries, knife images, tray icon
- `resources/icon.png`: application icon
- `tools/genicon`: icon generator
- `tools/catalog`: catalog prepare, merge, sign, verify, and key generation commands

See [GLOSSARY.md](GLOSSARY.md) for project terminology and
[docs/adr](docs/adr) for architecture decisions.
Knife image sources are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
