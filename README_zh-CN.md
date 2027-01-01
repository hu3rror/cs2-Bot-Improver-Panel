<div align="center">
  <img src="resources/icon.png" width="96" alt="CS2 Bot Improver Panel 图标">

  # CS2 Bot Improver Panel

  用于管理并安装 Counter-Strike 2 中 CS2 Bot Improver 配置的原生 Windows 桌面面板与 Beta 版 Linux 桌面面板。

  [English](README.md) | [简体中文](README_zh-CN.md)
</div>

[![CI](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml/badge.svg)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/hu3rror/cs2-Bot-Improver-Panel)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest)

<div align="center">
  <img src="resources/demo-overview.png" alt="开始游戏页：游戏模式、电脑玩家难度、瞄准部位与投掷物预设设置，沿对角线一半浅色主题一半深色主题">
</div>

<div align="center">
  <img src="resources/demo-drop-knives.png" alt="「自定义」页「刀具快捷键」标签，带刀具预览、已选刀具与按键绑定，沿对角线一半浅色主题一半深色主题">
</div>

## 概述

CS2 Bot Improver Panel 是用 Go 和 [mygo](https://github.com/egoist/mygo) 构建的
桌面应用。它管理与安装 [CS2 Bot Improver](https://github.com/ed0ard/CS2-Bot-Improver)：
这是一个改进 Counter-Strike 2 机器人的 mod。面板会安装和更新已验证的 Upstream patch，
探测已安装的 Upstream patch 版本，并提供模式、预设，以及「自定义」页中的规则、本地皮肤、刀具快捷键和电脑玩家物品等控制项。

Upstream patch 就是 CS2 Bot Improver mod 本身。Panel software 的版本和 Upstream
patch 的版本分开管理。面板只安装签名验证目录中针对当前 CS2 build 验证过的 Upstream
patch；尚未在游戏内验证的新上游版本不会自动开放安装。Linux 支持目前为 Beta，尚未在真实 Linux 环境验证，可能无法正常使用。

## 功能

- **游戏目录探测**：从 Steam 库查找 CS2 安装目录，支持自定义路径，并检查预期的 CS2 Bot Improver 文件和放错位置的文件。Linux 上覆盖原生 Steam 目录、Flatpak Steam 和 Steam Deck 库路径。
- **已验证 Upstream patch 安装和更新**：显示已安装的 Upstream patch 版本（或未安装、未知）、针对当前 CS2 build 最新验证的目录条目，以及安装或更新按钮。安装会校验 CS2 build 和压缩包，备份被修改的补丁文件，保留面板管理的设置，不改动目录清单外的文件，失败时回滚。
- **Upstream patch 检查详情**：状态栏显示已安装 Upstream patch 的验证状态。检查详情显示 CS2 build 元数据、模块与探测结果、失败的检查以及安装或更新操作。
- **安装前文件备份**：安装或更新 Upstream patch 前，面板会备份本地修改过的补丁文件。Settings 列出最新三份备份，并可打开备份文件夹。
- **兼容性目录**：使用按平台区分的签名目录条目验证 Upstream patch，并检查其是否匹配当前 CS2 build。远程目录下载失败或内容无效时继续使用内嵌种子目录。
- **游戏模式**：在 Online mode 和 Bot mode 之间切换，更新 `gameinfo.gi` 和 Steam
  的 `-insecure` 启动项；如果 Steam 正在运行，会重新应用启动项；也可以直接启动 CS2。
- **Bot 难度**：通过复制对应的 `botprofile.vpk` 覆盖文件，在 Low、Medium、High
  之间切换当前机器人配置。
- **Custom 难度**：使用 Timing、Motion、Precision 滑块在 Low–Medium 或 Medium–High
  之间生成自定义 `botprofile.vpk`。Low–Medium 默认值为 Timing 10、Motion 40、Precision 55。
  需要所选区间两端的基准覆盖文件；应用后重启 CS2 生效。
- **预设**：设置机器人瞄准部位和投掷物预设，并写入三份机器人配置文件。
- **自定义**：同一页面用标签承载规则、本地皮肤、刀具快捷键和电脑玩家物品；侧栏只保留开始游戏、自定义、控制台指令、设置。
- **规则**：控制加时、友军伤害、Boosting、连跳、C4 计时器和燃烧瓶伤害倍率，并支持
  一键重置。
- **本地皮肤**：管理本地皮肤插件、Steam 账号皮肤记录和 VAC 警告；开始游戏页可跳转到该标签。
- **刀具快捷键**：带预览图选择 Knife subclass，捕获 Bind key，并写入掉落刀具命令和
  启用开关。
- **电脑玩家物品**：在电脑玩家配置中开关皮肤、档案、探员、音乐盒、武器、刀具、手套、
  印花和挂件。
- **命令**：浏览并复制控制台命令、带参数命令、队伍配置块和联合购买命令。
- **语言**：内置 29 种界面语言，并在首次运行时可选择语言。
- **外观**：在 System、Light 和 Dark 之间切换界面主题。
- **更新**：Windows 以及 AppImage/安装脚本版 Linux 构建通过带签名的 Panel software 更新自更新。deb、rpm 和 PKGBUILD 包由包管理器更新，面板会说明这一点并禁用自更新。显示 [ed0ard/CS2-Bot-Improver](https://github.com/ed0ard/CS2-Bot-Improver) 的最新 Upstream patch tag；只有检测到新的 Upstream patch tag 时显示上游发布页按钮，包括尚未在验证目录中验证的版本。
- **托盘与单实例**：关闭窗口会隐藏到系统托盘；再次启动时会唤起已运行的面板。

## 安装

Windows amd64 和 Beta Linux amd64 版本发布在
[Releases](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest) 页面。
可以下载 Windows 安装程序（`cs2bi-panel-setup-<version>-amd64.exe`）或 `.tar.gz` 压缩包。Linux 发布包含 deb、rpm、PKGBUILD、AppImage 以及带 `install.sh` 的压缩包。AppImage 和安装脚本通过带签名的 Panel software 更新通道自更新；deb、rpm 和 PKGBUILD 安装由包管理器管理，面板会识别并禁用自更新。

Linux 软件包和原生 Linux 支持目前为 Beta，尚未在真实 Linux 环境验证，可能无法正常使用。

在面板中安装 Upstream patch 前，需要先安装 CS2 并选择其游戏目录（`game/csgo`）。面板根据 CS2 模块布局探测平台：原生 Linux 安装选择 Linux 目录条目，并通过 `steam` 命令启动或回退到 Flatpak Steam；Windows/Proton 布局选择 Windows 条目。如果当前 CS2 build 没有对应平台已验证的目录条目，面板会阻止安装，并保留上游发布页链接供你查看。

## 使用

1. 启动面板并选择界面语言。
2. 确认探测到的 `game/csgo` 目录；如果没有找到或有多个安装，需要手动选择。
3. 在 Settings 中查看已安装的 Upstream patch 状态和当前 CS2 build 的已验证条目。关闭
   CS2 后使用安装或更新按钮并确认目标 tag。
4. 在「开始游戏」页面切换模式、选择 Low、Medium、High 或 Custom 难度、调整瞄准部位和投掷物预设，并启动 CS2。
5. 使用「自定义」编辑规则、本地皮肤、刀具快捷键和电脑玩家物品，使用控制台指令复制控制台命令。
6. 对提示需要重启的修改，重启 CS2 后生效。

> [!NOTE]
> 面板会直接修改所选 CS2 目录中的文件并更新 Steam 启动项。安装 Upstream patch 时只替换
> 目录清单中的文件，并在事务期间保留自动回滚快照。修改文件前会保留一次 `.bak` 备份。
> 请检查 CS2 目录，并在需要时重启 CS2。

## 开发

需要 Go 1.27.3 或更高版本。

```sh
go tool mygo build -platform windows/amd64
go tool mygo build -platform linux/amd64
```

构建会把带应用图标的 Windows 可执行文件和 Linux 软件包输出到 `dist/`。

运行测试：

```sh
go test ./... -count=1 -v
```

重新生成应用图标和托盘图标：

```sh
go run ./tools/genicon
```

CI 会在 Ubuntu 和 Windows 上运行测试、`go vet ./...` 和 `go build ./...`，并构建 Linux 面板产物。推送 `v*` tag 会通过 Release workflow 构建 Windows 和 Linux 发布产物。

### Upstream patch 目录

维护者在游戏内验证后发布按平台区分的条目。面板从 `upstream-catalog` 分支读取 `verified.json` 和 `verified.json.sig`，并内嵌目录公钥和种子目录。

workflow 输入、签名配置和目录工具见 [docs/agents/upstream-catalog.md](docs/agents/upstream-catalog.md)。

### 目录结构

- `main.go`、`pages.go`、`view.go`、`i18n.go`、`commands.go`：界面与应用流程
- `tray.go`：托盘图标、单实例激活、关闭到托盘
- `updates.go`：Panel software 更新、Upstream patch 目录与安装流程
- `internal/core`：游戏文件、目录、安装、兼容性探针、Steam、备份与维护
- `data`：内嵌命令列表、语言词典、刀具图片、托盘图标
- `resources/icon.png`：应用图标
- `tools/genicon`：图标生成器
- `tools/catalog`：目录工具

项目术语见 [GLOSSARY.md](GLOSSARY.md)，架构决定见
[docs/adr](docs/adr)。
刀具图片来源见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
