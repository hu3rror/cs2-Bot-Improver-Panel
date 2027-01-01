# Panel UI Language Guide (Simplified Chinese)

This document defines the Chinese terminology and copy rules for the CS2 Bot Improver Panel. The complete key-by-key inventory is in `docs/i18n-inventory.md`.

## Sources and evidence

The terminology below follows these primary sources in this order:

1. `GLOSSARY.md` in this repository. It fixes product concepts: **Knife subclass**, **Knife name** (the official CS2 item name in the active UI language; the official English name remains the search alias), **Knife hotkey**, **Upstream patch**, **Panel software**, **Local skins feature**, **Local skin plugin hidden store**, **Local skin plugin links**, and **Local skins bot load preference**.
2. CS2 official Simplified Chinese UI strings extracted from the game files by `ByMykel/counter-strike-file-tracker` (`static/csgo_schinese.json`, sourced from `pak01_dir.vpk`; <https://github.com/ByMykel/counter-strike-file-tracker>, raw file <https://raw.githubusercontent.com/ByMykel/counter-strike-file-tracker/main/static/csgo_schinese.json>). Confirmed tokens include:
   - `SFUI_BotDifficulty` = `电脑玩家难度`, `SFUI_PlayMenu_WithBotsButton` = `与电脑玩家进行离线游戏`, `SFUI_BotDifficulty0` = `无电脑玩家`, `GameUI_ObservedBotCrosshair` = `观察电脑玩家时，显示我的准星`, `SFUI_scoreboard_lbl_bot` = `电脑玩家`. The token corpus uses `机器人` only for literal robot themes/stickers, not for CS2 bots.
   - `Button_Weapon_Finish` = `武器皮肤`; `Button_Sticker` = `印花`; `coupon_danielsadowski_02` = `音乐盒 | ...`; `pet_photo_booth_team_ct` = `CT探员`; `Attrib_KeychainSeed` = `挂件模板编号`; `xpshop_limited_item_variations` = `涂装变体`; its tooltip uses `图案模板与磨损程度`.
   - `SFUI_HowToPlay_GettingStartedContents` uses `CT` and `T` for the two teams.
   - `CSGO_Wearable_v_sporty_glove` = `运动手套`; `CSGO_Wearable_v_motorcycle_glove` = `摩托手套`.
   - `Attrib_KeychainRemoveTool_Charges` describes charm detachments/charges; the panel label `Charges` is rendered as `使用次数`.
   - Item names: `SFUI_WPNHUD_KnifeBayonet` = `刺刀`; `SFUI_WPNHUD_KnifeCSS` = `海豹短刀`; `SFUI_WPNHUD_KnifeKaram` = `爪子刀`; `SFUI_WPNHUD_Knife_Butterfly` = `蝴蝶刀`; `SFUI_WPNHUD_M4_SILENCER` = `M4A1消音版`; `SFUI_WPNHUD_Glock18` = `格洛克18型`; `PaintKit_cu_printstream_Tag` = `印花集`; `PaintKit_cu_medieval_dragon_awp_Tag` = `巨龙传说`; `PaintKit_cu_awp_cobra_tag` = `红线`; `PaintKit_aa_fade_Tag` = `渐变之色`; `PaintKit_am_marbleized_Tag` = `多普勒`; `PaintKit_sporty_blue_pink_tag` = `迈阿密风云`; `pet_chicken` = `宠物鸡`; `genuine` = `纯正`; `CSGO_Collectible_Pin_*_Desc` uses `收藏胸章`.
   - Traditional Chinese names use the matching official `csgo_tchinese.json` tokens from the same tracker (<https://raw.githubusercontent.com/ByMykel/counter-strike-file-tracker/main/static/csgo_tchinese.json>), for example `爪刀`, `龍之傳說`, `赤色流線`, `漸層彩虹`, `都卜勒`, `運動員手套 | 罪惡`, `寵物雞`.
3. Official Counter-Strike 2 Simplified Chinese site (<https://www.counter-strike.net/cs2?l=schinese>) and Steam page (<https://store.steampowered.com/app/730/CounterStrike_2/?l=schinese>). The site uses `反恐精英`, `游戏玩法`, `武器皮肤`, and `印花`. `游戏玩法` is valid for marketing descriptions of gameplay, but it does not describe the Customize page that contains rules, local skins, knife hotkeys, and bot items; see the source review below.
4. CounterStrikeSharp documentation: Console Commands (<https://docs.cssharp.dev/docs/features/console-commands.html>) and With Commands (<https://docs.cssharp.dev/examples/WithCommands.html>). Plugin console commands are registered by exact string and receive arguments verbatim (`[ConsoleCommand("custom_command", ...)]`, `CommandInfo`). Therefore command names, arguments, cvars, file names, and plugin/runtime identifiers stay in English in UI copy; only the surrounding prose is translated.
5. CS2 Chinese community command guides, for example the Bilibili command collection (<https://www.bilibili.com/opus/919897577226240086>). It quotes the in-game `cl_observed_bot_crosshair` description with `观察电脑玩家时`, uses `控制台`, `燃烧瓶`, and `投掷物`, and matches the official game terminology. Where community usage differs (`人机`, `丢刀`), the Panel uses the official CS2 term in formal UI and keeps the community term out of labels.

## Terminology table

| Concept / English source | Key examples | zh-CN | zh-TW | Rule |
|---|---|---|---|---|
| Bot / bots | `mode.bot`, `diff.title`, `bi.*` | 电脑玩家 | 電腦人 | Must translate. Do not use 机器人 or 人机. |
| Online mode | `mode.online`, `mode.shortOnline` | 在线模式 | 線上模式 | Must translate. Use 模式, not 對戰, unless describing the action button. |
| Play against bots | `mode.bot` | 电脑玩家对战 | 電腦人對戰 | Must translate. |
| Customize | `nav.gameplay` | 自定义 | 自訂 | Must translate. Do not leave `Customize` in Chinese UI. |
| Knife hotkey | `pre.dropKnives`, `gameplay.knives`, `pre.enabled`, `toast.dropKnivesChanged` | 刀具快捷键 / 启用刀具快捷键 / 刀具快捷键已更改 | 刀具快捷鍵 / 啟用刀具快捷鍵 / 刀具快捷鍵已更改 | Must translate. Use 刀具快捷键 as the feature label; keep 丢弃 only as an action verb in explanatory text. Do not use 刀具掉落 or 投刀. |
| Bind key / Trigger key | `pre.bindKey`, `knives.triggerKey` | 绑定按键 / 触发键 | 綁定按鍵 / 觸發鍵 | Must translate. |
| Panel / Panel software | `settings.panelRepo`, `updates.*` | 面板 / 面板软件 | 面板 / 面板軟體 | Must translate. |
| Upstream patch | `upstream.*`, `patch.title` | 上游补丁 | 上游補丁 | Must translate; do not leave "Upstream patch" in Chinese prose. |
| Patch check | `patch.title` | 上游补丁检查 | 上游補丁檢查 | Must translate. |
| Local skins / Local skins feature | `skins.title`, `skins.featureTitle` | 本地皮肤 / 本地皮肤功能 | 本機皮膚 / 本機皮膚功能 | Must translate. |
| Local skin plugin | `skins.plugin`, `skins.*` | 本地皮肤插件 | 本機皮膚外掛 | Must translate. |
| Local skin plugin hidden store | `upstream.uninstallResetsLocalSkins` | 本地皮肤插件隐藏存储区 | 本機皮膚外掛隱藏儲存區 | Must translate. |
| Bot load preference | `skins.overviewStatusStored` | 电脑玩家模式加载偏好 | 電腦人模式載入偏好 | Must translate. |
| Skin record | `skins.equipment`, `skins.save` | 皮肤记录 | 皮膚紀錄 | Must translate. |
| Equipment slot | `skins.slot` | 装备槽位 | 裝備欄位 | Must translate. |
| Preset / Custom | `skins.preset`, `diff.custom` | 预设 / 自定义 | 預設 / 自訂 | Must translate. Do not leave "Custom" in Chinese copy. |
| Weapon skins | `bi.skins` | 武器皮肤 | 武器皮膚 | Must translate. |
| Stickers | `bi.stickers` | 印花 | 印花 | Must translate. Do not use 贴纸. |
| Charms / Keychains | `bi.charms`, `skins.keychains` | 挂件 / 挂件 JSON | 掛件 / 掛件 JSON | Must translate. |
| Music kit / packs | `bi.music` | 音乐盒 | 音樂盒 | Must translate. |
| Agents | `bi.agents`, `skins.slot.agents` | 探员 | 探員 | Must translate. |
| Gloves / Knives / Graffiti / Collectible / Pet / Loadout | `bi.gloves`, `bi.knives`, `skins.slot.*` | 手套 / 刀具 / 涂鸦 / 收藏品 / 宠物 / 物品配置 | 手套 / 刀具 / 塗鴉 / 收藏品 / 寵物 / 物品配置 | Must translate. |
| StatTrak | `skins.stattrak`, `skins.stattrakLabel` | StatTrak | StatTrak | Keep official brand name. |
| Souvenir / Name tag | `skins.souvenir`, `skins.nametag` | 纪念品 / 名称标签 | 紀念品 / 名稱標籤 | Must translate. |
| Wear / Paint / Pattern template | `skins.wear`, `skins.paint`, `skins.seed` | 磨损度 / 涂装 / 图案模板 | 磨損度 / 塗裝 / 圖案模板 | Must translate; matches official item terms. |
| Item def / Item key / Charges | `skins.def`, `skins.key`, `skins.charges` | 物品定义 / 物品键 / 使用次数 | 物品定義 / 物品鍵 / 使用次數 | Must translate; add `(JSON 字段名)` only in technical notes, not in labels. |
| Hash / UID / JSON / UTF-8 / API | `skins.hash`, `skins.uid`, `skins.errorStickers` | 哈希 / UID / JSON / UTF-8 / API | 雜湊 / UID / JSON / UTF-8 / API | Technical identifiers: keep UID/JSON/UTF-8/API; translate Hash as 哈希 (zh-TW 雜湊). |
| Steam account / SteamID64 | `skins.account`, `skins.selectedAccount` | Steam 账号 / SteamID64 | Steam 帳號 / SteamID64 | Transliterate Steam; keep SteamID64 exact. |
| Verified / Unverified | `st.verified`, `st.unverified` | 已验证 / 未验证 | 已驗證 / 未驗證 | Must translate. |
| Build metadata / Probe | `patch.metadata`, `patch.probes` | 构建元数据 / 检查项 | 組建中繼資料 / 檢查項目 | Must translate. |
| CT / T | `team.ct`, `team.t` | CT / T | CT / T | Keep official team abbreviations; still routed through dictionary keys. |
| CS2 / Counter-Strike 2 / Steam / VAC / CounterStrikeSharp / mygo | product names | CS2 / Counter-Strike 2 / Steam / VAC / CounterStrikeSharp / mygo | same | Keep original. Translate the word `runtime` as 运行时 / 執行環境. |
| Console commands, cvars, file paths, code tokens | `cmd.*`, `knives.info`, `skins.*` | keep verbatim | keep verbatim | Never translate `gameinfo.gi`, `inventories.json`, `addons`, `subclass_create`, `mp_drop_knife_enable`, `bot_randomizer`, `core.json`, `FollowCS2ServerGuidelines`, `-insecure`, `bot_add`, `mp_c4timer`, etc. |
| Knife name | `knives.go`, `pages.go`, `knife.*` | official CS2 Chinese item name | official CS2 Traditional Chinese item name | Must translate using the verified game tokens; keep the English official name as canonical search alias. Do not invent unofficial names. |
| CS2 item preset names | `skins.preset.*` | official CS2 Chinese item name; panel-defined presets translated semantically | official CS2 Traditional Chinese name; panel-defined presets translated semantically | Use official game-file names where available (`AWP | 巨龙传说`, `AK-47 | 红线`, `M4A1消音版 | 印花集`, `宠物鸡`); panel-only presets (`T 步枪配置`, `涂鸦 | 默认`, `摩托手套 | 钴蓝`) use consistent descriptive Chinese. |

## Copy rules

- **One term, one translation.** Use the table above across tabs, cards, tooltips, dialogs, notices, and errors. Do not alternate between 机器人/电脑玩家, 贴纸/印花, or Custom/自定义. Use 刀具快捷键 for the feature label; use 丢弃 only as an action verb in explanatory text.
- **Button text** is a short verb phrase, 2-6 Chinese characters, no trailing punctuation: `保存皮肤记录`, `卸载插件`, `重试安装`, `关闭`, `取消`, `知道了`. Destructive buttons name the action; confirmation dialogs state the consequence in the body, not the button.
- **Labels** are noun phrases without punctuation, matching the English source but translated into the terminology table: `瞄准部位`, `触发键`, `装备槽位`, `校验和状态`. Put units in parentheses only when the source has them (`C4 倒计时（秒）`).
- **Descriptions and tooltips** use formal, neutral technical Chinese, one idea per sentence. State the condition before the action: `开启友军伤害后，电脑玩家会伤害队友。` Remove filler and marketing tone. Use `请` for an action the user must take (`请关闭 CS2 后重试。`); use direct statements for status (`未选择文件夹。`).
- **Errors** state what failed and the next action. Do not leak internal paths, stack traces, or raw English diagnostics in Chinese prose; keep diagnostic codes and technical identifiers unchanged. Use `无法…` for failed operations, `未…` for absent/not-done state, and `必须…` for validation constraints.
- **Placeholders** keep the exact `{name}` spelling and the same placeholder set as the English source. Do not translate placeholder names. Keep one space around Latin tokens where Chinese typography needs separation (`CS2 构建 ID：{buildID}`), and use ASCII punctuation inside commands, paths, and versions.
- **Punctuation**: use Chinese full-width punctuation in Chinese sentences (`，。；：？！`), the Chinese ellipsis `…` instead of `...`, and keep `game\csgo`, `addons`, and command syntax untouched.
- **English source is the source of truth for keys.** The D5 source wording review is applied: `nav.gameplay` = `Customize`, `gameplay.knives` = `Knife hotkey`, `pre.dropKnives` = `Knife hotkey`, `nav.play` = `Start`, `bi.title` = `Bot items`, `pre.aim` = `Aim target`, `pre.nades` = `Grenade preset`, `mode.online` = `Online mode`, `custom.*` expanded to `Reaction timing` / `Movement tracking` / `Aim precision`, and `skins.installedNotice` = `Local skin plugin installed.`. Key names stay stable.
- **New strings**: add the key to `extraEN` in `i18n.go` and to every `data/extra/*.json` file (non-Chinese locales may carry the English source copy until translated, matching the existing fallback convention). Add the Chinese and Traditional Chinese translations. Run `go test ./...`; `TestAllLocalesCoverAddedKeys`, `TestBaseDictionaryKeysAndPlaceholders`, `TestChineseHasNoUntranslatedKeys`, `TestChineseTerminology`, `TestSourceTranslationKeysExist`, `TestDictionaryKeysAreUniqueAndReferenced`, and `TestUILiteralsUseTranslation` guard the contract.
- **Do not put visible text directly in Go UI calls.** Use `a.T(...)`/`a.Tf(...)`. The only allowed literal UI glyphs/numbers are listed in `docs/i18n-inventory.md`; data-driven proper nouns (knife names, command tokens, preset names, release notes, paths, IDs) are documented there.

## English source and key review

Status: the D5 wording changes are applied in `i18n.go`, the base dictionary, the extra locale files, and test expectations. Dead-key cleanup is applied: 32 duplicate or unreachable keys were removed from all dictionaries, and `TestDictionaryKeysAreUniqueAndReferenced` prevents new duplicates and unreferenced keys.

| Issue | Previous source | Applied source / action | Chinese handling |
|---|---|---|---|
| Page name does not match page content | `nav.gameplay` = "Rules & knives" | "Customize"; page tabs are Rules, Local skins, Knife hotkey, Bot items | `自定义` |
| "Play" is vague for a dashboard page | `nav.play` = "Play" | "Start"; unused `nav.overview` removed | `开始游戏` |
| Bot loadout vs bot items | `bi.title` = "Bot loadout" | "Bot items"; related keys already used "Bot items" | `电脑玩家物品` |
| Aim style vs aim target | `pre.aim` = "Aim style"; `cmd.h.aimStyle` = "AIM BEHAVIOR" | `pre.aim` = "Aim target"; command heading = "BOT AIM TARGET" | `瞄准部位` |
| Grenade style/preset/nades | `pre.nades` = "Grenade style"; `err.unknownNades` = "Unknown nades preset: {value}"; `cmd.h.nadeThrowing` = "GRENADE THROWING" | "Grenade preset"; "Unknown Grenade preset: {value}"; "GRENADE PRESET" | `投掷物预设` |
| Online naming drift | `mode.online` = "Online play"; `mode.desc`/`mode.onlineReady`/`mode.noFiles` used lower-case online wording | "Online mode"; accompanying online strings aligned to Online mode | `在线模式` |
| Boosting description mismatch | `rules.boosting` = "Boosting / solid enemies" | "Boosting / solid teammates" | `踩人 / 实体队友` |
| Ambiguous single-word sliders | `custom.timing/motion/precision` = "Timing" / "Motion" / "Precision" | "Reaction timing" / "Movement tracking" / "Aim precision" | `反应时机` / `移动追踪` / `瞄准精度` |
| Jargon labels | `skins.def` = "Item def"; `skins.key` = "Item key"; `skins.charges` = "Charges" | "Item definition"; "Item key (ID)"; "Uses"; related validation errors updated | `物品定义` / `物品键` / `使用次数` |
| Duplicate key and dead keys | `upstream.installRequiresBots` duplicated in base and extra dictionaries; 31 more unreferenced keys remained | Removed 32 duplicate or unreachable keys from all dictionaries; kept 7 test-only legacy labels used by existing absence tests; inventory counts synced | Not changed (removed keys had no visible UI) |
| Feature name overlapped local skins | `pre.enabled`, `toast.dropKnivesChanged`, `gameplay.knives`, `pre.dropKnives` used "Drop Knives" | "Knife hotkey"; tab and heading describe the trigger-key feature, while explanatory copy keeps 丢弃 as the action | `刀具快捷键` |
| Technical core messages shown directly | Core messages contain English paths/details | Keep English diagnostics in English; map by reason code for localized UI (implemented for compatibility reasons) | `skins.reason*` keys |
| Item names localized | `knives.go`, `pages.go`, and 16 `skins.preset.*` keys | D4 option (b) accepted: verified official CS2 item names; English canonical alias kept for knife search | Knife names use `knife.*` keys and Chinese display; presets use verified Chinese names; panel-only presets use descriptive Chinese |
| Success toast overstates Online state | `skins.installedNotice` = "Local skin plugin installed and enabled." | "Local skin plugin installed."; status lines state enabled/stored | `本地皮肤插件已安装。` |
| Command helper copy used old page/term names | `cmd.currentNote`, `cmd.aimHint`, `cmd.nadeHint` referenced Play/aim style/grenade style/bot loadout | Updated to Start, aim target, grenade preset, and the Customize Bot items tab | Chinese already used `开始游戏` / `瞄准部位` / `投掷物预设` / `电脑玩家物品` |
| Sidebar merged into Customize | Bot items and Local skins were separate sidebar pages | Sidebar is Start, Customize, Commands, Settings; Customize tabs are Rules, Local skins, Knife hotkey, Bot items; Start keeps the `Local skin plugin` link | `自定义` / `电脑玩家物品` / `本地皮肤` / `刀具快捷键` |

## Decisions

Accepted and applied: D1 = (a), D2 = (a), D3 = (a), D4 = (b), D5 = (a). Customize uses `nav.gameplay` = `Customize` / `自定义`; its tabs are Rules, Local skins, Knife hotkey, Bot items; the old sidebar entries were removed and the Start page `Local skin plugin` link opens the Local skins tab. English source wording, locale fallback values, and test expectations are synced; dead-key cleanup is complete.

These are product/preference choices, not bugs. Defaults implemented in this change are marked (current default).

- **D1 — Chinese term for Bot:** (a) 电脑玩家 (current default; matches official CS2 Simplified Chinese UI and community command guides; longer strings need width checks); (b) 电脑人 (matches existing Traditional Chinese UI; shorter, less common in Simplified Chinese); (c) 人机 (short and common in community speech, less formal; avoid in formal error dialogs). Recommendation: (a).
- **D2 — `nav.gameplay` page name:** (a) 自定义 (current default; English source "Customize", describes a page that groups Rules, Local skins, Knife hotkey, and Bot items); (b) 游戏玩法 (literal, rejected as too vague for this page); (c) 玩法设置 (generic, may be confused with Settings). Recommendation: (a). Key name `nav.gameplay` stays stable.
- **D3 — Tone:** (a) formal neutral (current default; uses 请 for required actions, 无法/未 for states); (b) concise imperative with less politeness (for example 关闭 CS2 后重试); (c) colloquial community tone (for example 丢刀, 人机; not recommended for error/confirmation dialogs). Recommendation: (a).
- **D4 — CS2 item names (knife names and preset names):** (a) keep official English item names as proper nouns; (b) use verified official CS2 Chinese item names (accepted; knife names are now in `knife.*` keys and search still accepts the English official alias; presets use official Chinese names where a verified token exists); (c) show English with Chinese in parentheses in presets only.
- **D5 — English source meaning changes:** (a) accept the source review table above in a later change and update tests/locales together (applied; English sources, locale fallback values, and tests are synced); (b) keep all English source strings unchanged and keep only contextual Chinese translations.
