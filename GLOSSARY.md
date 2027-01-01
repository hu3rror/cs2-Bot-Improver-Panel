# CS2 Bot Improver Panel

Native desktop panel for managing CS2 Bot Improver configurations.

## Language

**Knife subclass**:
A CS2 knife model identified by its numeric `subclass_create` ID.
_Avoid_: Knife ID, knife code

**Knife name**:
The official CS2 item name of a **Knife subclass**, shown in the active UI language; the official English item name remains the canonical search alias.
_Avoid_: Unofficial knife name, skin name

**Bind key**:
The single console key bound to create the selected **Knife subclasses**.
_Avoid_: Hotkey, drop key

**Knife hotkey**:
The Customize subtab that selects **Knife subclasses**, sets the **Bind key**, and enables or disables knife dropping.
_Avoid_: Drop Knives, Skins page, knife shop

**Panel software**:
The native desktop panel built from this repository, with its own semantic version and `v*` release tags.
_Avoid_: Software body, panel version

**Upstream patch**:
The CS2 game files and addons released in `ed0ard/CS2-Bot-Improver` releases, identified by their upstream release tag.
_Avoid_: Panel patch, bot patch

**Panel software repository**:
The GitHub repository `hu3rror/cs2-Bot-Improver-Panel` that holds the **Panel software** source and releases.
_Avoid_: Project page

**Upstream patch repository**:
The GitHub repository `ed0ard/CS2-Bot-Improver` that publishes **Upstream patches**.
_Avoid_: Project page

**Patch platform**:
The CS2 installation platform an **Upstream patch** catalog entry applies to: `windows` or `linux`. The panel derives it from the CS2 module layout; entries without a platform are legacy Windows entries.
_Avoid_: OS target, game platform

**Verification catalog**:
The signed list of **Upstream patches** that maintainers verified in game for recorded CS2 builds and **Patch platforms**.
_Avoid_: Seed list, release list

**Verified Upstream patch**:
An **Upstream patch** in the **Verification catalog** whose recorded platform, CS2 metadata, and content probes match the selected CS2 installation.
_Avoid_: Compatible patch, latest patch

**Upstream patch inspection**:
The recorded check of one CS2 installation against a **Verification catalog**: the detected installed **Upstream patch**, CS2 build metadata, module check results, content probe results, and the **Verified Upstream patch** entry for the current CS2 build and **Patch platform**.
_Avoid_: Patch status, check report

**Catalog source**:
The source of the current **Verification catalog**: the embedded seed catalog, or the signed remote catalog when its signature and contents are valid. When the remote catalog fails, the **Catalog source** returns the seed catalog with the error.
_Avoid_: Catalog loader, catalog fetcher

**Locally modified patch file**:
A file that will be overwritten by an **Upstream patch** installation and whose size or SHA256 differs from the installed entry's file manifest.
_Avoid_: User-edited file, changed config

**Pre-install file backup**:
A zip archive of the **Locally modified patch files** saved before an **Upstream patch** installation overwrites them.
_Avoid_: Patch backup, user backup, config backup

**Local skin plugin hidden store**:
The `csgo/.cs2-panel-skins` directory that holds the bundled **Local skin plugin** files and its generated `inventories.json` in mirrored `addons` relative paths. It exists while the **Local skins feature** is on and remains after **Local skin plugin links** are removed in Online mode.
_Avoid_: Plugin cache, plugin backup

**Local skin plugin links**:
Filesystem links that expose the **Local skin plugin hidden store** under `csgo/addons`. The panel creates them only when the **Local skins feature** and **Local skins bot load preference** are on and the current mode is Bot.
_Avoid_: Plugin mapping, shortcut

**Local skin plugin lifecycle state**:
The state of the bundled **Local skin plugin**: `not_installed`, `stored`, `enabled`, `outdated`, or `broken`. `stored` means the **Local skin plugin hidden store** exists without **Local skin plugin links** and displays "已存储、未在 addons 启用（online 模式不加载）" in Online mode; `enabled` means the hidden store and links are active in Bot mode; `outdated` means the hidden store differs from the bundled payload; `broken` means hidden store files are missing or modified.
_Avoid_: Stale plugin, old plugin version

