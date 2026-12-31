# Panel UI String Inventory

Generated from the Go source, `i18n.go` (`extraEN`), `data/i18n.json`, and `data/extra/*.json`. Regenerate this table after changing UI strings.

## Summary

- Total keys: 575 (113 base keys in `data/i18n.json`, 463 extra keys in `extraEN`; `upstream.installRequiresBots` exists in both stores).
- Keys referenced by Go source: 548 (including dynamic prefixes).
- Keys not referenced by Go source: 27.
- Simplified Chinese: 568 translated, 7 kept as proper nouns, 0 untranslated, 0 missing.
- Traditional Chinese: 568 translated, 7 kept as proper nouns, 0 untranslated, 0 missing.
- Pre-existing coverage note: 26 non-Chinese, non-Japanese locales in `data/i18n.json` contain 51 of the 113 base keys and rely on the runtime English fallback for the remaining 62 base keys. Their `data/extra/*.json` files are complete. This change keeps those files structurally complete and does not add new missing keys.

## Key table

| Key | English source | Occurrence | 简体中文译名 | zh-CN status | zh-TW status |
|---|---|---|---|---|---|
| `aim.body` | Body | pages.go:27 | 身体 | 已翻译 | 已翻译 |
| `aim.head` | Head | pages.go:27 | 头部 | 已翻译 | 已翻译 |
| `aim.mixed` | Mixed | pages.go:27 | 混合 | 已翻译 | 已翻译 |
| `app.closed` | Not running | view.go:223 | 未运行 | 已翻译 | 已翻译 |
| `app.running` | Running | view.go:221 | 运行中 | 已翻译 | 已翻译 |
| `app.update` | Update v{tag} | updates.go:207 | 更新 v{tag} | 已翻译 | 已翻译 |
| `appearance.dark` | Dark | pages_settings.go:26 | 暗色 | 已翻译 | 已翻译 |
| `appearance.light` | Light | pages_settings.go:26 | 浅色 | 已翻译 | 已翻译 |
| `appearance.system` | System | pages_settings.go:26 | 跟随系统 | 已翻译 | 已翻译 |
| `bi.advanced` | Writes one bot_randomizer line per enabled item into all three bot configs. Weapon skins also writes FollowCS2ServerGuidelines = false to core.json. | pages.go:330 | 每个开启项都会向三份电脑玩家配置写入一行 bot_randomizer。开启武器皮肤还会向 core.json 写入 FollowCS2ServerGuidelines = false。 | 已翻译 | 已翻译 |
| `bi.agents` | Agent models | pages.go:333, view.go:335 | 探员模型 | 已翻译 | 已翻译 |
| `bi.agentsDesc` | Randomize which agent models bots use. | pages.go:282（descKey 动态键） | 随机化电脑玩家使用的探员模型。 | 已翻译 | 已翻译 |
| `bi.charms` | Charms | pages.go:339, view.go:347 | 挂件 | 已翻译 | 已翻译 |
| `bi.charmsDesc` | Add random weapon charms. | pages.go:282（descKey 动态键） | 为电脑玩家武器随机添加挂件。 | 已翻译 | 已翻译 |
| `bi.desc` | Each toggle writes a bot_randomizer line into all three bot configs. Profiles uses bh_identity_mode. | pages.go:327（Bot loadout 行动态键） | 每个开关都会向三份电脑玩家配置写入一行 bot_randomizer。档案使用 bh_identity_mode。 | 已翻译 | 已翻译 |
| `bi.gloves` | Gloves | pages.go:337, view.go:343 | 手套 | 已翻译 | 已翻译 |
| `bi.glovesDesc` | Randomize bot gloves. | pages.go:282（descKey 动态键） | 随机化电脑玩家的手套。 | 已翻译 | 已翻译 |
| `bi.guidelinesOff` | Server-guideline check is OFF. Weapon skins are enabled; some servers may flag this configuration. | pages.go:342 | 服务器规范检查已关闭。武器皮肤已开启；部分服务器可能会标记此配置。 | 已翻译 | 已翻译 |
| `bi.knives` | Knives | pages.go:336, view.go:341 | 刀具 | 已翻译 | 已翻译 |
| `bi.knivesDesc` | Randomize the knives bots carry. | pages.go:282（descKey 动态键） | 随机化电脑玩家携带的刀具。 | 已翻译 | 已翻译 |
| `bi.music` | Music packs | pages.go:334, view.go:337 | 音乐盒 | 已翻译 | 已翻译 |
| `bi.musicDesc` | Randomize music kits for bots. | pages.go:282（descKey 动态键） | 随机化电脑玩家的音乐盒。 | 已翻译 | 已翻译 |
| `bi.off` | Off | pages.go:309 | 关闭 | 已翻译 | 已翻译 |
| `bi.on` | On | pages.go:307 | 开启 | 已翻译 | 已翻译 |
| `bi.profiles` | Bot profiles | pages.go:332, view.go:333 | 电脑玩家档案 | 已翻译 | 已翻译 |
| `bi.profilesDesc` | Randomize bot profile names and avatars. | pages.go:282（descKey 动态键） | 随机化电脑玩家档案的名称和头像。 | 已翻译 | 已翻译 |
| `bi.skins` | Weapon skins | pages.go:331 | 武器皮肤 | 已翻译 | 已翻译 |
| `bi.skinsConfirmAction` | Turn off guideline check and enable | pages_play.go:68 | 关闭检查并开启 | 已翻译 | 已翻译 |
| `bi.skinsConfirmBody` | Enabling Weapon skins writes FollowCS2ServerGuidelines = false to core.json. Some community servers and anti-cheat systems may flag this setting. The panel can turn it back off when you disable Weapon skins. | pages_play.go:64 | 开启武器皮肤会向 core.json 写入 FollowCS2ServerGuidelines = false。部分社区服务器和反作弊系统可能会标记此设置。关闭武器皮肤时面板会将其恢复。 | 已翻译 | 已翻译 |
| `bi.skinsConfirmTitle` | Enable random weapon skins? | pages_play.go:63 | 开启随机武器皮肤？ | 已翻译 | 已翻译 |
| `bi.skinsDesc` | Randomize weapon finishes for bots. Requires turning off CS2's server-guideline check. | pages.go:282（descKey 动态键） | 随机化电脑玩家的武器皮肤。需要关闭 CS2 的服务器规范检查。 | 已翻译 | 已翻译 |
| `bi.stickers` | Stickers | pages.go:338, view.go:345 | 印花 | 已翻译 | 已翻译 |
| `bi.stickersDesc` | Apply random stickers to bot weapons. | pages.go:282（descKey 动态键） | 为电脑玩家武器随机应用印花。 | 已翻译 | 已翻译 |
| `bi.title` | Bot items | pages.go:330, view.go:78, view.go:149 | 电脑玩家物品 | 已翻译 | 已翻译 |
| `bi.weapons` | Weapons | pages.go:335, view.go:339 | 武器 | 已翻译 | 已翻译 |
| `bi.weaponsDesc` | Randomize primary and secondary weapons. | pages.go:282（descKey 动态键） | 随机化主武器和副武器。 | 已翻译 | 已翻译 |
| `cmd.aimHint` | Preset shortcuts. Change the saved aim target on Start. | pages.go:422 | 预设快捷指令。瞄准部位请在「开始游戏」页面修改。 | 已翻译 | 已翻译 |
| `cmd.copied` | Copied. In CS2, press ~ to open the console, then Ctrl+V and Enter. | pages_play.go:86 | 已复制。进入 CS2 后按 ~ 打开控制台，再按 Ctrl+V 粘贴并按 Enter。 | 已翻译 | 已翻译 |
| `cmd.copyButton` | Copy {cmd} | pages.go:459, pages.go:487, pages.go:500, pages.go:560 | 复制 {cmd} | 已翻译 | 已翻译 |
| `cmd.currentNote` | These buttons only copy commands to the clipboard; they do not run them or change saved presets. Saved aim target, grenade preset, difficulty, and bot items are on Start and Bot items. | view.go:380 | 这些按钮只会把指令复制到剪贴板，不会执行指令或更改已保存预设。瞄准部位、投掷物预设、难度和电脑玩家物品在「开始游戏」与「电脑玩家物品」页面。 | 已翻译 | 已翻译 |
| `cmd.h.addTeams` | ADD ROSTERS | pages.go:57 | 添加队伍阵容 | 已翻译 | 已翻译 |
| `cmd.h.aimStyle` | BOT AIM TARGET | pages.go:422 | 瞄准部位 | 已翻译 | 已翻译 |
| `cmd.h.botManagement` | BOT CONTROL | pages.go:529 | 电脑玩家管理 | 已翻译 | 已翻译 |
| `cmd.h.connection` | SERVER LINK | pages.go:430 | 连接状态 | 已翻译 | 已翻译 |
| `cmd.h.coordinatedBuy` | TEAM BUY | pages.go:555, pages.go:558 | 团队购买 | 已翻译 | 已翻译 |
| `cmd.h.gameMode` | MATCH MODE | pages.go:429 | 比赛模式 | 已翻译 | 已翻译 |
| `cmd.h.nadeThrowing` | GRENADE PRESET | pages.go:423 | 投掷物预设 | 已翻译 | 已翻译 |
| `cmd.h.restart` | RESTART MATCH | pages.go:431 | 重新开始比赛 | 已翻译 | 已翻译 |
| `cmd.hint.botName` | Bot name | pages.go:532, pages.go:533 | 电脑玩家名称 | 已翻译 | 已翻译 |
| `cmd.hint.number` | Amount | pages.go:534 | 数量 | 已翻译 | 已翻译 |
| `cmd.nadeHint` | Preset shortcuts. Change the saved grenade preset on Start. | pages.go:423 | 预设快捷指令。投掷物预设请在「开始游戏」页面修改。 | 已翻译 | 已翻译 |
| `cmd.title` | Console commands | view.go:80 | 控制台指令 | 已翻译 | 已翻译 |
| `common.cancel` | Cancel | data/i18n.json（基础词典） | 取消 | 已翻译 | 已翻译 |
| `common.copied` | Copied to clipboard | pages.go:578 | 已复制到剪贴板 | 已翻译 | 已翻译 |
| `common.copyFailed` | Could not copy | pages.go:575, pages_play.go:83 | 复制到剪贴板失败 | 已翻译 | 已翻译 |
| `common.dismiss` | Dismiss | updates.go:694, updates.go:942, view.go:387 | 关闭 | 已翻译 | 已翻译 |
| `common.ok` | Got it | local_skins_migration_ui.go:125, pages_local_skins.go:402, updates.go:709, updates.go:960, updates.go:1075, view.go:189 等 | 知道了 | 已翻译 | 已翻译 |
| `common.restart` | Saved — restart CS2 | pages.go:133, view.go:540 | 已保存 — 请重启 CS2 | 已翻译 | 已翻译 |
| `custom.applied` | Applied Custom settings: {range} | custom_ui.go:174 | 已应用自定义设置：{range} | 已翻译 | 已翻译 |
| `custom.appliedToast` | Custom profile applied for {range}. | custom_ui.go:267 | 已应用 {range} 的自定义配置。 | 已翻译 | 已翻译 |
| `custom.apply` | Apply | custom_ui.go:362 | 应用 | 已翻译 | 已翻译 |
| `custom.context.update` | The update kept or restored a usable difficulty. | main.go:725 | 更新保留了可用的难度配置。 | 已翻译 | 已翻译 |
| `custom.currentActive` | Currently active: {level} | custom_ui.go:177 | 当前生效：{level} | 已翻译 | 已翻译 |
| `custom.discard` | Discard changes | custom_ui.go:317 | 丢弃更改 | 已翻译 | 已翻译 |
| `custom.guardBody` | Your Custom settings have unsaved changes. Keep editing or discard them before switching. | custom_ui.go:313 | 自定义设置中有未保存的更改。请选择继续编辑，或丢弃更改后再切换。 | 已翻译 | 已翻译 |
| `custom.guardTitle` | Unsaved Custom changes | custom_ui.go:312 | 未保存的自定义更改 | 已翻译 | 已翻译 |
| `custom.keepEditing` | Keep editing | custom_ui.go:316 | 继续编辑 | 已翻译 | 已翻译 |
| `custom.motion` | Movement tracking | custom_ui.go:353 | 移动追踪 | 已翻译 | 已翻译 |
| `custom.motionInfo` | Controls turn acceleration, tracking speed, look-around range, and dodge movement. Lower values move and track more slowly; higher values turn and track faster. Lower it if bots feel too agile, or raise it if tracking feels slow. | custom_ui.go:353 | 控制转向加速、追踪速度、观察范围和闪避动作。数值越低，移动和追踪越慢；数值越高，转向和追踪越快。电脑玩家过于灵活时调低；追踪跟不上目标时调高。 | 已翻译 | 已翻译 |
| `custom.outcome.last_good` | The previous working Custom profile was restored. | main.go:723（动态键） | 已恢复上一次可用的自定义配置。 | 已翻译 | 已翻译 |
| `custom.outcome.medium` | The Medium profile was restored. | main.go:723（动态键） | 已恢复中等配置。 | 已翻译 | 已翻译 |
| `custom.outcome.unchanged` | The active difficulty was left unchanged. | main.go:723（动态键） | 当前难度保持不变。 | 已翻译 | 已翻译 |
| `custom.pending` | Custom profile applied. Restart CS2 to activate it. | custom_ui.go:265 | 自定义配置已应用。重启 CS2 后生效。 | 已翻译 | 已翻译 |
| `custom.precision` | Aim precision | custom_ui.go:354 | 瞄准精度 | 已翻译 | 已翻译 |
| `custom.precisionInfo` | Controls aim acquisition and ready-angle tolerances. Lower values allow wider aim error; higher values tighten tolerances and aim more precisely. Lower it if bots aim too accurately, or raise it if they miss too often. | custom_ui.go:354 | 控制瞄准捕捉和待机角度容差。数值越低，允许的瞄准误差越大；数值越高，容差越小、瞄准越精准。电脑玩家瞄准过于精准时调低；电脑玩家经常瞄偏时调高。 | 已翻译 | 已翻译 |
| `custom.rangeLabel` | Baseline range | custom_ui.go:339, custom_ui.go:341 | 基准区间 | 已翻译 | 已翻译 |
| `custom.rangeLowMedium` | Low–Medium | custom_ui.go:148, custom_ui.go:340 | 低–中 | 已翻译 | 已翻译 |
| `custom.rangeMediumHigh` | Medium–High | custom_ui.go:150, custom_ui.go:340 | 中–高 | 已翻译 | 已翻译 |
| `custom.rangeUnavailable` | This baseline range is unavailable. Install the required built-in profiles first. | custom_ui.go:350 | 此基准区间不可用。请先安装所需的内置配置。 | 已翻译 | 已翻译 |
| `custom.reset` | Reset | custom_ui.go:361 | 重置 | 已翻译 | 已翻译 |
| `custom.scale` | Slider 0 = {lower} difficulty, 100 = {upper} difficulty; further right is closer to {upper}. | custom_ui.go:188 | 滑块 0 = {lower}难度，100 = {upper}难度；越靠右越接近 {upper} 难度。 | 已翻译 | 已翻译 |
| `custom.timing` | Reaction timing | custom_ui.go:352 | 反应时机 | 已翻译 | 已翻译 |
| `custom.timingInfo` | Controls reaction time, attack delay, and target acquisition speed. Lower values react and acquire more slowly; higher values react and acquire faster. Lower it if bots react too quickly, or raise it if they feel sluggish. | custom_ui.go:352 | 控制反应时间、开火延迟和目标捕捉速度。数值越低，反应和捕捉越慢；数值越高，反应和捕捉越快。电脑玩家反应太快时调低；电脑玩家显得迟钝时调高。 | 已翻译 | 已翻译 |
| `custom.unavailable` | Custom difficulty requires installed Low/Medium or Medium/High profiles. | custom_ui.go:371 | 自定义难度需要先安装低/中或中/高配置。 | 已翻译 | 已翻译 |
| `custom.unsaved` | Unsaved changes | custom_ui.go:358 | 未保存的更改 | 已翻译 | 已翻译 |
| `diff.active` | Active: {level} | view.go:209（动态键） | 当前：{level} | 已翻译 | 已翻译 |
| `diff.custom` | Custom | custom_ui.go:165, view.go:606 | 自定义 | 已翻译 | 已翻译 |
| `diff.desc` | Switches the bot profile packed into overrides/botprofile.vpk. | view.go:565, view.go:567 | 切换打包在 overrides/botprofile.vpk 中的电脑玩家配置。 | 已翻译 | 已翻译 |
| `diff.high` | High | custom_ui.go:163, view.go:606 | 高 | 已翻译 | 已翻译 |
| `diff.low` | Low | custom_ui.go:159, view.go:606 | 低 | 已翻译 | 已翻译 |
| `diff.medium` | Medium | custom_ui.go:161, view.go:606 | 中 | 已翻译 | 已翻译 |
| `diff.none` | No active bot profile. | view.go:565 | 没有活动中的电脑玩家配置。 | 已翻译 | 已翻译 |
| `diff.title` | Bot difficulty | view.go:605, view.go:607 | 电脑玩家难度 | 已翻译 | 已翻译 |
| `dir.candidates` | Found more than one installation. Pick one: | pages_settings.go:62 | 找到多个安装，请选择一个： | 已翻译 | 已翻译 |
| `dir.chooseTitle` | Choose Counter-Strike 2 game/csgo folder | main.go:1279 | 选择 Counter-Strike 2 的 game/csgo 文件夹 | 已翻译 | 已翻译 |
| `err.botsNoPaths` | backup/WithBots/gameinfo.gi has no bot search paths. | main.go:764 | backup/WithBots/gameinfo.gi 缺少电脑玩家搜索路径。 | 已翻译 | 已翻译 |
| `err.c4Range` | C4 timer must be between 10 and 999. | main.go:770 | C4 倒计时必须在 10 到 999 之间。 | 已翻译 | 已翻译 |
| `err.cfgMissing` | Bot config files were not found. | main.go:752 | 未找到电脑玩家配置文件。 | 已翻译 | 已翻译 |
| `err.copyCode` | Copy diagnostics code | view.go:183, view.go:184 | 复制诊断码 | 已翻译 | 已翻译 |
| `err.diffVerify` | Difficulty copy verification failed. | main.go:756 | 难度文件复制校验失败。 | 已翻译 | 已翻译 |
| `err.difficultyMissing` | Difficulty source is missing: {err} | main.go:832 | 难度源文件缺失：{err} | 已翻译 | 已翻译 |
| `err.dirNotSet` | CS2 directory is not set. | main.go:750 | 未设置 CS2 目录。 | 已翻译 | 已翻译 |
| `err.invalidBind` | Invalid bind key: {value} | main.go:826 | 无效的绑定按键：{value} | 已翻译 | 已翻译 |
| `err.launchSteam` | Could not launch Steam: {err} | main.go:835 | 启动 Steam 失败：{err} | 已翻译 | 已翻译 |
| `err.missingFiles` | Files not found | view.go:302 | 缺失的文件 | 已翻译 | 已翻译 |
| `err.modeSourceMissing` | Mode source is missing: {err} | main.go:829 | 模式源文件缺失：{err} | 已翻译 | 已翻译 |
| `err.modeSwitchBots` | gameinfo.gi did not switch to bots. | main.go:766 | gameinfo.gi 未切换到电脑玩家模式。 | 已翻译 | 已翻译 |
| `err.modeSwitchOnline` | gameinfo.gi did not switch to online. | main.go:768 | gameinfo.gi 未切换到在线模式。 | 已翻译 | 已翻译 |
| `err.modeUnknown` | The current game mode is unknown. | main.go:754 | 未确认当前游戏模式。 | 已翻译 | 已翻译 |
| `err.molotovRange` | Molotov multiplier must be 0 or more. | main.go:772 | 燃烧瓶伤害倍率必须大于或等于 0。 | 已翻译 | 已翻译 |
| `err.onlineHasBots` | backup/Online/gameinfo.gi still has bot search paths. | main.go:762 | backup/Online/gameinfo.gi 仍包含电脑玩家搜索路径。 | 已翻译 | 已翻译 |
| `err.steamNotFound` | Steam executable was not found. | main.go:758 | 未找到 Steam 程序。 | 已翻译 | 已翻译 |
| `err.steamRootNotFound` | Steam root was not found. | main.go:760 | 未找到 Steam 根目录。 | 已翻译 | 已翻译 |
| `err.title` | Panel error | view.go:180 | 面板错误 | 已翻译 | 已翻译 |
| `err.unknownAim` | Unknown aim preset: {value} | main.go:811 | 未知瞄准部位：{value} | 已翻译 | 已翻译 |
| `err.unknownBotItem` | Unknown bot item: {value} | main.go:817 | 未知电脑玩家物品：{value} | 已翻译 | 已翻译 |
| `err.unknownDifficulty` | Unknown difficulty: {value} | main.go:808 | 未知难度：{value} | 已翻译 | 已翻译 |
| `err.unknownKnife` | Unknown knife: {value} | main.go:823 | 未知刀具：{value} | 已翻译 | 已翻译 |
| `err.unknownMode` | Unknown mode: {value} | main.go:805 | 未知模式：{value} | 已翻译 | 已翻译 |
| `err.unknownNades` | Unknown Grenade preset: {value} | main.go:814 | 未知投掷物预设：{value} | 已翻译 | 已翻译 |
| `err.unknownRule` | Unknown rule: {value} | main.go:820 | 未知规则：{value} | 已翻译 | 已翻译 |
| `err.updateLaunchOptions` | Could not update Steam launch options: {err} | main.go:838 | 更新 Steam 启动选项失败：{err} | 已翻译 | 已翻译 |
| `errcat.config` | Could not save settings. | main.go:723, main.go:730（动态键） | 无法保存设置。 | 已翻译 | 已翻译 |
| `errcat.custom_baseline` | Custom difficulty baseline is unavailable. | main.go:723, main.go:730（动态键） | 自定义难度基准不可用。 | 已翻译 | 已翻译 |
| `errcat.custom_generation` | Could not generate the Custom profile. | main.go:723, main.go:730（动态键） | 无法生成自定义配置。 | 已翻译 | 已翻译 |
| `errcat.custom_recipe` | Custom settings are invalid. | main.go:723, main.go:730（动态键） | 自定义设置无效。 | 已翻译 | 已翻译 |
| `errcat.custom_validation` | Generated Custom profile failed validation. | main.go:723, main.go:730（动态键） | 生成的自定义配置未通过验证。 | 已翻译 | 已翻译 |
| `errcat.custom_verification` | Custom profile verification failed. | main.go:723, main.go:730（动态键） | 自定义配置验证失败。 | 已翻译 | 已翻译 |
| `errcat.internal` | The panel hit an unknown error. | main.go:723, main.go:730（动态键） | 面板遇到未知错误。 | 已翻译 | 已翻译 |
| `errcat.io` | File write failed. Close CS2 and try again. | main.go:723, main.go:730（动态键） | 写入文件失败。请关闭 CS2 后重试。 | 已翻译 | 已翻译 |
| `errcat.parse` | Failed to read a configuration file. | main.go:723, main.go:730（动态键） | 无法读取配置文件。 | 已翻译 | 已翻译 |
| `errcat.path` | A needed file or folder does not exist. | main.go:723, main.go:730（动态键） | 缺少必需的文件或文件夹。 | 已翻译 | 已翻译 |
| `errcat.permission` | Access is denied. Run the panel as administrator. | main.go:723, main.go:730（动态键） | 访问被拒绝。请以管理员身份运行面板。 | 已翻译 | 已翻译 |
| `errcat.steam` | Steam installation was not found. | main.go:723, main.go:730（动态键） | 未找到 Steam 安装。 | 已翻译 | 已翻译 |
| `first.title` | Choose your language | view.go:161 | 选择语言 | 已翻译 | 已翻译 |
| `gameplay.knives` | Drop Knives | pages_play.go:31 | 丢弃刀具 | 已翻译 | 已翻译 |
| `gameplay.rules` | Rules | pages_play.go:31 | 游戏规则 | 已翻译 | 已翻译 |
| `knife.500` | Bayonet | pages.go:94（动态键） | 刺刀 | 已翻译 | 已翻译 |
| `knife.503` | Classic Knife | pages.go:94（动态键） | 海豹短刀 | 已翻译 | 已翻译 |
| `knife.505` | Flip Knife | pages.go:94（动态键） | 折叠刀 | 已翻译 | 已翻译 |
| `knife.506` | Gut Knife | pages.go:94（动态键） | 穿肠刀 | 已翻译 | 已翻译 |
| `knife.507` | Karambit | pages.go:94（动态键） | 爪子刀 | 已翻译 | 已翻译 |
| `knife.508` | M9 Bayonet | pages.go:94（动态键） | M9 刺刀 | 已翻译 | 已翻译 |
| `knife.509` | Huntsman Knife | pages.go:94（动态键） | 猎杀者匕首 | 已翻译 | 已翻译 |
| `knife.512` | Falchion Knife | pages.go:94（动态键） | 弯刀 | 已翻译 | 已翻译 |
| `knife.514` | Bowie Knife | pages.go:94（动态键） | 鲍伊猎刀 | 已翻译 | 已翻译 |
| `knife.515` | Butterfly Knife | pages.go:94（动态键） | 蝴蝶刀 | 已翻译 | 已翻译 |
| `knife.516` | Shadow Daggers | pages.go:94（动态键） | 暗影双匕 | 已翻译 | 已翻译 |
| `knife.517` | Paracord Knife | pages.go:94（动态键） | 系绳匕首 | 已翻译 | 已翻译 |
| `knife.518` | Survival Knife | pages.go:94（动态键） | 求生匕首 | 已翻译 | 已翻译 |
| `knife.519` | Ursus Knife | pages.go:94（动态键） | 熊刀 | 已翻译 | 已翻译 |
| `knife.520` | Navaja Knife | pages.go:94（动态键） | 折刀 | 已翻译 | 已翻译 |
| `knife.521` | Nomad Knife | pages.go:94（动态键） | 流浪者匕首 | 已翻译 | 已翻译 |
| `knife.522` | Stiletto Knife | pages.go:94（动态键） | 短剑 | 已翻译 | 已翻译 |
| `knife.523` | Talon Knife | pages.go:94（动态键） | 锯齿爪刀 | 已翻译 | 已翻译 |
| `knife.525` | Skeleton Knife | pages.go:94（动态键） | 骷髅匕首 | 已翻译 | 已翻译 |
| `knife.526` | Kukri Knife | pages.go:94（动态键） | 廓尔喀刀 | 已翻译 | 已翻译 |
| `knives.clear` | Clear | pages.go:193 | 清空 | 已翻译 | 已翻译 |
| `knives.info` | Choose knives and a trigger key. Press it in game to drop them. Changes save immediately to the panel and all three bot configs. Binds use subclass_create and write mp_drop_knife_enable. | pages.go:126 | 选择刀具和触发键。进入游戏后按该键即可丢弃所选刀具。更改会立即保存到面板和三份电脑玩家配置。绑定使用 subclass_create，并写入 mp_drop_knife_enable。 | 已翻译 | 已翻译 |
| `knives.noMatches` | No knives match your search. | pages.go:218 | 没有匹配的刀具。 | 已翻译 | 已翻译 |
| `knives.searchPlaceholder` | Search knives | pages.go:192 | 搜索刀具 | 已翻译 | 已翻译 |
| `knives.selectAll` | Select all shown | pages.go:196 | 全选当前列表 | 已翻译 | 已翻译 |
| `knives.triggerKey` | Trigger key | pages.go:141, pages.go:151 | 触发键 | 已翻译 | 已翻译 |
| `mode.bot` | Play against bots | view.go:574 | 电脑玩家对战 | 已翻译 | 已翻译 |
| `mode.botsReady` | bot file ready | view.go:552 | 电脑玩家文件就绪 | 已翻译 | 已翻译 |
| `mode.desc` | Online mode keeps the normal game mode. Bot mode loads the bot addons and uses -insecure. | view.go:558, view.go:560 | 在线模式保留正常游戏设置。电脑玩家模式会加载电脑玩家插件并使用 -insecure。 | 已翻译 | 已翻译 |
| `mode.info` | Game info: {text} | view.go:560 | 游戏信息：{text} | 已翻译 | 已翻译 |
| `mode.launch` | Start CS2 | view.go:576 | 启动 CS2 | 已翻译 | 已翻译 |
| `mode.noFiles` | No Online mode or Bot mode gameinfo backup was found. | view.go:558 | 未找到在线模式或电脑玩家模式的 gameinfo 备份。 | 已翻译 | 已翻译 |
| `mode.online` | Online mode | view.go:574 | 在线模式 | 已翻译 | 已翻译 |
| `mode.onlineReady` | Online file ready | view.go:549 | 在线模式文件就绪 | 已翻译 | 已翻译 |
| `mode.requiresUpstreamPatch` | Install the Upstream patch before switching to Bot mode. | main.go:794 | 切换到电脑玩家模式前，请先安装上游补丁。 | 已翻译 | 已翻译 |
| `mode.separator` | ,  | view.go:560 | ， | 已翻译 | 已翻译 |
| `mode.shortBots` | Bot mode | pages_local_skins.go:99 | 电脑玩家模式 | 已翻译 | 已翻译 |
| `mode.shortOnline` | Online mode | pages_local_skins.go:97 | 在线模式 | 已翻译 | 已翻译 |
| `mode.steamUsers` | {n} Steam users | view.go:555 | {n} 个 Steam 账号 | 已翻译 | 已翻译 |
| `mode.title` | Game mode | view.go:572, view.go:574 | 游戏模式 | 已翻译 | 已翻译 |
| `nades.less` | Less | pages.go:35 | 较少 | 已翻译 | 已翻译 |
| `nades.max` | Max | pages.go:35 | 最大 | 已翻译 | 已翻译 |
| `nades.more` | More | pages.go:35 | 较多 | 已翻译 | 已翻译 |
| `nades.normal` | Normal | pages.go:35 | 正常 | 已翻译 | 已翻译 |
| `nades.off` | Off | pages.go:35 | 关闭 | 已翻译 | 已翻译 |
| `nav.commands` | Commands | view.go:151 | 控制台指令 | 已翻译 | 已翻译 |
| `nav.gameplay` | Rules & knives | pages_play.go:32, view.go:77, view.go:148 | 规则与刀具 | 已翻译 | 已翻译 |
| `nav.overview` | Overview | i18n.go:55（extraEN 定义，源码未直接引用） | 概览 | 已翻译 | 已翻译 |
| `nav.play` | Start | view.go:76, view.go:147 | 开始游戏 | 已翻译 | 已翻译 |
| `nav.settings` | Settings | view.go:81, view.go:152 | 设置 | 已翻译 | 已翻译 |
| `notice.c4Invalid` | C4 timer must be a whole number from 10 to 999. | main.go:1146, main.go:1155, main.go:1162, main.go:1201 | C4 倒计时必须是 10 到 999 的整数。 | 已翻译 | 已翻译 |
| `notice.cfgInconsistent` | Bot config files are inconsistent: {fields} | view.go:393 | 电脑玩家配置文件不一致：{fields} | 已翻译 | 已翻译 |
| `notice.chooseDirFirst` | Choose the CS2 directory first. | main.go:1255, view.go:626 | 请先选择 CS2 目录。 | 已翻译 | 已翻译 |
| `notice.invalidDir` | The configured CS2 directory is not valid. | main.go:683, main.go:690 | 配置的 CS2 目录无效。 | 已翻译 | 已翻译 |
| `notice.invalidFolder` | That is not a valid CS2 game/csgo folder. | main.go:1300 | 这不是有效的 CS2 game/csgo 文件夹。 | 已翻译 | 已翻译 |
| `notice.launchOptionsFailed` | Mode changed, but Steam launch options were not updated: {err} | main.go:878, mode_scoped_install.go:164 | 模式已切换，但 Steam 启动选项未更新：{err} | 已翻译 | 已翻译 |
| `notice.molotovInvalid` | Molotov damage must be a number of 0 or more. | main.go:1162, main.go:1185, main.go:1194, main.go:1201 | 燃烧瓶伤害倍率必须是大于或等于 0 的数字。 | 已翻译 | 已翻译 |
| `notice.steamRunningLaunchOptions` | Steam is running. Launch options were updated, but Steam may overwrite them when it exits. The panel will apply them again. | main.go:871, main.go:891, main.go:1024, main.go:1266 | Steam 正在运行。启动选项已更新，但 Steam 退出时可能覆盖这些更改。面板会在 Steam 退出后重新应用。 | 已翻译 | 已翻译 |
| `patch.buildID` | CS2 build ID: {buildID} | updates.go:1016 | CS2 构建 ID：{buildID} | 已翻译 | 已翻译 |
| `patch.failed` | Failed checks | updates.go:1047 | 未通过的检查 | 已翻译 | 已翻译 |
| `patch.matched` | Matched | updates.go:1024 | 匹配 | 已翻译 | 已翻译 |
| `patch.metadata` | Build metadata match: {result} | updates.go:1022 | 构建元数据匹配：{result} | 已翻译 | 已翻译 |
| `patch.noFailed` | No failed checks. | updates.go:1071 | 没有未通过的检查。 | 已翻译 | 已翻译 |
| `patch.notMatched` | Not matched | updates.go:1026 | 不匹配 | 已翻译 | 已翻译 |
| `patch.probes` | Probes: {passed}/{total} passed | updates.go:1042 | 检查项：{passed}/{total} 通过 | 已翻译 | 已翻译 |
| `patch.title` | Upstream patch check | pages_settings.go:80, updates.go:1014 | 上游补丁检查 | 已翻译 | 已翻译 |
| `patch.unknown` | Unknown | updates.go:1018 | 未知 | 已翻译 | 已翻译 |
| `platform.linux` | Linux | updates.go:384（动态键） | Linux | 保留原文 | 保留原文 |
| `platform.windows` | Windows | updates.go:384（动态键） | Windows | 保留原文 | 保留原文 |
| `play.checkTitle` | Before you start | pages_play.go:10 | 开始前检查 | 已翻译 | 已翻译 |
| `play.notReady` | Setup needs attention | pages_play.go:13 | 需要处理的设置 | 已翻译 | 已翻译 |
| `play.openSettings` | Open Settings | pages_play.go:23 | 打开设置 | 已翻译 | 已翻译 |
| `play.ready` | Everything needed for bot mode is ready | pages_play.go:16 | 电脑玩家模式所需内容已就绪 | 已翻译 | 已翻译 |
| `pre.aim` | Aim target | pages.go:26, pages.go:27, view.go:329 | 瞄准部位 | 已翻译 | 已翻译 |
| `pre.aimDesc` | Written as bot_aim in all three bot configs. | pages.go:26 | 在三个电脑玩家配置中写入 bot_aim。 | 已翻译 | 已翻译 |
| `pre.bindKey` | Bind key | i18n.go:165（extraEN 定义，源码未直接引用） | 绑定按键 | 已翻译 | 已翻译 |
| `pre.cancel` | Cancel | pages.go:188 | 取消 | 已翻译 | 已翻译 |
| `pre.copyBlock` | Copy block | pages.go:63 | 复制命令块 | 已翻译 | 已翻译 |
| `pre.dropKnives` | Drop Knives | pages.go:125, view.go:361 | 丢弃刀具 | 已翻译 | 已翻译 |
| `pre.enabled` | Drop Knives enabled | pages.go:136 | 启用丢弃刀具 | 已翻译 | 已翻译 |
| `pre.nades` | Grenade preset | pages.go:34, pages.go:35, view.go:331 | 投掷物预设 | 已翻译 | 已翻译 |
| `pre.nadesDesc` | Written as bot_nades in all three bot configs. | pages.go:34 | 在三个电脑玩家配置中写入 bot_nades。 | 已翻译 | 已翻译 |
| `pre.noKnives` | No knives selected | pages.go:213 | 未选择刀具 | 已翻译 | 已翻译 |
| `pre.pressKey` | Press any key… | pages.go:182 | 按任意键… | 已翻译 | 已翻译 |
| `pre.selectedCount` | {n} selected | pages.go:129 | 已选 {n} | 已翻译 | 已翻译 |
| `pre.team` | Roster | pages.go:61 | 选择队伍 | 已翻译 | 已翻译 |
| `pre.teams` | Team rosters | data/i18n.json（基础词典） | 队伍阵容 | 已翻译 | 已翻译 |
| `pre.teamsDesc` | Copy a ready-made bot_add block into the CS2 console. | pages.go:58 | 复制现成的 bot_add 命令块到 CS2 控制台。 | 已翻译 | 已翻译 |
| `pre.title` | Saved presets | data/i18n.json（基础词典） | 已保存预设 | 已翻译 | 已翻译 |
| `rules.bhop` | Bunny hopping | pages.go:365, view.go:355 | 连跳 | 已翻译 | 已翻译 |
| `rules.bhopDesc` | Players and bots keep momentum when jumping repeatedly. | pages.go:365 | 玩家和电脑玩家连续跳跃时可保持移动速度。 | 已翻译 | 已翻译 |
| `rules.boosting` | Boosting / solid teammates | pages.go:364, view.go:353 | 踩人 / 实体队友 | 已翻译 | 已翻译 |
| `rules.boostingDesc` | Bots can stand or walk on teammates to reach higher spots. | pages.go:364 | 电脑玩家可以站在或走在队友身上，以到达更高的位置。 | 已翻译 | 已翻译 |
| `rules.c4` | C4 timer | pages.go:375, view.go:357 | C4 倒计时 | 已翻译 | 已翻译 |
| `rules.c4Label` | C4 timer (seconds) | pages.go:372 | C4 倒计时（秒） | 已翻译 | 已翻译 |
| `rules.c4hint` | mp_c4timer, 10 to 999 seconds | pages.go:373 | mp_c4timer，10 到 999 秒 | 已翻译 | 已翻译 |
| `rules.desc` | Written to the bot configs after the gamemode config, so these values win. | pages.go:361 | 这些值写在游戏模式配置之后，因此会覆盖前面的值。 | 已翻译 | 已翻译 |
| `rules.friendly` | Friendly fire | pages.go:363, view.go:351 | 友军伤害 | 已翻译 | 已翻译 |
| `rules.friendlyDesc` | Bots can damage teammates when friendly fire is on. | pages.go:363 | 开启友军伤害后，电脑玩家会伤害队友。 | 已翻译 | 已翻译 |
| `rules.game` | Game rules | pages.go:361 | 游戏规则 | 已翻译 | 已翻译 |
| `rules.molotov` | Molotov multiplier | pages.go:384, view.go:359 | 燃烧瓶伤害倍率 | 已翻译 | 已翻译 |
| `rules.molotovLabel` | Molotov damage multiplier | pages.go:381 | 燃烧瓶伤害倍率 | 已翻译 | 已翻译 |
| `rules.molotovhint` | inferno_damage and inferno_damage_ct, 0 or more | pages.go:382 | inferno_damage 与 inferno_damage_ct，大于或等于 0 | 已翻译 | 已翻译 |
| `rules.numbers` | Numbers | pages.go:368 | 数值 | 已翻译 | 已翻译 |
| `rules.overtime` | Overtime | pages.go:362, view.go:349 | 加时赛 | 已翻译 | 已翻译 |
| `rules.overtimeDesc` | Overtime continues the match instead of ending in a draw. | pages.go:362 | 开启后，比赛会进入加时赛，而不是以平局结束。 | 已翻译 | 已翻译 |
| `rules.reset` | Reset all rules | pages.go:388 | 重置所有规则 | 已翻译 | 已翻译 |
| `rules.resetConfirmAction` | Reset all rules | pages_play.go:51 | 重置所有规则 | 已翻译 | 已翻译 |
| `rules.resetConfirmBody` | This restores the panel defaults for every rule and number, and rewrites all three bot configs. This cannot be undone from the panel. | pages_play.go:47 | 这会恢复每条规则和数值的面板默认值，并重写三份电脑玩家配置。无法在面板中撤销此操作。 | 已翻译 | 已翻译 |
| `rules.resetConfirmTitle` | Reset all rules? | pages_play.go:46 | 重置所有规则？ | 已翻译 | 已翻译 |
| `rules.title` | Rules | i18n.go:126（extraEN 定义，源码未直接引用） | 规则 | 已翻译 | 已翻译 |
| `set.title` | Panel settings | data/i18n.json（基础词典） | 面板设置 | 已翻译 | 已翻译 |
| `settings.about` | About | pages_settings.go:121 | 关于 | 已翻译 | 已翻译 |
| `settings.aboutText` | CS2 Bot Improver panel, rewritten with mygo native UI. | pages_settings.go:134 | CS2 Bot Improver 面板，使用 mygo 原生界面重写。 | 已翻译 | 已翻译 |
| `settings.appearance` | Appearance | pages_settings.go:25, pages_settings.go:27 | 外观 | 已翻译 | 已翻译 |
| `settings.choose` | Choose folder | pages_settings.go:46 | 选择文件夹 | 已翻译 | 已翻译 |
| `settings.devs` | Contributors | pages_settings.go:182 | 贡献者 | 已翻译 | 已翻译 |
| `settings.groupGeneral` | General | pages_settings.go:16 | 常规 | 已翻译 | 已翻译 |
| `settings.groupMaintenance` | Patch & maintenance | pages_settings.go:75 | 补丁与维护 | 已翻译 | 已翻译 |
| `settings.install` | Installation | pages_settings.go:37 | 安装位置 | 已翻译 | 已翻译 |
| `settings.language` | Language | pages_settings.go:19, pages_settings.go:20 | 语言 | 已翻译 | 已翻译 |
| `settings.noFolder` | No game/csgo folder selected. | pages_settings.go:41 | 未选择 game/csgo 文件夹。 | 已翻译 | 已翻译 |
| `settings.open` | Open folder | pages_settings.go:47 | 打开文件夹 | 已翻译 | 已翻译 |
| `settings.panelRepo` | Panel software repository | pages_settings.go:140 | 面板软件仓库 | 已翻译 | 已翻译 |
| `settings.preInstallFileBackups` | Pre-install file backups | pages_settings.go:102 | 安装前文件备份 | 已翻译 | 已翻译 |
| `settings.preInstallFileBackupsCount` | Backups: {count} | pages_settings.go:105 | 备份：{count} | 已翻译 | 已翻译 |
| `settings.preInstallFileBackupsEmpty` | No pre-install file backups yet. | pages_settings.go:109 | 尚无安装前文件备份。 | 已翻译 | 已翻译 |
| `settings.preInstallFileBackupsLatest` | Latest backup: {name} | pages_settings.go:107 | 最新备份：{name} | 已翻译 | 已翻译 |
| `settings.preInstallFileBackupsOpen` | Open backup folder | pages_settings.go:111 | 打开备份文件夹 | 已翻译 | 已翻译 |
| `settings.upstreamRepo` | Upstream patch repository | pages_settings.go:173 | 上游补丁仓库 | 已翻译 | 已翻译 |
| `settings.version` | Version {v} | pages_settings.go:137, pages_settings.go:168, updates.go:220 | 版本 {v} | 已翻译 | 已翻译 |
| `side.label` | Side | pages.go:62 | 阵营 | 已翻译 | 已翻译 |
| `skins.account` | Steam account | pages_local_skins.go:828 | Steam 账号 | 已翻译 | 已翻译 |
| `skins.advancedFields` | Advanced fields | pages_local_skins.go:950 | 高级字段 | 已翻译 | 已翻译 |
| `skins.basicHint` | Leave optional fields blank to use defaults. | pages_local_skins.go:919 | 可选字段留空即使用默认值。 | 已翻译 | 已翻译 |
| `skins.charges` | Uses | pages_local_skins.go:229（动态键） | 使用次数 | 已翻译 | 已翻译 |
| `skins.checksumMismatch` | Mismatch | pages_local_skins.go:44 | 不匹配 | 已翻译 | 已翻译 |
| `skins.checksumStatus` | Checksum status | pages_local_skins.go:800 | 校验和状态 | 已翻译 | 已翻译 |
| `skins.checksumVerified` | Verified | pages_local_skins.go:42 | 已验证 | 已翻译 | 已翻译 |
| `skins.chooseAccount` | Choose a Steam account or enter a SteamID64. | pages_local_skins.go:838 | 选择 Steam 账号或输入 SteamID64。 | 已翻译 | 已翻译 |
| `skins.closeCs2Hint` | Close Counter-Strike 2 to change local skin loading. | pages_local_skins.go:725 | 请关闭 Counter-Strike 2 后再更改本地皮肤加载设置。 | 已翻译 | 已翻译 |
| `skins.compatibility` | Compatibility | pages_local_skins.go:773 | 兼容性 | 已翻译 | 已翻译 |
| `skins.compatibilityBlocked` | Blocked | pages_local_skins.go:58, pages_local_skins.go:90 | 不兼容 | 已翻译 | 已翻译 |
| `skins.compatibilityCompatible` | Compatible | pages_local_skins.go:53 | 兼容 | 已翻译 | 已翻译 |
| `skins.def` | Item definition | pages_local_skins.go:229（动态键） | 物品定义 | 已翻译 | 已翻译 |
| `skins.defaultDisabled` | Default disabled | pages_local_skins.go:809 | 默认禁用 | 已翻译 | 已翻译 |
| `skins.dependencyInstalled` | Installed | pages_local_skins.go:63 | 已安装 | 已翻译 | 已翻译 |
| `skins.dependencyMissing` | Missing | pages_local_skins.go:65 | 缺失 | 已翻译 | 已翻译 |
| `skins.editRecord` | Edit skin record | pages_local_skins.go:883 | 编辑皮肤记录 | 已翻译 | 已翻译 |
| `skins.equipment` | Equipment record | pages_local_skins.go:874 | 装备记录 | 已翻译 | 已翻译 |
| `skins.errorBlocked` | Local skin plugin requirements are not met. Check the Upstream patch, CounterStrikeSharp runtime, CS2 build, and plugin probes. | local_skins_plugin_ui.go:231, main.go:850 | 未满足本地皮肤插件的要求。请检查上游补丁、CounterStrikeSharp 运行时、CS2 构建和插件检查项。 | 已翻译 | 已翻译 |
| `skins.errorCharges` | Uses must be 0 or more. | pages_local_skins.go:468, pages_local_skins.go:517 | 使用次数必须大于或等于 0。 | 已翻译 | 已翻译 |
| `skins.errorChecksum` | The bundled local skin plugin payload checksum is invalid. | local_skins_plugin_ui.go:227, main.go:778 | 内置本地皮肤插件数据包的校验和无效。 | 已翻译 | 已翻译 |
| `skins.errorCs2Running` | Close Counter-Strike 2 before installing the local skin plugin. | local_skins_plugin_ui.go:225, main.go:776 | 安装本地皮肤插件前请关闭 Counter-Strike 2。 | 已翻译 | 已翻译 |
| `skins.errorDef` | Item definition must be 1 to 65535. | pages_local_skins.go:452, pages_local_skins.go:489, pages_local_skins.go:610 | 物品定义编号必须在 1 到 65535 之间。 | 已翻译 | 已翻译 |
| `skins.errorInstallFailed` | Could not install the local skin plugin. | local_skins_plugin_ui.go:179, local_skins_plugin_ui.go:241, main.go:792 | 无法安装本地皮肤插件。 | 已翻译 | 已翻译 |
| `skins.errorKey` | Item key (ID) must be a valid positive number. | pages_local_skins.go:596, pages_local_skins.go:603 | 物品键必须是有效的正数。 | 已翻译 | 已翻译 |
| `skins.errorKeychains` | Keychains must be valid JSON. | pages_local_skins.go:480, pages_local_skins.go:552 | 挂件必须是有效的 JSON。 | 已翻译 | 已翻译 |
| `skins.errorLegacyInventories` | Legacy relative inventories.json files exist. The Upstream plugin prefers them over the Panel runtime inventory. Migrate or remove those files before enabling Local skins. | local_skins_plugin_ui.go:229 | 存在旧的相对路径 inventories.json 文件。上游插件会优先使用它们，而不是面板的运行时库存。请先迁移或移除这些文件，再启用本地皮肤。 | 已翻译 | 已翻译 |
| `skins.errorLocked` | Another component operation is already running. Wait for it to finish. | local_skins_migration_ui.go:17, local_skins_plugin_ui.go:239, local_skins_plugin_ui.go:250, main.go:780 | 另一个组件操作正在运行。请等待其完成。 | 已翻译 | 已翻译 |
| `skins.errorMusicID` | Music ID must be 0 or more. | pages_local_skins.go:470, pages_local_skins.go:521 | 音乐盒 ID 必须大于或等于 0。 | 已翻译 | 已翻译 |
| `skins.errorNametag` | Name tag must be valid UTF-8 and at most 64 characters. | pages_local_skins.go:462 | 名称标签必须是有效的 UTF-8 编码，且不超过 64 个字符。 | 已翻译 | 已翻译 |
| `skins.errorPaint` | Paint must be 0 to 1000000. | pages_local_skins.go:454, pages_local_skins.go:493 | 涂装编号必须在 0 到 1000000 之间。 | 已翻译 | 已翻译 |
| `skins.errorPetID` | Pet ID must be 1 or more. | pages_local_skins.go:472, pages_local_skins.go:525 | 宠物 ID 必须大于或等于 1。 | 已翻译 | 已翻译 |
| `skins.errorSeed` | Seed must be 0 to 1000. | pages_local_skins.go:458, pages_local_skins.go:501 | 图案模板编号必须在 0 到 1000 之间。 | 已翻译 | 已翻译 |
| `skins.errorSouvenir` | Souvenir must be true or false. | pages_local_skins.go:539 | 纪念品字段必须为 true 或 false。 | 已翻译 | 已翻译 |
| `skins.errorStatTrak` | StatTrak must be -1 or more. | pages_local_skins.go:460, pages_local_skins.go:505 | StatTrak 必须大于或等于 -1。 | 已翻译 | 已翻译 |
| `skins.errorStickers` | Stickers must be valid JSON. | pages_local_skins.go:478, pages_local_skins.go:546 | 印花必须是有效的 JSON。 | 已翻译 | 已翻译 |
| `skins.errorStyle` | Style must be 0 or more. | pages_local_skins.go:464, pages_local_skins.go:509 | 样式必须大于或等于 0。 | 已翻译 | 已翻译 |
| `skins.errorTint` | Tint must be 0 or more. | pages_local_skins.go:466, pages_local_skins.go:513 | 色调必须大于或等于 0。 | 已翻译 | 已翻译 |
| `skins.errorUID` | UID must be 0 or more. | pages_local_skins.go:474, pages_local_skins.go:529 | UID 必须大于或等于 0。 | 已翻译 | 已翻译 |
| `skins.errorUpgradeLevel` | Upgrade level must be 0 or more. | pages_local_skins.go:476, pages_local_skins.go:533 | 升级等级必须大于或等于 0。 | 已翻译 | 已翻译 |
| `skins.errorWear` | Wear must be between 0 and 1. | pages_local_skins.go:456, pages_local_skins.go:497 | 磨损度必须在 0 到 1 之间。 | 已翻译 | 已翻译 |
| `skins.featureEnable` | Enable local skins | pages_local_skins.go:710, pages_local_skins.go:713 | 开启本地皮肤 | 已翻译 | 已翻译 |
| `skins.featureInfo` | Turn on Local skins before installing the local skin plugin. Skin records remain editable. | pages_local_skins.go:707 | 先开启本地皮肤功能，再安装本地皮肤插件。皮肤记录仍可编辑。 | 已翻译 | 已翻译 |
| `skins.featureOff` | Feature off | pages_local_skins.go:719 | 功能已关闭 | 已翻译 | 已翻译 |
| `skins.featureOn` | Feature on | pages_local_skins.go:717 | 功能已开启 | 已翻译 | 已翻译 |
| `skins.featureTitle` | Local skins feature | pages_local_skins.go:706 | 本地皮肤功能 | 已翻译 | 已翻译 |
| `skins.hash` | Hash | pages_local_skins.go:229（动态键） | 哈希 | 已翻译 | 已翻译 |
| `skins.hideRecord` | Done editing | pages_local_skins.go:881 | 完成编辑 | 已翻译 | 已翻译 |
| `skins.installNow` | Install now | pages_local_skins.go:229（动态键） | 立即安装 | 已翻译 | 已翻译 |
| `skins.installedNotice` | Local skin plugin installed. | local_skins_plugin_ui.go:217 | 本地皮肤插件已安装。 | 已翻译 | 已翻译 |
| `skins.installing` | Installing local skin plugin... | pages_local_skins.go:805, pages_local_skins.go:806 | 正在安装本地皮肤插件… | 已翻译 | 已翻译 |
| `skins.invalidRecord` | Invalid skin record. | pages_local_skins.go:314, pages_local_skins.go:334, pages_local_skins.go:483 | 无效的皮肤记录。 | 已翻译 | 已翻译 |
| `skins.invalidSteamID` | Enter a valid 17-digit SteamID64. | pages_local_skins.go:427 | 请输入有效的 17 位 SteamID64。 | 已翻译 | 已翻译 |
| `skins.key` | Item key (ID) | pages_local_skins.go:929 | 物品键 | 已翻译 | 已翻译 |
| `skins.keychains` | Keychains JSON | pages_local_skins.go:229（动态键） | 挂件 JSON | 已翻译 | 已翻译 |
| `skins.knife` | Knife record | pages_local_skins.go:229（动态键） | 刀具记录 | 已翻译 | 已翻译 |
| `skins.legacyAction` | Migrate legacy inventories | pages_local_skins.go:695 | 迁移旧版库存 | 已翻译 | 已翻译 |
| `skins.legacyBody` | An old relative inventories.json was found in the game directory. Back it up, import its valid records, and remove it from the game directory only after you confirm. | local_skins_migration_ui.go:35, local_skins_migration_ui.go:132 | 游戏目录中存在旧的相对路径 inventories.json。确认后，面板会先备份、导入有效记录，再从游戏目录移除该文件。 | 已翻译 | 已翻译 |
| `skins.legacyConfirm` | The Panel backs up these files before changing anything, validates every record, saves records to the Panel skin store, and removes the legacy files from the game directory. Cancel leaves the files unchanged. | local_skins_migration_ui.go:141 | 面板会先备份这些文件，验证每条记录，将记录保存到面板皮肤记录库，然后从游戏目录移除旧版文件。取消不会更改任何文件。 | 已翻译 | 已翻译 |
| `skins.legacyConfirmAction` | Back up, import, and remove | local_skins_migration_ui.go:150 | 备份、导入并移除 | 已翻译 | 已翻译 |
| `skins.legacyDialogTitle` | Migrate legacy inventories? | local_skins_migration_ui.go:116 | 迁移旧版库存？ | 已翻译 | 已翻译 |
| `skins.legacyErrorBackup` | Could not back up the legacy inventories file. Nothing was changed. | local_skins_migration_ui.go:25 | 无法备份旧版库存文件。未进行任何更改。 | 已翻译 | 已翻译 |
| `skins.legacyErrorFailed` | Could not migrate the legacy inventories file. The original file and its backup were kept. | local_skins_migration_ui.go:29, local_skins_migration_ui.go:59 | 无法迁移旧版库存文件。原始文件及其备份均已保留。 | 已翻译 | 已翻译 |
| `skins.legacyErrorInvalid` | The legacy inventories file contains invalid records. The original file and its backup were kept. Fix the records and try again. | local_skins_migration_ui.go:21 | 旧版库存文件包含无效记录。原始文件及其备份均已保留。请修复记录后重试。 | 已翻译 | 已翻译 |
| `skins.legacyErrorParse` | The legacy inventories file could not be parsed. The original file and its backup were kept. Fix the file and try again. | local_skins_migration_ui.go:19 | 无法解析旧版库存文件。原始文件及其备份均已保留。请修复文件后重试。 | 已翻译 | 已翻译 |
| `skins.legacyErrorRead` | The legacy inventories file could not be read. The original file and its backup were kept. | local_skins_migration_ui.go:23 | 无法读取旧版库存文件。原始文件及其备份均已保留。 | 已翻译 | 已翻译 |
| `skins.legacyErrorRemove` | The legacy inventories file records were imported, but the game-directory file could not be removed. The backup was kept. | local_skins_migration_ui.go:27 | 已导入旧版库存文件中的记录，但无法从游戏目录移除该文件。备份已保留。 | 已翻译 | 已翻译 |
| `skins.legacyFiles` | Detected files | local_skins_migration_ui.go:36, local_skins_migration_ui.go:133 | 检测到的文件 | 已翻译 | 已翻译 |
| `skins.legacyLayoutBody` | The Local skin plugin is installed directly in addons. Turn Enable local skins off, then on again to reinstall it in .cs2-panel-skins. The Panel does not move the old files automatically. | main.go:790, pages_local_skins.go:399, pages_local_skins.go:738 | 本地皮肤插件当前直接安装在 addons 中。请先关闭再开启“开启本地皮肤”，以便重新安装到 .cs2-panel-skins。面板不会自动移动旧文件。 | 已翻译 | 已翻译 |
| `skins.legacyLayoutTitle` | Old Local skin plugin layout detected | pages_local_skins.go:398 | 检测到旧版本地皮肤插件布局 | 已翻译 | 已翻译 |
| `skins.legacyProgress` | Migrating legacy inventories... | local_skins_migration_ui.go:118, local_skins_migration_ui.go:119 | 正在迁移旧版库存… | 已翻译 | 已翻译 |
| `skins.legacyResultBackedUp` | Backups | local_skins_migration_ui.go:106 | 备份文件 | 已翻译 | 已翻译 |
| `skins.legacyResultImported` | Imported SteamID64 records | local_skins_migration_ui.go:104 | 已导入的 SteamID64 记录 | 已翻译 | 已翻译 |
| `skins.legacyResultRemoved` | Removed from game directory | local_skins_migration_ui.go:105 | 已从游戏目录移除 | 已翻译 | 已翻译 |
| `skins.legacySuccess` | Legacy inventories imported. | local_skins_migration_ui.go:90, local_skins_migration_ui.go:103 | 旧版库存已导入。 | 已翻译 | 已翻译 |
| `skins.legacyTitle` | Legacy inventory file found | pages_local_skins.go:689 | 发现旧版库存文件 | 已翻译 | 已翻译 |
| `skins.linkConflict` | A file or folder blocks the Local skin plugin link path. Remove it and retry. | local_skins_plugin_ui.go:235, main.go:786 | 有文件或文件夹占用了本地皮肤插件链接路径。请移除后重试。 | 已翻译 | 已翻译 |
| `skins.linkCs2Running` | Close Counter-Strike 2 before changing local skin plugin links. | local_skins_plugin_ui.go:233, main.go:784 | 更改本地皮肤插件链接前请关闭 Counter-Strike 2。 | 已翻译 | 已翻译 |
| `skins.linkFailed` | Could not change the Local skin plugin links. Close CS2 and retry. | local_skins_plugin_ui.go:237, main.go:788 | 无法更改本地皮肤插件链接。请关闭 CS2 后重试。 | 已翻译 | 已翻译 |
| `skins.manageLocalSkins` | Manage local skins | view.go:599 | 管理本地皮肤 | 已翻译 | 已翻译 |
| `skins.manualHint` | 17-digit SteamID64 | pages_local_skins.go:853 | 17 位 SteamID64 | 已翻译 | 已翻译 |
| `skins.manualLabel` | Manual SteamID64 | pages_local_skins.go:853 | 手动输入 SteamID64 | 已翻译 | 已翻译 |
| `skins.mode` | Game mode | pages_local_skins.go:819 | 游戏模式 | 已翻译 | 已翻译 |
| `skins.mostRecent` | Most recent | pages_local_skins.go:846 | 最近使用 | 已翻译 | 已翻译 |
| `skins.mostRecentChanged` | The most recent Steam account is {recent}, but {selected} is selected. Selection was not changed. | pages_local_skins.go:859 | 最近的 Steam 账号是 {recent}，但当前选择的是 {selected}。选择未更改。 | 已翻译 | 已翻译 |
| `skins.musicId` | Music ID | pages_local_skins.go:223 | 音乐盒 ID | 已翻译 | 已翻译 |
| `skins.nametag` | Name tag | pages_local_skins.go:229（动态键） | 名称标签 | 已翻译 | 已翻译 |
| `skins.nametagLabel` | Name tag (optional) | pages_local_skins.go:989 | 名称标签（可选） | 已翻译 | 已翻译 |
| `skins.needAccount` | Select a SteamID64 first. | pages_local_skins.go:579 | 请先选择 SteamID64。 | 已翻译 | 已翻译 |
| `skins.noAccount` | No SteamID64 selected | pages_local_skins.go:832 | 未选择 SteamID64 | 已翻译 | 已翻译 |
| `skins.overviewCs2Short` | CS2 running | local_skins_plugin_ui.go:70 | CS2 正在运行 | 已翻译 | 已翻译 |
| `skins.overviewStatusBroken` | Local skin plugin: Broken | local_skins_plugin_ui.go:57 | 本地皮肤插件：已损坏 | 已翻译 | 已翻译 |
| `skins.overviewStatusEnabled` | Local skin plugin: Enabled | local_skins_plugin_ui.go:63, local_skins_plugin_ui.go:68 | 本地皮肤插件：已启用 | 已翻译 | 已翻译 |
| `skins.overviewStatusFeatureOff` | Local skin plugin: Feature off | local_skins_plugin_ui.go:47 | 本地皮肤插件：功能已关闭 | 已翻译 | 已翻译 |
| `skins.overviewStatusLegacyLayout` | Local skin plugin: Old addons layout | local_skins_plugin_ui.go:55 | 本地皮肤插件：旧版 addons 布局 | 已翻译 | 已翻译 |
| `skins.overviewStatusNotInstalled` | Local skin plugin: Not installed | local_skins_plugin_ui.go:53 | 本地皮肤插件：未安装 | 已翻译 | 已翻译 |
| `skins.overviewStatusOutdated` | Local skin plugin: Outdated | local_skins_plugin_ui.go:59 | 本地皮肤插件：已过时 | 已翻译 | 已翻译 |
| `skins.overviewStatusStored` | Local skin plugin: Stored · Bot load off | local_skins_plugin_ui.go:61 | 本地皮肤插件：已存储 · 电脑玩家模式不加载 | 已翻译 | 已翻译 |
| `skins.overviewStatusStoredOnly` | Local skin plugin: Stored | local_skins_plugin_ui.go:65 | 本地皮肤插件：已存储 | 已翻译 | 已翻译 |
| `skins.overviewStatusUpdating` | Local skin plugin: Updating... | local_skins_plugin_ui.go:44 | 本地皮肤插件：正在更新… | 已翻译 | 已翻译 |
| `skins.paint` | Paint | pages_local_skins.go:229（动态键） | 涂装 | 已翻译 | 已翻译 |
| `skins.payloadVersion` | Payload version | pages_local_skins.go:796 | 插件包版本 | 已翻译 | 已翻译 |
| `skins.petId` | Pet ID | pages_local_skins.go:225 | 宠物 ID | 已翻译 | 已翻译 |
| `skins.planABody` | The local skin plugin only works in Bot mode. Switch this profile to Bot mode before enabling it. No changes were made. | pages_local_skins.go:229（动态键） | 本地皮肤插件只在电脑玩家模式下工作。请先将此配置切换到电脑玩家模式，再启用插件。未做任何更改。 | 已翻译 | 已翻译 |
| `skins.planABodyAction` | The local skin plugin only loads in Bot mode. Switching to Bot mode changes the profile mode, then installs the plugin. | pages_local_skins.go:229（动态键） | 本地皮肤插件只在电脑玩家模式下加载。切换后会改成电脑玩家模式，随后安装插件。 | 已翻译 | 已翻译 |
| `skins.planAStay` | Stay in Online mode | pages_local_skins.go:229（动态键） | 保持在线模式 | 已翻译 | 已翻译 |
| `skins.planASwitch` | Switch to Bot mode & install | pages_local_skins.go:229（动态键） | 切换到电脑玩家模式并安装 | 已翻译 | 已翻译 |
| `skins.planATitle` | Switch to Bot mode | pages_local_skins.go:229（动态键） | 切换到电脑玩家模式 | 已翻译 | 已翻译 |
| `skins.plugin` | Local skin plugin | pages_local_skins.go:732 | 本地皮肤插件 | 已翻译 | 已翻译 |
| `skins.pluginBroken` | Installed Local skin plugin files are missing or modified. Repair or reinstall the Local skin plugin. | pages_local_skins.go:672 | 已安装的本地皮肤插件文件缺失或被修改。请修复或重新安装本地皮肤插件。 | 已翻译 | 已翻译 |
| `skins.pluginBrokenDetail` | Installed Local skin plugin files are missing or modified: {paths}. Repair or reinstall the Local skin plugin. | pages_local_skins.go:670 | 已安装的本地皮肤插件文件缺失或被修改：{paths}。请修复或重新安装本地皮肤插件。 | 已翻译 | 已翻译 |
| `skins.pluginOutdatedDetail` | The installed Local skin plugin is outdated. Enable it to update to the bundled version. | pages_local_skins.go:664 | 已安装的本地皮肤插件已过时。启用即可更新到内置版本。 | 已翻译 | 已翻译 |
| `skins.prefFeatureOff` | Feature off — this preference has no effect. | pages_local_skins.go:229（动态键） | 功能已关闭 — 此偏好不生效。 | 已翻译 | 已翻译 |
| `skins.prefOff` | Off — keep the plugin installed, do not load | pages_local_skins.go:229（动态键） | 关闭 — 保留插件但不加载 | 已翻译 | 已翻译 |
| `skins.prefOn` | On — load the plugin in Bot mode | pages_local_skins.go:229（动态键） | 开启 — 在电脑玩家模式下加载插件 | 已翻译 | 已翻译 |
| `skins.preset` | Preset | pages_local_skins.go:898, pages_local_skins.go:909 | 预设 | 已翻译 | 已翻译 |
| `skins.preset.agents-phoenix` | Phoenix Connexion Agent | pages_local_skins.go:906（动态键） | 凤凰商号探员 | 已翻译 | 已翻译 |
| `skins.preset.agents-sas` | SAS Agent | pages_local_skins.go:906（动态键） | SAS 探员 | 已翻译 | 已翻译 |
| `skins.preset.collectible-pin` | Genuine Collectible Pin | pages_local_skins.go:906（动态键） | 纯正收藏胸章 | 已翻译 | 已翻译 |
| `skins.preset.ct-awp-dragon-lore` | AWP \| Dragon Lore | pages_local_skins.go:906（动态键） | AWP \| 巨龙传说 | 已翻译 | 已翻译 |
| `skins.preset.ct-m4a1s-printstream` | M4A1-S \| Printstream | pages_local_skins.go:906（动态键） | M4A1消音版 \| 印花集 | 已翻译 | 已翻译 |
| `skins.preset.gloves-moto-cobalt` | Moto Gloves \| Cobalt | pages_local_skins.go:906（动态键） | 摩托手套 \| 钴蓝 | 已翻译 | 已翻译 |
| `skins.preset.gloves-sport-vice` | Sport Gloves \| Vice | pages_local_skins.go:906（动态键） | 运动手套 \| 迈阿密风云 | 已翻译 | 已翻译 |
| `skins.preset.graffiti-spray` | Spray \| Default | pages_local_skins.go:906（动态键） | 涂鸦 \| 默认 | 已翻译 | 已翻译 |
| `skins.preset.knife-butterfly-fade` | Butterfly Knife \| Fade | pages_local_skins.go:906（动态键） | 蝴蝶刀 \| 渐变之色 | 已翻译 | 已翻译 |
| `skins.preset.knife-karambit-doppler` | Karambit \| Doppler | pages_local_skins.go:906（动态键） | 爪子刀 \| 多普勒 | 已翻译 | 已翻译 |
| `skins.preset.loadout-ct-rifle` | CT Rifle Loadout | pages_local_skins.go:906（动态键） | CT 步枪配置 | 已翻译 | 已翻译 |
| `skins.preset.loadout-t-rifle` | T Rifle Loadout | pages_local_skins.go:906（动态键） | T 步枪配置 | 已翻译 | 已翻译 |
| `skins.preset.music-kit` | Music Kit | pages_local_skins.go:906（动态键） | 音乐盒 | 已翻译 | 已翻译 |
| `skins.preset.pet-chicken` | Pet \| Chicken | pages_local_skins.go:906（动态键） | 宠物鸡 | 已翻译 | 已翻译 |
| `skins.preset.t-ak47-redline` | AK-47 \| Redline | pages_local_skins.go:906（动态键） | AK-47 \| 红线 | 已翻译 | 已翻译 |
| `skins.preset.t-glock-fade` | Glock-18 \| Fade | pages_local_skins.go:906（动态键） | 格洛克18型 \| 渐变之色 | 已翻译 | 已翻译 |
| `skins.presetCustom` | Custom | pages_local_skins.go:903 | 自定义 | 已翻译 | 已翻译 |
| `skins.reasonBuildMismatch` | This CS2 build is not supported by the bundled Local skins plugin. Use the supported build or update the plugin. | pages_local_skins.go:82 | 内置本地皮肤插件不支持此 CS2 构建版本。请使用受支持的版本或更新插件。 | 已翻译 | 已翻译 |
| `skins.reasonDescriptorUnavailable` | The bundled Local skins compatibility descriptor could not be loaded. Reinstall the Panel. | pages_local_skins.go:86 | 无法读取内置本地皮肤兼容性描述。请重新安装面板。 | 已翻译 | 已翻译 |
| `skins.reasonMissingRuntime` | The Upstream CounterStrikeSharp runtime is missing. Reinstall or repair the Upstream patch. | pages_local_skins.go:76 | 缺少上游的 CounterStrikeSharp 运行时。请重新安装或修复上游补丁。 | 已翻译 | 已翻译 |
| `skins.reasonMissingUpstreamPatch` | Install the verified Upstream patch before enabling Local skins. | pages_local_skins.go:74 | 启用本地皮肤前，请先安装已验证的上游补丁。 | 已翻译 | 已翻译 |
| `skins.reasonPlatformMismatch` | The installed components target another platform. Reinstall them for the detected CS2 platform. | pages_local_skins.go:80 | 已安装的组件针对其他平台。请根据检测到的 CS2 平台重新安装。 | 已翻译 | 已翻译 |
| `skins.reasonPluginStateInvalid` | The installed Local skin plugin state could not be read. Reinstall the plugin. | pages_local_skins.go:88 | 无法读取已安装的本地皮肤插件状态。请重新安装插件。 | 已翻译 | 已翻译 |
| `skins.reasonProbeFailure` | Plugin signature probes failed. Reinstall the verified Upstream patch or update the plugin. | pages_local_skins.go:84 | 插件签名检查失败。请重新安装已验证的上游补丁或更新插件。 | 已翻译 | 已翻译 |
| `skins.reasonRuntimeIncompatible` | The Upstream CounterStrikeSharp runtime failed verification. Install the verified Upstream patch before enabling Local skins. | pages_local_skins.go:78 | 上游 CounterStrikeSharp 运行时未通过验证。请先安装已验证的上游补丁，再启用本地皮肤。 | 已翻译 | 已翻译 |
| `skins.recordSummary` | Open the editor to choose a slot and customize a skin record. | pages_local_skins.go:875 | 打开编辑器选择部位并自定义皮肤记录。 | 已翻译 | 已翻译 |
| `skins.restartRequired` | Restart CS2 to apply the saved skins. | pages_local_skins.go:967 | 重启 CS2 后应用已保存的皮肤。 | 已翻译 | 已翻译 |
| `skins.retryInstall` | Retry install | pages_local_skins.go:761, view.go:190 | 重试安装 | 已翻译 | 已翻译 |
| `skins.runtimeApiCompatibility` | Runtime API compatibility | pages_local_skins.go:786 | 运行时 API 兼容性 | 已翻译 | 已翻译 |
| `skins.runtimeDependency` | CounterStrikeSharp runtime | pages_local_skins.go:782 | CounterStrikeSharp 运行时 | 已翻译 | 已翻译 |
| `skins.save` | Save skin record | pages_local_skins.go:959 | 保存皮肤记录 | 已翻译 | 已翻译 |
| `skins.saveFailed` | Could not save the skin record. | pages_local_skins.go:413, pages_local_skins.go:435, pages_local_skins.go:640 | 无法保存皮肤记录。 | 已翻译 | 已翻译 |
| `skins.saved` | Skin record saved. | pages_local_skins.go:964 | 皮肤记录已保存。 | 已翻译 | 已翻译 |
| `skins.seed` | Seed | pages_local_skins.go:229（动态键） | 图案模板 | 已翻译 | 已翻译 |
| `skins.select` | Select | pages_local_skins.go:848 | 选择 | 已翻译 | 已翻译 |
| `skins.selectedAccount` | Selected SteamID64: {id} | pages_local_skins.go:834 | 已选 SteamID64：{id} | 已翻译 | 已翻译 |
| `skins.slot` | Equipment slot | pages_local_skins.go:890, pages_local_skins.go:893 | 装备槽位 | 已翻译 | 已翻译 |
| `skins.slot.agents` | Agents | pages_local_skins.go:892（动态键） | 探员 | 已翻译 | 已翻译 |
| `skins.slot.collectible` | Collectible | pages_local_skins.go:892（动态键） | 收藏品 | 已翻译 | 已翻译 |
| `skins.slot.ctWeapons` | CT weapons | pages_local_skins.go:892（动态键） | CT 武器 | 已翻译 | 已翻译 |
| `skins.slot.gloves` | Gloves | pages_local_skins.go:892（动态键） | 手套 | 已翻译 | 已翻译 |
| `skins.slot.graffiti` | Graffiti | pages_local_skins.go:892（动态键） | 涂鸦 | 已翻译 | 已翻译 |
| `skins.slot.knives` | Knives | pages_local_skins.go:892（动态键） | 刀具 | 已翻译 | 已翻译 |
| `skins.slot.loadout` | Loadout | pages_local_skins.go:892（动态键） | 物品配置 | 已翻译 | 已翻译 |
| `skins.slot.musicKit` | Music kit | pages_local_skins.go:892（动态键） | 音乐盒 | 已翻译 | 已翻译 |
| `skins.slot.pet` | Pet | pages_local_skins.go:892（动态键） | 宠物 | 已翻译 | 已翻译 |
| `skins.slot.tWeapons` | T weapons | pages_local_skins.go:892（动态键） | T 武器 | 已翻译 | 已翻译 |
| `skins.souvenir` | Souvenir | pages_local_skins.go:229（动态键） | 纪念品 | 已翻译 | 已翻译 |
| `skins.stattrak` | StatTrak | pages_local_skins.go:221 | StatTrak | 保留原文 | 保留原文 |
| `skins.stattrakLabel` | StatTrak (optional) | pages_local_skins.go:987 | StatTrak（可选） | 已翻译 | 已翻译 |
| `skins.status` | Status | pages_local_skins.go:734 | 状态 | 已翻译 | 已翻译 |
| `skins.statusBroken` | Broken | pages_local_skins.go:31 | 已损坏 | 已翻译 | 已翻译 |
| `skins.statusDisabled` | Disabled | pages_local_skins.go:27 | 已禁用 | 已翻译 | 已翻译 |
| `skins.statusEnabled` | Enabled | pages_local_skins.go:22 | 已启用 | 已翻译 | 已翻译 |
| `skins.statusNotInstalled` | Not installed | pages_local_skins.go:35, pages_local_skins.go:754 | 未安装 | 已翻译 | 已翻译 |
| `skins.statusOutdated` | Outdated | pages_local_skins.go:33 | 已过时 | 已翻译 | 已翻译 |
| `skins.statusStored` | Stored, not enabled in addons (not loaded in Online mode) | pages_local_skins.go:24, pages_local_skins.go:29 | 已存储，未在 addons 中启用（在线模式不加载） | 已翻译 | 已翻译 |
| `skins.stickers` | Stickers JSON | pages_local_skins.go:229（动态键） | 印花 JSON | 已翻译 | 已翻译 |
| `skins.style` | Style | pages_local_skins.go:229（动态键） | 样式 | 已翻译 | 已翻译 |
| `skins.team` | Team | pages_local_skins.go:914, pages_local_skins.go:915 | 队伍 | 已翻译 | 已翻译 |
| `skins.tint` | Tint | pages_local_skins.go:229（动态键） | 色调 | 已翻译 | 已翻译 |
| `skins.title` | Local skins | view.go:79, view.go:150 | 本地皮肤 | 已翻译 | 已翻译 |
| `skins.uid` | UID | pages_local_skins.go:229（动态键） | UID | 保留原文 | 保留原文 |
| `skins.uninstall` | Uninstall | pages_local_skins.go:229（动态键） | 卸载 | 已翻译 | 已翻译 |
| `skins.uninstallAction` | Uninstall plugin | pages_local_skins.go:229（动态键） | 卸载插件 | 已翻译 | 已翻译 |
| `skins.uninstallConfirm` | Uninstall the local skin plugin? | pages_local_skins.go:229（动态键） | 确定卸载本地皮肤插件？ | 已翻译 | 已翻译 |
| `skins.uninstallCs2Running` | Close Counter-Strike 2 before uninstalling the local skin plugin. | local_skins_plugin_ui.go:248, local_skins_plugin_ui.go:269, main.go:782 | 卸载本地皮肤插件前请关闭 Counter-Strike 2。 | 已翻译 | 已翻译 |
| `skins.uninstallFailed` | Could not uninstall the local skin plugin. | local_skins_plugin_ui.go:252, local_skins_plugin_ui.go:275 | 无法卸载本地皮肤插件。 | 已翻译 | 已翻译 |
| `skins.uninstallFeatureAction` | Disabling the Local skins feature will also uninstall the local skin plugin and turn off the Bot load preference. Skin records, the Upstream patch, shared runtime, and unowned files are preserved. | pages_local_skins.go:229（动态键） | 关闭本地皮肤功能也会卸载本地皮肤插件，并关闭电脑玩家模式加载偏好。皮肤记录、上游补丁、共享运行时和非受管文件都会保留。 | 已翻译 | 已翻译 |
| `skins.uninstallIncomplete` | Uninstall incomplete. Remove these residual files before retrying: {paths} | local_skins_plugin_ui.go:258, main.go:847 | 卸载未完成。请先移除以下残留文件，然后重试：{paths} | 已翻译 | 已翻译 |
| `skins.uninstallPreferenceAction` | Turning off the Bot load preference will uninstall the local skin plugin while keeping the Local skins feature enabled. Skin records, the Upstream patch, shared runtime, and unowned files are preserved. | pages_local_skins.go:229（动态键） | 关闭电脑玩家模式加载偏好会卸载本地皮肤插件，但本地皮肤功能保持开启。皮肤记录、上游补丁、共享运行时和非受管文件都会保留。 | 已翻译 | 已翻译 |
| `skins.uninstallProgress` | Uninstalling local skin plugin... | pages_local_skins.go:229（动态键） | 正在卸载本地皮肤插件… | 已翻译 | 已翻译 |
| `skins.uninstallRequirement` | Close CS2 before continuing. Only plugin-owned files, the dedicated config, generated runtime inventory, and empty created directories are removed. Skin records, the Upstream patch, shared runtime, and unowned files are preserved. | pages_local_skins.go:229（动态键） | 继续前请关闭 CS2。只会移除插件自有文件、专用配置、生成的运行时库存和新建的空目录。皮肤记录、上游补丁、共享运行时和非受管文件都会保留。 | 已翻译 | 已翻译 |
| `skins.uninstallRetry` | Retry uninstall | pages_local_skins.go:229（动态键） | 重试卸载 | 已翻译 | 已翻译 |
| `skins.uninstallSuccess` | Local skin plugin uninstalled. | pages_local_skins.go:229（动态键） | 本地皮肤插件已卸载。 | 已翻译 | 已翻译 |
| `skins.uninstallTitle` | Uninstall local skin plugin | pages_local_skins.go:229（动态键） | 卸载本地皮肤插件 | 已翻译 | 已翻译 |
| `skins.uninstalledNotice` | Local skin plugin uninstalled. | local_skins_plugin_ui.go:301 | 本地皮肤插件已卸载。 | 已翻译 | 已翻译 |
| `skins.updatePlugin` | Update plugin | pages_local_skins.go:745 | 更新插件 | 已翻译 | 已翻译 |
| `skins.upgradeLevel` | Upgrade level | pages_local_skins.go:227 | 升级等级 | 已翻译 | 已翻译 |
| `skins.upstreamDependency` | Upstream patch | pages_local_skins.go:778 | 上游补丁 | 已翻译 | 已翻译 |
| `skins.useManual` | Use SteamID64 | pages_local_skins.go:854 | 使用 SteamID64 | 已翻译 | 已翻译 |
| `skins.vacNotice` | Third-party local skin plugins and counter-strike inventory tools can be detected by VAC or game servers. Validate every plugin and inventory source manually before use in Counter-Strike 2; this panel cannot guarantee account safety. | pages_local_skins.go:677 | 第三方本地皮肤插件和 Counter-Strike 库存工具可能会被 VAC 或游戏服务器检测。在 Counter-Strike 2 中使用前，请手动验证每个插件和库存来源；面板无法保证账号安全。 | 已翻译 | 已翻译 |
| `skins.wear` | Wear | pages_local_skins.go:229（动态键） | 磨损度 | 已翻译 | 已翻译 |
| `skins.wearLabel` | Wear (0.00–1.00, optional) | pages_local_skins.go:985 | 磨损度（0.00–1.00，可选） | 已翻译 | 已翻译 |
| `st.allPresent` | Every file is in place | data/i18n.json（基础词典） | 全部文件齐全 | 已翻译 | 已翻译 |
| `st.cs2` | CS2 | view.go:268 | CS2 | 保留原文 | 保留原文 |
| `st.files` | File check | view.go:277 | 文件检查 | 已翻译 | 已翻译 |
| `st.filesPresent` | {present}/{total} present | view.go:249 | {present}/{total} 个文件已就位 | 已翻译 | 已翻译 |
| `st.missing` | {n} not found | view.go:254 | {n} 个文件缺失 | 已翻译 | 已翻译 |
| `st.notInstalled` | Not installed | updates.go:989 | 未安装 | 已翻译 | 已翻译 |
| `st.patch` | Patch | view.go:289 | 补丁 | 已翻译 | 已翻译 |
| `st.patchLabel` | Patch: {state} · open check details | view.go:288 | 补丁：{state} · 打开检查详情 | 已翻译 | 已翻译 |
| `st.unverified` | Unverified | pages_local_skins.go:46, pages_local_skins.go:56, pages_local_skins.go:106, updates.go:994 | 未验证 | 已翻译 | 已翻译 |
| `st.verified` | Verified | updates.go:992 | 已验证 | 已翻译 | 已翻译 |
| `st.viewMissing` | Show missing files | view.go:273 | 打开缺失文件列表 | 已翻译 | 已翻译 |
| `st.wrongLocation` | Wrong folder — move these files to game\csgo | view.go:252, view.go:308 | 位置错误 — 请将这些文件移到 game\csgo | 已翻译 | 已翻译 |
| `tb.close` | Close panel | data/i18n.json（基础词典） | 关闭窗口 | 已翻译 | 已翻译 |
| `tb.maximize` | Maximize | i18n.go:172（extraEN 定义，源码未直接引用） | 最大化 | 已翻译 | 已翻译 |
| `tb.minimize` | Minimize panel | data/i18n.json（基础词典） | 最小化窗口 | 已翻译 | 已翻译 |
| `team.ct` | CT | pages.go:62, pages_local_skins.go:915 | CT | 保留原文 | 保留原文 |
| `team.t` | T | pages.go:62, pages_local_skins.go:915 | T | 保留原文 | 保留原文 |
| `toast.aimChanged` | Aim preset changed | main.go:1066 | 瞄准部位已更改 | 已翻译 | 已翻译 |
| `toast.botItemsChanged` | Bot items changed | main.go:1110 | 电脑玩家物品已更改 | 已翻译 | 已翻译 |
| `toast.difficultyChanged` | Bot difficulty changed | main.go:1047 | 电脑玩家难度已更改 | 已翻译 | 已翻译 |
| `toast.dropKnivesChanged` | Drop Knives changed | main.go:1226, main.go:1246 | 丢弃刀具已更改 | 已翻译 | 已翻译 |
| `toast.folderSet` | CS2 folder set | main.go:1318 | CS2 文件夹已设置 | 已翻译 | 已翻译 |
| `toast.launching` | Launching CS2 | main.go:1271 | 正在启动 CS2 | 已翻译 | 已翻译 |
| `toast.launchingBot` | Launching CS2 in bot mode | main.go:1269 | 正在以电脑玩家模式启动 CS2 | 已翻译 | 已翻译 |
| `toast.modeChanged` | Mode changed | main.go:1020 | 模式已更改 | 已翻译 | 已翻译 |
| `toast.nadesChanged` | Grenade preset changed | main.go:1085 | 投掷物预设已更改 | 已翻译 | 已翻译 |
| `toast.rulesChanged` | Rules changed | main.go:1129, main.go:1168, main.go:1207 | 规则已更改 | 已翻译 | 已翻译 |
| `toast.rulesReset` | Rules reset | pages.go:403 | 规则已重置 | 已翻译 | 已翻译 |
| `tray.quit` | Quit | tray.go:17 | 退出 | 已翻译 | 已翻译 |
| `tray.show` | Show panel | tray.go:15 | 显示面板 | 已翻译 | 已翻译 |
| `updates.cancel` | Cancel | local_skins_migration_ui.go:148, pages_play.go:50, pages_play.go:67, updates.go:226, updates.go:509, updates.go:692 等 | 取消 | 已翻译 | 已翻译 |
| `updates.check` | Check for updates | pages_settings.go:127 | 检查更新 | 已翻译 | 已翻译 |
| `updates.checkFailed` | Could not check for Panel software updates. | pages_settings.go:150 | 无法检查面板软件更新。 | 已翻译 | 已翻译 |
| `updates.checking` | Checking... | pages_settings.go:125 | 正在检查… | 已翻译 | 已翻译 |
| `updates.confirmTitle` | Update Panel software? | updates.go:219 | 更新面板软件？ | 已翻译 | 已翻译 |
| `updates.install` | Install update | updates.go:228 | 安装更新 | 已翻译 | 已翻译 |
| `updates.installFailed` | Could not install the Panel software update. | updates.go:197 | 无法安装面板软件更新。 | 已翻译 | 已翻译 |
| `updates.managed` | Panel updates are managed by your package manager. | pages_settings.go:154 | 面板更新由包管理器管理。 | 已翻译 | 已翻译 |
| `updates.open` | Open release page | pages_settings.go:98 | 打开发布页面 | 已翻译 | 已翻译 |
| `updates.panel` | Panel software | i18n.go:76（extraEN 定义，源码未直接引用） | 面板软件 | 已翻译 | 已翻译 |
| `updates.progress` | Downloading update... | updates.go:232, updates.go:233 | 正在下载更新… | 已翻译 | 已翻译 |
| `updates.title` | Updates | i18n.go:75（extraEN 定义，源码未直接引用） | 更新 | 已翻译 | 已翻译 |
| `updates.upToDate` | Up to date | pages_settings.go:147 | 已是最新 | 已翻译 | 已翻译 |
| `updates.upstream` | Upstream patch | i18n.go:77（extraEN 定义，源码未直接引用） | 上游补丁 | 已翻译 | 已翻译 |
| `updates.upstreamLatest` | Latest: {tag} | i18n.go:78（extraEN 定义，源码未直接引用） | 最新：{tag} | 已翻译 | 已翻译 |
| `upstream.adopt` | Adopt legacy install | pages_settings.go:95 | 接管旧版安装 | 已翻译 | 已翻译 |
| `upstream.adoptAction` | Adopt and uninstall | updates.go:948 | 接管并卸载 | 已翻译 | 已翻译 |
| `upstream.adoptBackup` | Back up current files | updates.go:945 | 备份当前文件 | 已翻译 | 已翻译 |
| `upstream.adoptBackupProgress` | Backing up current patch files... | updates.go:881 | 正在备份当前补丁文件… | 已翻译 | 已翻译 |
| `upstream.adoptCancelHint` | Cancel to leave all files unchanged. | updates.go:931 | 取消可保持所有文件不变。 | 已翻译 | 已翻译 |
| `upstream.adoptConfirm` | Adopt legacy Upstream patch {tag}? | updates.go:929 | 接管旧版上游补丁 {tag}？ | 已翻译 | 已翻译 |
| `upstream.adoptFailed` | Could not adopt the legacy Upstream patch. | updates.go:734, updates.go:744, updates.go:786, updates.go:820 | 无法接管旧版上游补丁。 | 已翻译 | 已翻译 |
| `upstream.adoptFileLine` | {state}: {path} | updates.go:907 | {state}：{path} | 已翻译 | 已翻译 |
| `upstream.adoptFileMatching` | Matching | updates.go:900 | 一致 | 已翻译 | 已翻译 |
| `upstream.adoptFileMissing` | Missing | updates.go:905 | 缺失 | 已翻译 | 已翻译 |
| `upstream.adoptFileModified` | Modified | updates.go:903 | 已修改 | 已翻译 | 已翻译 |
| `upstream.adoptFilesTitle` | Installed patch files | updates.go:898 | 已安装的补丁文件 | 已翻译 | 已翻译 |
| `upstream.adoptLegacyDetected` | Legacy Upstream patch {tag} detected without a component manifest. | updates.go:895 | 检测到旧版上游补丁 {tag}，但没有组件清单。 | 已翻译 | 已翻译 |
| `upstream.adoptManifestPath` | Adoption manifest: {path} | updates.go:858 | 接管清单：{path} | 已翻译 | 已翻译 |
| `upstream.adoptMissingOriginals` | Original pre-install files are unavailable for {count} files and cannot be restored after removal: | updates.go:910 | 有 {count} 个文件的原始安装前文件不可用，移除后无法恢复： | 已翻译 | 已翻译 |
| `upstream.adoptProgress` | Adopting and uninstalling Upstream patch... | updates.go:883, updates.go:885 | 正在接管并卸载上游补丁… | 已翻译 | 已翻译 |
| `upstream.adoptRequirement` | Confirming snapshots the current patch files, writes an adopted manifest, and then uninstalls the patch through the normal uninstall path. Original pre-install files are restored only when a usable pre-install backup exists. | updates.go:930 | 确认后，面板会为当前补丁文件创建快照、写入接管清单，再通过常规卸载流程卸载补丁。只有存在可用的安装前备份时，才会恢复原始文件。 | 已翻译 | 已翻译 |
| `upstream.adoptRetry` | Retry adoption | updates.go:950 | 重试接管 | 已翻译 | 已翻译 |
| `upstream.adoptSnapshotArchive` | Current files snapshot: {path} | updates.go:855, updates.go:916 | 当前文件快照：{path} | 已翻译 | 已翻译 |
| `upstream.adoptSuccess` | Legacy Upstream patch {tag} adopted and uninstalled. | updates.go:832, updates.go:852 | 旧版上游补丁 {tag} 已接管并卸载。 | 已翻译 | 已翻译 |
| `upstream.adoptTitle` | Adopt legacy Upstream patch | updates.go:877 | 接管旧版上游补丁 | 已翻译 | 已翻译 |
| `upstream.confirmButton` | Install patch | updates.go:511 | 安装补丁 | 已翻译 | 已翻译 |
| `upstream.confirmInstall` | Install Upstream patch {tag}? | updates.go:391 | 安装上游补丁 {tag}？ | 已翻译 | 已翻译 |
| `upstream.confirmRequirement` | Close CS2 before continuing. Only cataloged Upstream patch files are replaced; your panel settings are preserved. | updates.go:500 | 继续前请关闭 CS2。只会替换目录中列出的上游补丁文件；面板设置会保留。 | 已翻译 | 已翻译 |
| `upstream.confirmResetsLocalSkins` | The Local skins feature will be turned off and the Local skin plugin hidden store removed. Skin records are kept. | updates.go:502 | 本地皮肤功能将关闭，本地皮肤插件隐藏存储区将被删除。皮肤记录会保留。 | 已翻译 | 已翻译 |
| `upstream.confirmUpdate` | Update Upstream patch to {tag}? | updates.go:389 | 将上游补丁更新至 {tag}？ | 已翻译 | 已翻译 |
| `upstream.failed` | Could not install the Upstream patch. | updates.go:410, updates.go:416, updates.go:450 | 无法安装上游补丁。 | 已翻译 | 已翻译 |
| `upstream.install` | Install {tag} | updates.go:345 | 安装 {tag} | 已翻译 | 已翻译 |
| `upstream.installRequiresBots` | Switch Game mode to Play against bots before installing or updating the Upstream patch. | i18n.go:244（extraEN 定义，源码未直接引用） | 安装或更新上游补丁前，请先将游戏模式切换到电脑玩家对战。 | 已翻译 | 已翻译 |
| `upstream.installed` | Installed Upstream patch: {tag} | updates.go:356, updates.go:360, updates.go:1001 | 已安装的上游补丁：{tag} | 已翻译 | 已翻译 |
| `upstream.noVerified` | No verified Upstream patch for this CS2 build. | updates.go:374 | 此 CS2 版本没有已验证的上游补丁。 | 已翻译 | 已翻译 |
| `upstream.notInstalled` | Installed Upstream patch: Not installed | updates.go:364, updates.go:1005 | 已安装的上游补丁：未安装 | 已翻译 | 已翻译 |
| `upstream.platform` | CS2 platform: {platform} | updates.go:384 | CS2 平台：{platform} | 已翻译 | 已翻译 |
| `upstream.progress` | Downloading and installing Upstream patch... | updates.go:515, updates.go:516 | 正在下载并安装上游补丁… | 已翻译 | 已翻译 |
| `upstream.success` | Upstream patch {tag} installed. | updates.go:471 | 上游补丁 {tag} 已安装。 | 已翻译 | 已翻译 |
| `upstream.successPreInstallFileBackup` | Upstream patch {tag} installed. Backup of {count} modified files saved to {dir}. | updates.go:465 | 上游补丁 {tag} 已安装。已将 {count} 个修改过的文件备份至 {dir}。 | 已翻译 | 已翻译 |
| `upstream.uninstall` | Uninstall patch | updates.go:1077 | 卸载补丁 | 已翻译 | 已翻译 |
| `upstream.uninstallAction` | Uninstall patch | updates.go:697 | 卸载补丁 | 已翻译 | 已翻译 |
| `upstream.uninstallBackupArchive` | Backup archive: {path} | updates.go:648, updates.go:866 | 备份归档：{path} | 已翻译 | 已翻译 |
| `upstream.uninstallBlockedDependents` | Cannot uninstall while these components require the Upstream patch: {components}. Remove them first. | main.go:841, updates.go:677, updates.go:927 | 以下组件需要上游补丁，因此无法卸载：{components}。请先移除这些组件。 | 已翻译 | 已翻译 |
| `upstream.uninstallConfirm` | Uninstall Upstream patch {tag}? | updates.go:679 | 卸载上游补丁 {tag}？ | 已翻译 | 已翻译 |
| `upstream.uninstallCs2Running` | Close Counter-Strike 2 before uninstalling the Upstream patch. | main.go:774, updates.go:543, updates.go:672, updates.go:922 | 卸载上游补丁前请关闭 Counter-Strike 2。 | 已翻译 | 已翻译 |
| `upstream.uninstallFailed` | Could not uninstall the Upstream patch. | updates.go:553, updates.go:563, updates.go:591 | 无法卸载上游补丁。 | 已翻译 | 已翻译 |
| `upstream.uninstallIncomplete` | Uninstall incomplete. Remove these residual files before retrying: {paths} | main.go:844, updates.go:638, updates.go:850 | 卸载未完成。请先移除以下残留文件，然后重试：{paths} | 已翻译 | 已翻译 |
| `upstream.uninstallManualSwitch` | Open the Overview page and switch Game mode to Online yourself. The Panel will not change the mode automatically. | main.go:796, updates.go:545, updates.go:675, updates.go:925 | 请打开「开始游戏」页面，并手动将游戏模式切换到在线模式。面板不会自动切换模式。 | 已翻译 | 已翻译 |
| `upstream.uninstallProgress` | Uninstalling Upstream patch... | updates.go:661, updates.go:662 | 正在卸载上游补丁… | 已翻译 | 已翻译 |
| `upstream.uninstallRequirement` | Close CS2 before continuing. Only files owned by the Upstream patch are removed; pre-existing originals are restored when backups exist, modified owned files are saved to the Panel backup area, and unowned files are left untouched. | updates.go:680 | 继续前请关闭 CS2。只会移除属于上游补丁的文件；存在备份时会恢复原有文件，修改过的受管文件会保存到面板备份区，非受管文件保持不动。 | 已翻译 | 已翻译 |
| `upstream.uninstallRequiresOnline` | Switch CS2 to Online mode before uninstalling the Upstream patch. | main.go:796, updates.go:545, updates.go:674, updates.go:924 | 卸载上游补丁前，请先将 CS2 切换到在线模式。 | 已翻译 | 已翻译 |
| `upstream.uninstallResetsLocalSkins` | Uninstalling also turns off the Local skins feature and removes the Local skin plugin hidden store. Skin records are kept. | updates.go:682 | 卸载也会关闭本地皮肤功能并删除本地皮肤插件隐藏存储区。皮肤记录会保留。 | 已翻译 | 已翻译 |
| `upstream.uninstallResultBackedUp` | Modified files backed up | updates.go:645, updates.go:863 | 已备份的修改文件 | 已翻译 | 已翻译 |
| `upstream.uninstallResultRemoved` | Removed files | updates.go:643, updates.go:861 | 已移除的文件 | 已翻译 | 已翻译 |
| `upstream.uninstallResultResiduals` | Residual files blocking uninstall | updates.go:642, updates.go:860 | 阻止卸载的残留文件 | 已翻译 | 已翻译 |
| `upstream.uninstallResultRestored` | Restored original files | updates.go:644, updates.go:862 | 已恢复的原始文件 | 已翻译 | 已翻译 |
| `upstream.uninstallResultSkipped` | Unowned files left untouched | updates.go:646, updates.go:864 | 未改动的非受管文件 | 已翻译 | 已翻译 |
| `upstream.uninstallRetry` | Retry uninstall | updates.go:699 | 重试卸载 | 已翻译 | 已翻译 |
| `upstream.uninstallSuccess` | Upstream patch {tag} uninstalled. | updates.go:605, updates.go:640 | 上游补丁 {tag} 已卸载。 | 已翻译 | 已翻译 |
| `upstream.uninstallTitle` | Uninstall Upstream patch | updates.go:659 | 卸载上游补丁 | 已翻译 | 已翻译 |
| `upstream.unknownInstalled` | Installed Upstream patch: Unknown | updates.go:362, updates.go:1003 | 已安装的上游补丁：未知 | 已翻译 | 已翻译 |
| `upstream.update` | Update to {tag} | updates.go:347 | 更新至 {tag} | 已翻译 | 已翻译 |
| `upstream.updateBlockedLocalSkin` | Remove the Local skin plugin before updating the Upstream patch. | i18n.go:246（extraEN 定义，源码未直接引用） | 更新上游补丁前，请先移除本地皮肤插件。 | 已翻译 | 已翻译 |
| `upstream.verified` | Verified for this CS2 build: {tag} | updates.go:376 | 已针对此 CS2 版本验证：{tag} | 已翻译 | 已翻译 |

