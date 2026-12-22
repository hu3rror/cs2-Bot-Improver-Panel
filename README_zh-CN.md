<div align="center">
  <img src="resources/icon.png" width="96" alt="CS2 Bot Improver Panel 图标">

  # CS2 Bot Improver Panel

  用于管理 Counter-Strike 2 安装中 CS2 Bot Improver 配置的原生 Windows 桌面面板。

  [English](README.md) | [简体中文](README_zh-CN.md)
</div>

[![CI](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml/badge.svg)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/hu3rror/cs2-Bot-Improver-Panel)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest)

## 概述

CS2 Bot Improver Panel 是用 Go 和 [mygo](https://github.com/egoist/mygo) 构建的
桌面应用。它管理 [CS2 Bot Improver](https://github.com/ed0ard/CS2-Bot-Improver)：
这是一个改进 Counter-Strike 2 机器人的 mod。面板会探测已安装的 Upstream patch，
提供模式、预设、Bot loadout 和规则等控制项，并把对应的修改写入 CS2 的
`game/csgo` 目录。

Upstream patch 就是 CS2 Bot Improver mod 本身。Panel software 的版本和 Upstream
patch 的版本分开管理。面板本身不安装 CS2 Bot Improver 或游戏文件；全新安装请前往
[ed0ard/CS2-Bot-Improver](https://github.com/ed0ard/CS2-Bot-Improver)。

## 功能

- **游戏目录探测**：从 Steam 库查找 CS2 安装目录，支持自定义路径，并检查预期的
  CS2 Bot Improver 文件和放错位置的文件。
- **游戏模式**：在 Online mode 和 Bot mode 之间切换，更新 `gameinfo.gi` 和 Steam
  的 `-insecure` 启动项；如果 Steam 正在运行，会重新应用启动项；也可以直接启动 CS2。
- **Bot 难度**：通过复制对应的 `botprofile.vpk` 覆盖文件，在 Low、Medium、High
  之间切换当前机器人配置。
- **预设**：设置机器人瞄准风格和投掷物行为，并写入三份机器人配置文件。
- **Drop Knives**：带预览图选择 Knife subclass，捕获 Bind key，并写入掉落刀具命令和
  启用开关。
- **Bot loadout**：在机器人配置中开关皮肤、Profiles、特工、音乐盒、武器、刀具、手套、
  贴纸和挂件。
- **规则**：控制加时、友军伤害、Boosting、连跳、C4 计时器和燃烧瓶伤害倍率，并支持
  一键重置。
- **命令**：浏览并复制控制台命令、带参数命令、队伍配置块和联合购买命令。
- **语言**：内置 29 种界面语言，并在首次运行时可选择语言。
- **更新**：检查并安装带签名的 Panel software 更新，同时显示
  [ed0ard/CS2-Bot-Improver](https://github.com/ed0ard/CS2-Bot-Improver) 的最新
  Upstream patch tag。只有检测到新的 Upstream patch tag 时才显示上游发布页按钮。
- **托盘与单实例**：关闭窗口会隐藏到系统托盘；再次启动时会唤起已运行的面板。

## 安装

Windows amd64 版本发布在
[Releases](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest) 页面。
可以下载安装程序（`cs2bi-panel-setup-<version>-amd64.exe`）或 `.tar.gz` 压缩包。

使用前需要先安装 CS2 和
[CS2 Bot Improver 的 Upstream patch](https://github.com/ed0ard/CS2-Bot-Improver)，
确保 CS2 的 `game/csgo` 目录下存在预期文件。

## 使用

1. 启动面板并选择界面语言。
2. 确认探测到的 `game/csgo` 目录；如果没有找到或有多个安装，需要手动选择。
3. 在 Overview 页面切换模式、选择难度、调整瞄准和投掷物预设，并启动 CS2。
4. 使用 Drop Knives、Bot loadout 和 Rules 编辑机器人配置，使用 Console commands 复制控制台命令。
5. 对提示需要重启的修改，重启 CS2 后生效。

> [!NOTE]
> 面板会直接修改所选 CS2 目录中的文件并更新 Steam 启动项。修改文件前会保留一次
> `.bak` 备份。请检查 CS2 目录，并在需要时重启 CS2。

## 开发

需要 Go 1.27.3 或更高版本。

```sh
go tool mygo build -platform windows/amd64
```

构建会把带应用图标的 Windows 可执行文件输出到 `dist/`。

运行测试：

```sh
go test ./... -count=1 -v
```

重新生成应用图标和托盘图标：

```sh
go run ./tools/genicon
```

CI 会在 Ubuntu、Windows 和 macOS 上运行测试、`go vet ./...` 和 `go build ./...`。
推送 `v*` tag 会通过 Release workflow 构建 Windows 发布产物。

### 目录结构

- `main.go`、`pages.go`、`view.go`、`i18n.go`、`commands.go`：界面与应用流程
- `tray.go`：托盘图标、单实例激活、关闭到托盘
- `updates.go`：Panel software 更新检查和 Upstream patch 提示
- `internal/core`：配置、游戏文件、Steam 探测、启动项、备份与维护
- `data`：内嵌命令列表、语言词典、刀具图片、托盘图标
- `resources/icon.png`：应用图标
- `tools/genicon`：图标生成器

项目术语见 [GLOSSARY.md](GLOSSARY.md)，架构决定见
[docs/adr](docs/adr)。
刀具图片来源见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
