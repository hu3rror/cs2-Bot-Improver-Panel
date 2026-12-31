# Gameinfo-driven mode switch with persistent Upstream patch and linked Local skin plugin

CS2 loads only the paths listed in `csgo/gameinfo.gi`, not every folder under `csgo`. The panel therefore stops treating addons presence as a loading risk: a **Mode switch** edits only `gameinfo.gi`, an installed **Upstream patch** stays in `csgo` across Online and Bot modes, and the **Local skin plugin** lives in the hidden `csgo/.cs2-panel-skins` store and is exposed into `csgo/addons` only by **Local skin plugin links** in Bot mode.

## Decision

**Mode switch.** Switching Online removes the Bot search paths from `gameinfo.gi`; switching to Bot adds them. Switching to Bot is blocked while no Upstream patch is installed. Mode switching never installs, updates, or uninstalls the Upstream patch. While CS2 runs, the existing pending mode mechanism applies: `gameinfo.gi` changes and skin links are removed only after CS2 exits.

**Upstream patch.** Upstream patch files stay in `csgo` across modes; manifests, backups, and locks stay in the panel configuration directory. Installing and updating preserve the current Online/Bot mode. On every startup while the patch is missing, and only when a CS2 directory is configured and a Verified Upstream patch exists, the panel asks whether to install it; nothing downloads or installs in the background. An outdated patch does not block Bot mode, and its install or update action is only in the Upstream patch check window, apart from the startup prompt. The uninstall button also moves there from Preferences and still requires CS2 closed and Online mode. Installing, updating, or uninstalling the Upstream patch turns off the Local skins feature and removes the hidden store while preserving skin records.

**Local skin plugin.** Turning the feature on writes the bundled plugin into `csgo/.cs2-panel-skins` immediately, even in Online mode, without links; Windows sets the hidden attribute. The hidden store mirrors `addons` relative paths and holds the plugin files and generated `inventories.json`. Links are created only when the feature and bot load preference are on, the mode is Bot, and CS2 is closed. On Windows, directories use junctions and single files use hard links; on Linux, links are symlinks. Switching Online removes only links and keeps the hidden store; switching back to Bot recreates links without reinstalling. Turning the bot load preference off removes only links. Turning the feature off removes links and the hidden store while preserving skin records. A link failure removes partial links, lets the mode switch finish, and reports a retryable error. Online mode displays the stored-unlinked state. An outdated or broken hidden store updates only when the user clicks the update or re-enable action. The legacy layout with plugin files directly in `addons` is not migrated: the panel prompts the user to turn the feature off and on, and switching Online or starting with the feature off uninstalls only legacy plugin files and turns the feature off. When an Upstream patch operation fails, the panel turns off the Local skins feature only if the Local skin plugin is no longer installed.

## Considered Options

- Mode-scoped installation: rejected because it was based on the wrong loading assumption, forced Upstream patch reinstalls on every switch, and coupled Local skin plugin cleanup to patch removal.
- Symlinks only on Windows: rejected because symbolic links require administrator rights or Developer Mode; junction and hard link creation are chosen to avoid that requirement.
- Automatic migration of the legacy skin plugin layout: rejected to avoid moving user files silently; the panel prompts for an explicit off/on reinstall.
- Automatic Upstream patch updates on mode switch or startup: rejected because the user wants no background installation.

## Consequences

`Mode-scoped installation` is removed from `GLOSSARY.md` and replaced by **Mode switch**, **Local skin plugin hidden store**, and **Local skin plugin links**. Windows junction, hard link, and hidden attribute behavior still needs verification on a real Windows installation.