## User-visible literals outside the translation table

The new `TestUILiteralsUseTranslation` scan flags string literals passed directly to user-visible UI calls. Current allowed literals:

| Literal | Location | Reason |
|---|---|---|
| `ⓘ` | `view.go:529` | Information icon glyph, not prose. |
| `✓` | `pages.go:257` | Selection check mark, not prose. |
| `0`, `100` | `custom_ui.go:329`, `custom_ui.go:331` | Slider endpoint values. |
| `"v"` + version | `view.go:154` | Version prefix, not prose. |

Data-driven literals that are intentionally not in the dictionary:

- `knives.go:14-34`: canonical official English knife names (`knifeNames`) kept as search aliases and test data. UI display uses the translated `knife.*` keys (official Simplified/Traditional Chinese item names from the CS2 game files).
- `data/commands.txt`: command text, team names, and weapon tokens. `commands.go` uses the header constants for section lookup; buttons copy the exact console commands verbatim. Headers are not rendered directly; rendered headings use `cmd.h.*` keys.
- `data/knives/*.png` and `data/tray.png`: image assets.
- `appName`, repository slugs, contributor names, language native names, file paths, SteamID64 values, release notes, CS2 build IDs, module/probe names, and probe details: external data or identifiers; displayed verbatim.
- `pages.go` weapon select values and command section values are data-driven command tokens.
- `pages_local_skins.go` mode value and compatibility reasons go through `mode.shortOnline`/`mode.shortBots` and `skins.reason*` keys instead of rendering raw values or English core messages in Chinese.
- `skins.preset.*` (16 keys) use verified official CS2 Chinese item names where a matching game token exists; panel-only presets use descriptive Chinese. `knife.*` (20 keys) use the official game-file names in both Chinese locales, with English canonical search aliases.

