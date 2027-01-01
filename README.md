<div align="center">
  <img src="resources/icon.png" width="96" alt="CS2 Bot Improver Panel icon">

  # CS2 Bot Improver Panel

  Native Windows desktop panel and Beta Linux desktop panel for managing and installing CS2 Bot Improver in your Counter-Strike 2 installation.

  [English](README.md) | [简体中文](README_zh-CN.md)
</div>

[![CI](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml/badge.svg)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/hu3rror/cs2-Bot-Improver-Panel)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest)

<div align="center">
  <img src="resources/demo-overview.png" alt="Start page with game mode, bot difficulty, aim target and grenade preset settings, split diagonally between the light and dark theme">
</div>

<div align="center">
  <img src="resources/demo-drop-knives.png" alt="Customize page Knife hotkey tab with knife previews, selected knives and a key bind, split diagonally between the light and dark theme">
</div>

## Overview

CS2 Bot Improver Panel is a Go desktop application built with
[mygo](https://github.com/egoist/mygo). It manages
[CS2 Bot Improver](https://github.com/ed0ard/CS2-Bot-Improver), a mod that
improves bots in Counter-Strike 2. The panel installs and updates verified
Upstream patches, detects the installed Upstream patch tag, and provides
controls for its modes, presets, and the Customize page tabs for rules, local skins, knife hotkeys, and bot items.

The Upstream patch is the CS2 Bot Improver mod itself. Panel software releases
and Upstream patch releases are tracked separately. The panel only installs
Upstream patches listed in a signed verification catalog for the current CS2
build; it does not promise to install a newly published Upstream release before
maintainers verify it in game. Linux support is in beta and has not been tested on a real Linux installation; it may not work as expected.

## Features

- **Game folder detection**: finds CS2 installations from Steam libraries, accepts custom paths, and checks for the expected CS2 Bot Improver files and misplaced files. On Linux it covers native Steam roots, Flatpak Steam, and Steam Deck library locations.
- **Verified Upstream patch install/update**: shows the installed Upstream patch tag (or Not installed / Unknown), the newest catalog entry verified for the current CS2 build, and an Install or Update action. Installation verifies the CS2 build and archive, backs up modified patch files, preserves panel-managed settings, leaves files outside the catalog manifest untouched, and rolls back on failure.
- **Patch verification details**: the status bar shows the installed Upstream patch verification state. Check details show CS2 build metadata, module and probe results, failed checks, and the install or update action.
- **Pre-install file backups**: before an Upstream patch install or update, the panel backs up locally modified patch files. Settings lists the three newest backups and opens the backup folder.
- **Compatibility catalog**: uses signed, platform-keyed catalog entries for verified Upstream patches and checks them against the current CS2 build. Failed or invalid remote catalog downloads keep the embedded seed catalog.
- **Game mode**: switches between Online mode and Bot mode, updates `gameinfo.gi` and the Steam `-insecure` launch option, reapplies launch options if Steam is running, and launches CS2.
- **Bot difficulty**: switches the active bot profile between Low, Medium, and High by copying the matching `botprofile.vpk` override.
- **Custom difficulty**: builds a custom `botprofile.vpk` between Low–Medium or Medium–High with Timing, Motion, and Precision sliders. The Low–Medium defaults are Timing 10, Motion 40, and Precision 55. Requires the base overrides for the selected range; applied settings take effect after restarting CS2.
- **Presets**: sets bot aim target and grenade preset behavior across all three bot config files.
- **Customize**: groups Rules, Local skins, Knife hotkey, and Bot items as tabs in one page; the sidebar has Start, Customize, Commands, and Settings.
- **Rules**: controls overtime, friendly fire, boosting, bunny hopping, C4 timer, and molotov multiplier, with a reset action.
- **Local skins**: manages the bundled local skin plugin, Steam account skin records, and the VAC warning; the Start page links to this tab.
- **Knife hotkey**: selects Knife subclasses with preview images, captures the Bind key, and writes the drop knife commands and enable flag.
- **Bot items**: toggles skins, profiles, agents, music kits, weapons, knives, gloves, stickers, and charms in the bot configs.
- **Console commands**: browses and copies console commands, parameterized commands, team setup blocks, and coordinated buy commands.
- **Languages**: includes 29 interface languages and a first-run language picker.
- **Appearance**: switches the interface between System, Light, and Dark.
- **Updates**: Windows and AppImage/install-script Linux builds self-update through signed Panel software updates. deb, rpm, and PKGBUILD packages are updated by the package manager, and the panel explains this instead of self-updating. Shows the latest Upstream patch tag from [ed0ard/CS2-Bot-Improver](https://github.com/ed0ard/CS2-Bot-Improver); the upstream release button appears only for a newly detected Upstream patch tag, including tags not yet verified in the catalog.
- **Tray and single instance**: closing the window hides it to the system tray; launching a second instance focuses the running panel.

## Installation

Windows amd64 and Beta Linux amd64 builds are published on the
[Releases](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest)
page. Download the Windows installer (`cs2bi-panel-setup-<version>-amd64.exe`) or the `.tar.gz` archive. Linux releases include deb, rpm, PKGBUILD, AppImage, and the archive with `install.sh`. AppImage and the install script self-update through the signed Panel software update channel. deb, rpm, and PKGBUILD installations are owned by the package manager: the panel detects that and disables self-update.

Linux packages and native Linux support are in beta. They have not been tested on a real Linux installation and may not work as expected.

Before installing an Upstream patch from the panel, install CS2 and choose its game/csgo folder. The panel detects the CS2 platform from its module layout: a native Linux installation selects Linux catalog entries and launches with the `steam` command or falls back to Flatpak Steam, while a Windows or Proton layout selects Windows entries. If the current CS2 build has no verified catalog entry for its platform, the panel blocks installation and keeps the release link so you can inspect the upstream release.

## Usage

1. Start the panel and choose an interface language.
2. Confirm the detected `game/csgo` folder, or choose it manually if detection finds no folder or multiple installations.
3. In Settings, check the installed Upstream patch state and the verified entry for the current CS2 build. Close CS2, then use Install or Update and confirm the target tag.
4. Use the Start page to switch mode, select Low, Medium, High, or Custom difficulty, adjust aim target and grenade preset, and launch CS2.
5. Use Customize to edit rules, local skins, knife hotkeys, and bot items, and Console commands to copy commands.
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

Builds the Windows executable and Linux packages into `dist/` with the application icon.

Run the test suite:

```sh
go test ./... -count=1 -v
```

Regenerate the application and tray icons:

```sh
go run ./tools/genicon
```

CI runs tests, `go vet ./...`, and `go build ./...` on Ubuntu and Windows, and builds the Linux panel artifact. Pushing a `v*` tag builds the Windows and Linux release artifacts through the Release workflow.

### Upstream patch catalog

Maintainers publish platform-keyed entries after in-game verification. The panel reads `verified.json` and `verified.json.sig` from the `upstream-catalog` branch and embeds the catalog public key and seed catalog.

See [docs/agents/upstream-catalog.md](docs/agents/upstream-catalog.md) for workflow inputs, signing setup, and catalog tooling.

### Component lifecycle API

Production UI code uses `core.ComponentLifecycleService` for Upstream patch and Local skin plugin lifecycle operations. The package-level `core.InstallUpstreamPatch`, `core.InstallPatchArchive`, `core.InstallLocalSkinPlugin`, `core.EnableLocalSkinPlugin`, and `core.UninstallLocalSkinPlugin` functions are compatibility wrappers for package tests and are not production entry points.

### Project layout

- `main.go`, `pages.go`, `view.go`, `i18n.go`, `commands.go`: UI and app flow
- `tray.go`: tray icon, single-instance activation, close-to-tray
- `updates.go`: Panel software updates, Upstream patch catalog, and install flow
- `internal/core`: game files, catalog, installation, compatibility probes, Steam, backups, maintenance
- `data`: embedded command list, locales, knife images, tray icon
- `resources/icon.png`: application icon
- `tools/genicon`: icon generator
- `tools/catalog`: catalog tooling

See [GLOSSARY.md](GLOSSARY.md) for project terminology and
[docs/adr](docs/adr) for architecture decisions.
Knife image sources are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
