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

**Verification catalog**:
**Patch platform**:
The CS2 installation platform an **Upstream patch** catalog entry applies to: `windows` or `linux`. The panel derives it from the CS2 module layout; entries without a platform are legacy Windows entries.
_Avoid_: OS target, game platform

**Verification catalog**:
The signed list of **Upstream patches** that maintainers verified in game for recorded CS2 builds and **Patch platforms**.
_Avoid_: Seed list, release list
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