## User-facing errors

`errors.go` maps core error prefixes to diagnostic codes and categories; `main.go:errorMessage` renders `errcat.*` or specific `err.*`/`upstream.*`/`skins.*` keys. `errTextMsg` maps known English core messages to translation keys and interpolates values. Unknown internal errors show the localized `errcat.internal` text in the dialog while the diagnostics code copies the original detail. The local skins compatibility card uses `localSkinsCompatibilityReasonText`, which selects `skins.reason*` by core reason code for non-English languages. English keeps the core message with file paths for diagnostics.

| Diagnostic code | Core prefix / source | Category | UI key(s) |
|---|---|---|---|
| E1001 | `CS2 directory not set` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1002 | `bot config files not found` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1003 | `game mode unknown` | `parse` | `errcat.parse` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1004 | `mode source missing: ` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1005 | `difficulty source missing: ` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1006 | `backup/Online/gameinfo.gi still has bot search paths` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1007 | `backup/WithBots/gameinfo.gi has no bot search paths` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1008 | `gameinfo.gi did not switch to bots` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1009 | `gameinfo.gi did not switch to online` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1010 | `difficulty copy verification failed` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1011 | `steam executable not found` | `steam` | `errcat.steam` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1012 | `steam root not found` | `steam` | `errcat.steam` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1013 | `launch steam: ` | `steam` | `errcat.steam` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1015 | `c4 timer must be between 10 and 999` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1016 | `molotov multiplier must be 0 or more` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1017 | `unknown mode ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1018 | `unknown difficulty level ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1019 | `unknown aim preset ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1020 | `unknown nades preset ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1021 | `unknown bot item ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1022 | `unknown boolean rule ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1023 | `unknown knife subclass ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1024 | `invalid bind key ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1025 | `save config: ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1026 | `core.json is not a JSON object` | `parse` | `errcat.parse` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1027 | `pre-install file backup: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1028 | `invalid component manifest` | `parse` | `errcat.parse` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1029 | `component file ownership conflict` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1033 | `another component operation is already running` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1034 | `duplicate patch target` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1035 | `installed file verification failed` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1036 | `generated file verification failed` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1037 | `duplicate component target` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1038 | `component directory is not a directory` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1039 | `install parent is not a directory` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1040 | `custom difficulty baseline` | `custom_baseline` | `errcat.custom_baseline` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1041 | `custom difficulty recipe` | `custom_recipe` | `errcat.custom_recipe` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1042 | `custom difficulty generation` | `custom_generation` | `errcat.custom_generation` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1043 | `custom difficulty validation` | `custom_validation` | `errcat.custom_validation` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1044 | `custom difficulty verification` | `custom_verification` | `errcat.custom_verification` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1045 | `close Counter-Strike 2 before uninstalling the upstream patch` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1046 | `switch to Online mode before uninstalling the upstream patch` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1047 | `component is required by another installed component` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1048 | `upstream patch uninstall incomplete` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1049 | `uninstall target is not a regular file: ` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1050 | `unsafe uninstall target ` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1051 | `component backup ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1052 | `gameinfo.gi backup is not valid Online mode` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1053 | `gameinfo.gi is not valid Online mode` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1054 | `state directory not set` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1055 | `legacy upstream patch adoption requires explicit confirmation` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1056 | `legacy upstream patch installation not detected` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1057 | `upstream patch is already owned by a component manifest` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1058 | `invalid SteamID64` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1059 | `unsupported skin record store version` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1060 | `invalid skin record store` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1061 | `invalid skin record` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1062 | `skin record store read: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1063 | `skin record store parse: ` | `parse` | `errcat.parse` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1064 | `skin record store write: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1065 | `skin record store encode: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1066 | `no active skin record` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1067 | `skin inventory projection encode: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1068 | `close Counter-Strike 2 before installing the local skin plugin` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1069 | `local skin plugin payload checksum mismatch` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1070 | `local skin plugin is blocked` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1071 | `unsafe local skin plugin path` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1072 | `local skin plugin archive` | `parse` | `errcat.parse` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1073 | `local skin runtime inventory write: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1074 | `close Counter-Strike 2 before uninstalling the local skin plugin` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1075 | `local skin plugin uninstall incomplete` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1077 | `legacy skin inventory migration requires explicit confirmation` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1078 | `legacy skin inventory not detected` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1079 | `legacy skin inventory parse: ` | `parse` | `errcat.parse` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1080 | `legacy skin inventory invalid: ` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1081 | `legacy skin inventory read: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1082 | `legacy skin inventory backup: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1083 | `legacy skin inventory remove: ` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1084 | `legacy skin inventory path: ` | `path` | `errcat.path` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1086 | `install the upstream patch before switching to Bot mode` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1087 | `close Counter-Strike 2 before changing local skin plugin links` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1088 | `local skin plugin link path is occupied` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1089 | `local skin plugin link failed` | `io` | `errcat.io` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1090 | `local skin plugin uses legacy addons layout` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |
| E1091 | `local skin plugin is not installed` | `config` | `errcat.config` or mapped `err.*`/`upstream.*`/`skins.*` |

