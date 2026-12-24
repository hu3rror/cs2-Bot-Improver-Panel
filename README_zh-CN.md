<div align="center">
  <img src="resources/icon.png" width="96" alt="CS2 Bot Improver Panel 图标">

  # CS2 Bot Improver Panel

  用于管理并安装 Counter-Strike 2 中 CS2 Bot Improver 配置的原生 Windows 和 Linux 桌面面板。

  [English](README.md) | [简体中文](README_zh-CN.md)
</div>

[![CI](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml/badge.svg)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/hu3rror/cs2-Bot-Improver-Panel)](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest)

## 概述

CS2 Bot Improver Panel 是用 Go 和 [mygo](https://github.com/egoist/mygo) 构建的
桌面应用。它管理与安装 [CS2 Bot Improver](https://github.com/ed0ard/CS2-Bot-Improver)：
这是一个改进 Counter-Strike 2 机器人的 mod。面板会安装和更新已验证的 Upstream patch，
探测已安装的 Upstream patch 版本，并提供模式、预设、Bot loadout 和规则等控制项。

Upstream patch 就是 CS2 Bot Improver mod 本身。Panel software 的版本和 Upstream
patch 的版本分开管理。面板只安装签名验证目录中针对当前 CS2 build 验证过的 Upstream
patch；尚未在游戏内验证的新上游版本不会自动开放安装。

## 功能

- **游戏目录探测**：从 Steam 库查找 CS2 安装目录，支持自定义路径，并检查预期的
  CS2 Bot Improver 文件和放错位置的文件。Linux 上覆盖原生 Steam 目录、Flatpak Steam 和 Steam Deck 库路径。
  CS2 Bot Improver 文件和放错位置的文件。
- **已验证 Upstream patch 安装和更新**：显示已安装的 Upstream patch 版本（或未安装、未知）、
  针对当前 CS2 build 最新验证的目录条目，以及安装或更新按钮。安装前检查 CS2 build、
  元数据、内容探针、压缩包大小和哈希以及安全目标路径；安装时下载、在 CS2 目录外暂存并
  按精确目录清单校验，在写入文件和重新应用设置前复查 CS2 未运行，保留面板管理的设置，
  失败时回滚。已有的 CounterStrikeSharp `core.json` 无法读取时，更新会在写入前停止。
  不在目录清单中的文件（例如 `autoexec.cfg`）不会被改动。
- **兼容性目录**：使用带签名的目录条目，记录每个 build 的元数据、预期探针结果和精确文件
  清单。目录校验会拒绝不安全路径、重复条目、格式错误模式、全通配符的 `expected_original`、
  不完整的补丁数据和哈希不匹配；压缩包检查会拒绝不安全条目、符号链接、重复路径和大小写
  冲突。远程目录下载失败或内容无效时记录日志并继续使用内嵌种子目录。探针提取会排除
  CounterStrikeSharp 共享 gamedata。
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
- **更新**：Windows 以及 AppImage/安装脚本版 Linux 构建会检查并安装带签名的 Panel software 更新；deb、rpm 和 PKGBUILD 包由包管理器更新，面板会说明这一点并禁用自更新。同时显示
  [ed0ard/CS2-Bot-Improver](https://github.com/ed0ard/CS2-Bot-Improver) 的最新
  Upstream patch tag。检测到新的 Upstream patch tag 时显示上游发布页按钮，即使该版本
  尚未在验证目录中验证。
  [ed0ard/CS2-Bot-Improver](https://github.com/ed0ard/CS2-Bot-Improver) 的最新
  Upstream patch tag。检测到新的 Upstream patch tag 时显示上游发布页按钮，即使该版本
  尚未在验证目录中验证。
- **托盘与单实例**：关闭窗口会隐藏到系统托盘；再次启动时会唤起已运行的面板。

## 安装

Windows amd64 和 Linux amd64 版本发布在
[Releases](https://github.com/hu3rror/cs2-Bot-Improver-Panel/releases/latest) 页面。
可以下载 Windows 安装程序（`cs2bi-panel-setup-<version>-amd64.exe`）或 `.tar.gz` 压缩包。Linux 发布包含 deb、rpm、PKGBUILD、AppImage 以及带 `install.sh` 的压缩包。AppImage 和安装脚本通过带签名的 Panel software 更新通道自更新；deb、rpm 和 PKGBUILD 安装由包管理器管理，面板会识别并禁用自更新。

在面板中安装 Upstream patch 前，需要先安装 CS2 并选择其游戏目录（`game/csgo`）。面板根据 CS2 模块布局探测平台：原生 Linux 安装选择 Linux 目录条目，并通过 `steam` 命令启动或回退到 Flatpak Steam；Windows/Proton 布局选择 Windows 条目。如果当前 CS2 build 没有对应平台已验证的目录条目，面板会阻止安装，并保留上游发布页链接供你查看。
CS2 build 没有已验证的目录条目，面板会阻止安装，并保留上游发布页链接供你查看。

## 使用

1. 启动面板并选择界面语言。
2. 确认探测到的 `game/csgo` 目录；如果没有找到或有多个安装，需要手动选择。
3. 在 Settings 中查看已安装的 Upstream patch 状态和当前 CS2 build 的已验证条目。关闭
   CS2 后使用安装或更新按钮并确认目标 tag。
4. 在 Overview 页面切换模式、选择难度、调整瞄准和投掷物预设，并启动 CS2。
5. 使用 Drop Knives、Bot loadout 和 Rules 编辑机器人配置，使用 Console commands 复制控制台命令。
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

构建会把带应用图标的 Windows 可执行文件和 Linux 软件包输出到 `dist/`。Linux 构建会生成 deb、rpm、PKGBUILD、AppImage 以及带 `install.sh` 的压缩包。

运行测试：

```sh
go test ./... -count=1 -v
```

重新生成应用图标和托盘图标：

```sh
go run ./tools/genicon
```

CI 会在 Ubuntu 和 Windows 上运行测试、`go vet ./...` 和 `go build ./...`，并构建 Linux 面板产物。推送 `v*` tag 会通过 Release workflow 构建 Windows 和 Linux 发布产物。
推送 `v*` tag 会通过 Release workflow 构建 Windows 发布产物。

### Upstream patch 目录工作流

面板从 `upstream-catalog` 分支读取 `verified.json` 和 `verified.json.sig`，并通过
`https://raw.githubusercontent.com/hu3rror/cs2-Bot-Improver-Panel/upstream-catalog/verified.json`
下载。面板内嵌目录公钥和初始种子目录。

维护者使用 `Upstream catalog` workflow（`.github/workflows/upstream-catalog.yml`）发布条目：

1. 在记录的 CS2 build 上于游戏内验证 Upstream patch。
2. 在仓库中配置受保护的 `upstream-verified` GitHub Environment，设置必需审核者和仅允许
   默认分支部署，并配置与 `MYGO_UPDATER_PRIVATE_KEY` 分开的
   `UPSTREAM_CATALOG_PRIVATE_KEY` secret。
3. 触发 workflow，填写发布 tag、平台（`windows` 或 `linux`，默认 `windows`）、build ID、可选的 `steam.inf` 字段，并确认已完成游戏内手动验证。默认压缩包名 Windows 为 `CS2BotImprover.zip`，Linux 为 `CS2BotImprover_for_Linux.zip`。
   手动验证。
4. 批准受保护的 `publish` job。它会合并准备好的条目、对目录原始字节签名、用内嵌公钥验证
   签名，并只把 `verified.json` 和 `verified.json.sig` 推送到 `upstream-catalog` 分支。

目录工具与面板复用同一套核心验证逻辑：

```sh
go run ./tools/catalog prepare -archive patch.zip -tag v1.4.10 -platform windows -build-id 27459479 -out entry.json
go run ./tools/catalog merge -base verified.json -update entry.json -out verified.json
go run ./tools/catalog sign -catalog verified.json -out verified.json.sig
go run ./tools/catalog verify -catalog verified.json -signature verified.json.sig
go run ./tools/catalog keygen -private-out private.key -public-out public.key
```

`sign` 读取 `UPSTREAM_CATALOG_PRIVATE_KEY`；`verify` 默认使用内嵌公钥，也可以通过
`-public-key` 指定。

### 目录结构

- `main.go`、`pages.go`、`view.go`、`i18n.go`、`commands.go`：界面与应用流程
- `tray.go`：托盘图标、单实例激活、关闭到托盘
- `updates.go`：Panel software 更新、Upstream patch 目录与安装流程
- `internal/core`：配置、目录、压缩包检查、兼容性探针、安装事务、游戏文件、Steam 探测、启动项、备份与维护
- `data`：内嵌命令列表、语言词典、刀具图片、托盘图标
- `resources/icon.png`：应用图标
- `tools/genicon`：图标生成器
- `tools/catalog`：目录 prepare、merge、sign、verify 和密钥生成命令

项目术语见 [GLOSSARY.md](GLOSSARY.md)，架构决定见
[docs/adr](docs/adr)。
刀具图片来源见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