**Local skins feature**:
The persisted user-facing switch for local skin support (Chinese UI labels 开启/关闭, English UI label `Enable local skins`; config `local_skins_feature_enabled`, default off). It is separate from **Local skin plugin lifecycle state**. Turning the feature off turns the **Local skins bot load preference** off, removes **Local skin plugin links** and the **Local skin plugin hidden store**, and preserves skin records, **Upstream patch** files, and shared runtime; turning the feature on resets the preference to on and installs the hidden store without links in Online mode. Installing, updating, or uninstalling the **Upstream patch** also turns the feature off and removes the hidden store while preserving skin records.
_Avoid_: Plugin enabled, plugin state

**Local skins bot load preference**:
The persisted intent to link the local skin plugin in Bot mode (Chinese UI labels 启用/停用, config `local_skins_bot_load`, default on). The plugin is linked only when the feature is on, the current mode is Bot, and this preference is on, with no separate user install action. Turning the preference off removes **Local skin plugin links** and preserves the **Local skin plugin hidden store**, skin records, **Upstream patch** files, and shared runtime.
_Avoid_: Plugin enabled, enable local skin plugin

**Local skins overview**:
The read-only local skins area in the Start page Bot mode card. It shows one compact status line for the **Local skin plugin lifecycle state** and a clickable `Local skin plugin` link that opens the Customize page on its Local skins tab. It has no toggle and cannot change the **Local skins feature**, **Local skins bot load preference**, or **Local skin plugin hidden store**. It is hidden in Online mode, and abnormal states use short status labels without reason text.
_Avoid_: Play skin toggle, overview checkbox

**Mode switch**:
The Online/Bot switch that edits only `csgo/gameinfo.gi`: Online removes the Bot search paths, and Bot adds them. It blocks switching to Bot while no **Upstream patch** is installed and never installs, updates, or uninstalls the **Upstream patch**.
_Avoid_: Mode-scoped installation, mode sync

**Legacy local skin plugin layout**:
The old layout where **Local skin plugin** files live directly in `csgo/addons`. The panel does not migrate it automatically; it asks the user to turn the **Local skins feature** off and on, and switching to Online or starting with the feature off removes only legacy plugin files and turns the feature off while preserving skin records and **Upstream patch** files.
_Avoid_: Migrated plugin, old plugin install

**Legacy adoption**:
The transient compatibility flow that snapshots legacy **Upstream patch** files, writes an adopted component manifest with `LegacyAdopted=true`, and immediately uninstalls the legacy patch. The panel does not expose a persistent `adopted` lifecycle state or UI state because the adopted manifest is removed before the operation returns.
_Avoid_: Adopted patch state, migrated patch

**Runtime verification fingerprint**:
The official CounterStrikeSharp `1.0.381` release assets from `roflmuffin/CounterStrikeSharp` contain runtime SHA-256 fingerprints: Windows `counterstrikesharp-windows-1.0.381.zip` (SHA-256 `7ca708482ba22ffb71084d160ef862dd9d95fa68b066836a2b7c495e76849e32`) `counterstrikesharp.dll` = `dba4ff1ac77816873dff4a17c9f1c4fd35cf08c9df4104cd3e7c73208bc12bb8`; Linux `counterstrikesharp-linux-1.0.381.zip` (SHA-256 `87c13df341639f733790913ff788582c70cd9172ae5bcd03740db1844b4f131f`) `counterstrikesharp.so` = `0834ef4bf2f50c22b5bbe7501cc8c31d2e1893af7cc39c218f4942b6e8ee9a15`. Linux runtime verification accepts only this trusted SHA-256 fingerprint; Windows accepts the trusted SHA-256 or PE version metadata.

**Steam account**:
A Steam user identified by a 17-digit SteamID64, read from Steam's `loginusers.vdf`. Skin records, saved selection, and manual SteamID64 entry are keyed by SteamID64; account identity never depends on the display username.
_Avoid_: Steam profile, account row

**Steam display username**:
The name shown for a **Steam account**: `PersonaName` when non-empty, otherwise `AccountName`, otherwise the explicit `No username` fallback shown with the SteamID64. It is read from the current Steam login file for display only and is not persisted in `skins.json`.
_Avoid_: Login name (for PersonaName), nickname

**Hide after launch**:
The preference (Chinese UI label 启动 CS2 后隐藏到托盘, config `hide_on_launch`, default on) that hides the panel window to the system tray after CS2 launches successfully. It applies in both Online and Bot modes, does nothing while no tray icon exists, and does not change what closing the window does.
_Avoid_: Minimize on start, auto-close panel