## Command descriptions

`data/commands.txt` is parsed into sections by `commands.go`. Each rendered section heading uses a translation key; each command line is copied verbatim to the clipboard through `cmd.copyButton` (`复制 {cmd}` / `Copy {cmd}`). The `cmd.currentNote` tooltip explains that buttons only copy commands.

| Command file header | Parsed constant | UI heading key |
|---|---|---|
| `GAME MODE` | `headerGameMode` | `cmd.h.gameMode` |
| `CONNECTION` | `headerConnection` | `cmd.h.connection` |
| `BOT AIM STYLE` | `headerAimStyle` | `cmd.h.aimStyle` |
| `BOT NADE THROWING` | `headerNadeThrowing` | `cmd.h.nadeThrowing` |
| `BOT MANAGEMENT` | `headerBotManagement` | `cmd.h.botManagement` |
| `ADD TEAMS` | `headerAddTeams` | `cmd.h.addTeams` |
| `COORDINATED BUY` | `headerCoordinatedBuy` | `cmd.h.coordinatedBuy` |

Quick commands use a separate `RESTART MATCH` heading in code (`cmd.h.restart`) and copy `mp_restartgame 1`.

## Keys not referenced by Go source

`bi.agentsDesc`, `bi.charmsDesc`, `bi.desc`, `bi.glovesDesc`, `bi.knivesDesc`, `bi.musicDesc`, `bi.profilesDesc`, `bi.skinsDesc`, `bi.stickersDesc`, `bi.weaponsDesc`, `common.cancel`, `nav.overview`, `pre.bindKey`, `pre.teams`, `pre.title`, `rules.title`, `set.title`, `st.allPresent`, `tb.close`, `tb.maximize`, `tb.minimize`, `updates.panel`, `updates.title`, `updates.upstream`, `updates.upstreamLatest`, `upstream.installRequiresBots`, `upstream.updateBlockedLocalSkin`

