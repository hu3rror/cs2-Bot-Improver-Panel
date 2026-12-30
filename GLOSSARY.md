# CS2 Bot Improver Panel

Native desktop panel for managing CS2 Bot Improver configurations.

## Language

**Knife subclass**:
A CS2 knife model identified by its numeric `subclass_create` ID.
_Avoid_: Knife ID, knife code

**Knife name**:
The official CS2 English item name of a **Knife subclass**.
_Avoid_: Localized knife name, skin name

**Bind key**:
The single console key bound to create the selected **Knife subclasses**.
_Avoid_: Hotkey, drop key

**Drop Knives**:
The panel page that selects **Knife subclasses**, sets the **Bind key**, and enables or disables knife dropping.
_Avoid_: Skins page, knife shop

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

**Local skin plugin lifecycle state**:
The state of the bundled **Local skin plugin** installation: `not_installed`, `disabled`, `enabled`, `outdated`, or `broken`. `outdated` means the installed component manifest version, tag, or payload SHA256 differs from the bundled payload. Enabling an `outdated` plugin repairs and upgrades it through the normal component transaction with backups.
_Avoid_: Stale plugin, old plugin version

**Local skins feature**:
The persisted user-facing switch for local skin support (Chinese UI labels 开启/关闭, English UI label `Enable local skins`; config `local_skins_feature_enabled`, default off). It is separate from **Local skin plugin lifecycle state**. Turning the feature off turns the **Local skins bot load preference** off and uninstalls the plugin while preserving skin records, **Upstream patch** files, and shared runtime. Turning the feature on resets the **Local skins bot load preference** to on.
_Avoid_: Plugin enabled, plugin state

**Local skins bot load preference**:
The persisted intent to load the local skin plugin in Bot mode (Chinese UI labels 启用/停用, English UI label `Enable local skins in Bot mode`; config `local_skins_bot_load`, default on). The plugin is desired loaded only when the feature is on, the current mode is Bot, and this preference is on; the plugin is installed or uninstalled to match that state with no separate user install action. Turning the preference off preserves skin records, **Upstream patch** files, and shared runtime.
_Avoid_: Plugin enabled, enable local skin plugin

**Mode-scoped installation**:
The rule that the **Upstream patch** and **Local skin plugin** exist in the game directory only in Bot mode: switching to Online uninstalls them, and switching to Bot reinstalls the patch and, when the **Local skins feature** and **Local skins bot load preference** are on, the plugin. A failed install or uninstall leaves the previous mode in place.
_Avoid_: Mode sync, auto install

**Legacy adoption**:
The transient compatibility flow that snapshots legacy **Upstream patch** files, writes an adopted component manifest with `LegacyAdopted=true`, and immediately uninstalls the legacy patch. The panel does not expose a persistent `adopted` lifecycle state or UI state because the adopted manifest is removed before the operation returns.
_Avoid_: Adopted patch state, migrated patch

**Runtime verification fingerprint**:
The official CounterStrikeSharp `1.0.381` release assets from `roflmuffin/CounterStrikeSharp` contain runtime SHA-256 fingerprints: Windows `counterstrikesharp-windows-1.0.381.zip` (SHA-256 `7ca708482ba22ffb71084d160ef862dd9d95fa68b066836a2b7c495e76849e32`) `counterstrikesharp.dll` = `dba4ff1ac77816873dff4a17c9f1c4fd35cf08c9df4104cd3e7c73208bc12bb8`; Linux `counterstrikesharp-linux-1.0.381.zip` (SHA-256 `87c13df341639f733790913ff788582c70cd9172ae5bcd03740db1844b4f131f`) `counterstrikesharp.so` = `0834ef4bf2f50c22b5bbe7501cc8c31d2e1893af7cc39c218f4942b6e8ee9a15`. Linux runtime verification accepts only this trusted SHA-256 fingerprint; Windows accepts the trusted SHA-256 or PE version metadata.
