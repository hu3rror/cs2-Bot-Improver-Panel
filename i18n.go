package main

import (
	"embed"
	"encoding/json"
	"strings"
)

type Language struct {
	Code   string
	Native string
}

var Languages = []Language{
	{"brazilian", "Brasileiro"},
	{"bulgarian", "Български"},
	{"czech", "Čeština"},
	{"danish", "Dansk"},
	{"dutch", "Nederlands"},
	{"english", "English"},
	{"finnish", "Suomi"},
	{"french", "Français"},
	{"german", "Deutsch"},
	{"greek", "Ελληνικά"},
	{"hungarian", "Magyar"},
	{"indonesian", "Indonesia"},
	{"italian", "Italiano"},
	{"japanese", "日本語"},
	{"koreana", "한국어"},
	{"latam", "Latinoamérica"},
	{"norwegian", "Norsk"},
	{"polish", "Polski"},
	{"portuguese", "Português"},
	{"schinese", "简体中文"},
	{"tchinese", "繁體中文"},
	{"romanian", "Română"},
	{"russian", "Русский"},
	{"spanish", "Español"},
	{"swedish", "Svenska"},
	{"thai", "ไทย"},
	{"turkish", "Türkçe"},
	{"ukrainian", "Українська"},
	{"vietnamese", "Tiếng Việt"},
}

//go:embed data/i18n.json
var i18nJSON []byte

//go:embed data/extra/*.json
var extraDictFiles embed.FS

var dictionaries map[string]map[string]string

var extraEN = map[string]string{
	"nav.overview":                         "Overview",
	"app.running":                          "Running",
	"app.closed":                           "Not running",
	"st.cs2":                               "CS2",
	"st.filesPresent":                      "{present}/{total} present",
	"st.patch":                             "Patch",
	"st.notInstalled":                      "Not installed",
	"st.verified":                          "Verified",
	"st.unverified":                        "Unverified",
	"st.patchLabel":                        "Patch: {state} · open check details",
	"patch.title":                          "Upstream patch check",
	"patch.unknown":                        "Unknown",
	"patch.buildID":                        "CS2 build ID: {buildID}",
	"patch.metadata":                       "Build metadata match: {result}",
	"patch.matched":                        "Matched",
	"patch.notMatched":                     "Not matched",
	"patch.probes":                         "Probes: {passed}/{total} passed",
	"patch.failed":                         "Failed checks",
	"patch.noFailed":                       "No failed checks.",
	"app.update":                           "Update v{tag}",
	"updates.title":                        "Updates",
	"updates.panel":                        "Panel software",
	"updates.upstream":                     "Upstream patch",
	"updates.upstreamLatest":               "Latest: {tag}",
	"updates.upToDate":                     "Up to date",
	"updates.open":                         "Open release page",
	"updates.check":                        "Check for updates",
	"updates.checking":                     "Checking...",
	"updates.confirmTitle":                 "Update Panel software?",
	"updates.install":                      "Install update",
	"updates.cancel":                       "Cancel",
	"updates.progress":                     "Downloading update...",
	"updates.checkFailed":                  "Could not check for Panel software updates.",
	"updates.installFailed":                "Could not install the Panel software update.",
	"updates.managed":                      "Panel updates are managed by your package manager.",
	"upstream.platform":                    "CS2 platform: {platform}",
	"platform.windows":                     "Windows",
	"platform.linux":                       "Linux",
	"common.dismiss":                       "Dismiss",
	"dir.chooseTitle":                      "Choose Counter-Strike 2 game/csgo folder",
	"dir.candidates":                       "Found more than one installation. Pick one:",
	"mode.desc":                            "Online mode keeps the normal game mode. Bot mode loads the bot addons and uses -insecure.",
	"mode.info":                            "Game info: {text}",
	"mode.separator":                       ", ",
	"mode.shortOnline":                     "Online mode",
	"mode.shortBots":                       "Bot mode",
	"mode.requiresUpstreamPatch":           "Install the Upstream patch before switching to Bot mode.",
	"mode.onlineReady":                     "Online file ready",
	"mode.botsReady":                       "bot file ready",
	"mode.steamUsers":                      "{n} Steam users",
	"mode.noFiles":                         "No Online mode or Bot mode gameinfo backup was found.",
	"diff.desc":                            "Switches the bot profile packed into overrides/botprofile.vpk.",
	"diff.active":                          "Active: {level}",
	"diff.none":                            "No active bot profile.",
	"diff.low":                             "Low",
	"diff.medium":                          "Medium",
	"diff.high":                            "High",
	"aim.head":                             "Head",
	"aim.mixed":                            "Mixed",
	"aim.body":                             "Body",
	"nades.max":                            "Max",
	"nades.more":                           "More",
	"nades.normal":                         "Normal",
	"nades.less":                           "Less",
	"nades.off":                            "Off",
	"bi.weapons":                           "Weapons",
	"bi.knives":                            "Knives",
	"bi.gloves":                            "Gloves",
	"bi.stickers":                          "Stickers",
	"bi.charms":                            "Charms",
	"bi.desc":                              "Each toggle writes a bot_randomizer line into all three bot configs. Profiles uses bh_identity_mode.",
	"rules.title":                          "Rules",
	"rules.game":                           "Game rules",
	"rules.overtime":                       "Overtime",
	"rules.friendly":                       "Friendly fire",
	"rules.boosting":                       "Boosting / solid teammates",
	"rules.bhop":                           "Bunny hopping",
	"rules.desc":                           "Written to the bot configs after the gamemode config, so these values win.",
	"rules.numbers":                        "Numbers",
	"rules.c4":                             "C4 timer",
	"rules.c4hint":                         "mp_c4timer, 10 to 999 seconds",
	"rules.molotov":                        "Molotov multiplier",
	"rules.molotovhint":                    "inferno_damage and inferno_damage_ct, 0 or more",
	"rules.reset":                          "Reset all rules",
	"settings.install":                     "Installation",
	"settings.noFolder":                    "No game/csgo folder selected.",
	"settings.choose":                      "Choose folder",
	"settings.open":                        "Open folder",
	"settings.language":                    "Language",
	"settings.appearance":                  "Appearance",
	"appearance.system":                    "System",
	"appearance.light":                     "Light",
	"appearance.dark":                      "Dark",
	"settings.about":                       "About",
	"settings.aboutText":                   "CS2 Bot Improver panel, rewritten with mygo native UI.",
	"settings.version":                     "Version {v}",
	"settings.devs":                        "Contributors",
	"settings.panelRepo":                   "Panel software repository",
	"settings.upstreamRepo":                "Upstream patch repository",
	"settings.preInstallFileBackups":       "Pre-install file backups",
	"settings.preInstallFileBackupsCount":  "Backups: {count}",
	"settings.preInstallFileBackupsLatest": "Latest backup: {name}",
	"settings.preInstallFileBackupsEmpty":  "No pre-install file backups yet.",
	"settings.preInstallFileBackupsOpen":   "Open backup folder",
	"first.title":                          "Choose your language",
	"pre.aimDesc":                          "Written as bot_aim in all three bot configs.",
	"pre.nadesDesc":                        "Written as bot_nades in all three bot configs.",
	"pre.teamsDesc":                        "Copy a ready-made bot_add block into the CS2 console.",
	"pre.copyBlock":                        "Copy block",
	"pre.enabled":                          "Drop Knives enabled",
	"pre.bindKey":                          "Bind key",
	"pre.noKnives":                         "No knives selected",
	"pre.selectedCount":                    "{n} selected",
	"pre.cancel":                           "Cancel",
	"side.label":                           "Side",
	"team.ct":                              "CT",
	"team.t":                               "T",
	"tb.maximize":                          "Maximize",
	"notice.invalidDir":                    "The configured CS2 directory is not valid.",
	"notice.cfgInconsistent":               "Bot config files are inconsistent: {fields}",
	"notice.launchOptionsFailed":           "Mode changed, but Steam launch options were not updated: {err}",
	"notice.steamRunningLaunchOptions":     "Steam is running. Launch options were updated, but Steam may overwrite them when it exits. The panel will apply them again.",
	"notice.c4Invalid":                     "C4 timer must be a whole number from 10 to 999.",
	"notice.molotovInvalid":                "Molotov damage must be a number of 0 or more.",
	"notice.chooseDirFirst":                "Choose the CS2 directory first.",
	"notice.invalidFolder":                 "That is not a valid CS2 game/csgo folder.",
	"toast.modeChanged":                    "Mode changed",
	"toast.difficultyChanged":              "Bot difficulty changed",
	"toast.aimChanged":                     "Aim preset changed",
	"toast.nadesChanged":                   "Grenade preset changed",
	"toast.botItemsChanged":                "Bot items changed",
	"toast.rulesChanged":                   "Rules changed",
	"toast.dropKnivesChanged":              "Drop Knives changed",
	"toast.rulesReset":                     "Rules reset",
	"toast.folderSet":                      "CS2 folder set",
	"toast.launchingBot":                   "Launching CS2 in bot mode",
	"toast.launching":                      "Launching CS2",
	"err.dirNotSet":                        "CS2 directory is not set.",
	"err.cfgMissing":                       "Bot config files were not found.",
	"err.modeUnknown":                      "The current game mode is unknown.",
	"err.modeSourceMissing":                "Mode source is missing: {err}",
	"err.difficultyMissing":                "Difficulty source is missing: {err}",
	"err.onlineHasBots":                    "backup/Online/gameinfo.gi still has bot search paths.",
	"err.botsNoPaths":                      "backup/WithBots/gameinfo.gi has no bot search paths.",
	"err.modeSwitchBots":                   "gameinfo.gi did not switch to bots.",
	"err.modeSwitchOnline":                 "gameinfo.gi did not switch to online.",
	"err.invalidBind":                      "Invalid bind key: {value}",
	"err.c4Range":                          "C4 timer must be between 10 and 999.",
	"err.molotovRange":                     "Molotov multiplier must be 0 or more.",
	"err.unknownMode":                      "Unknown mode: {value}",
	"err.unknownDifficulty":                "Unknown difficulty: {value}",
	"err.unknownAim":                       "Unknown aim preset: {value}",
	"err.unknownNades":                     "Unknown Grenade preset: {value}",
	"err.unknownBotItem":                   "Unknown bot item: {value}",
	"err.unknownRule":                      "Unknown rule: {value}",
	"err.unknownKnife":                     "Unknown knife: {value}",
	"err.diffVerify":                       "Difficulty copy verification failed.",
	"err.steamNotFound":                    "Steam executable was not found.",
	"err.steamRootNotFound":                "Steam root was not found.",
	"err.launchSteam":                      "Could not launch Steam: {err}",
	"err.updateLaunchOptions":              "Could not update Steam launch options: {err}",
	"tray.show":                            "Show panel",
	"upstream.installed":                   "Installed Upstream patch: {tag}",
	"upstream.notInstalled":                "Installed Upstream patch: Not installed",
	"upstream.unknownInstalled":            "Installed Upstream patch: Unknown",
	"upstream.verified":                    "Verified for this CS2 build: {tag}",
	"upstream.noVerified":                  "No verified Upstream patch for this CS2 build.",
	"upstream.install":                     "Install {tag}",
	"upstream.update":                      "Update to {tag}",
	"upstream.confirmInstall":              "Install Upstream patch {tag}?",
	"upstream.confirmUpdate":               "Update Upstream patch to {tag}?",
	"upstream.confirmRequirement":          "Close CS2 before continuing. Only cataloged Upstream patch files are replaced; your panel settings are preserved.",
	"upstream.confirmResetsLocalSkins":     "The Local skins feature will be turned off and the Local skin plugin hidden store removed. Skin records are kept.",
	"upstream.uninstallResetsLocalSkins":   "Uninstalling also turns off the Local skins feature and removes the Local skin plugin hidden store. Skin records are kept.",
	"upstream.confirmButton":               "Install patch",
	"upstream.progress":                    "Downloading and installing Upstream patch...",
	"upstream.success":                     "Upstream patch {tag} installed.",
	"upstream.successPreInstallFileBackup": "Upstream patch {tag} installed. Backup of {count} modified files saved to {dir}.",
	"upstream.failed":                      "Could not install the Upstream patch.",
	"upstream.uninstall":                   "Uninstall patch",
	"upstream.uninstallTitle":              "Uninstall Upstream patch",
	"upstream.uninstallConfirm":            "Uninstall Upstream patch {tag}?",
	"upstream.uninstallRequirement":        "Close CS2 before continuing. Only files owned by the Upstream patch are removed; pre-existing originals are restored when backups exist, modified owned files are saved to the Panel backup area, and unowned files are left untouched.",
	"upstream.uninstallAction":             "Uninstall patch",
	"upstream.uninstallRetry":              "Retry uninstall",
	"upstream.uninstallProgress":           "Uninstalling Upstream patch...",
	"upstream.uninstallCs2Running":         "Close Counter-Strike 2 before uninstalling the Upstream patch.",
	"upstream.uninstallRequiresOnline":     "Switch CS2 to Online mode before uninstalling the Upstream patch.",
	"upstream.uninstallManualSwitch":       "Open the Overview page and switch Game mode to Online yourself. The Panel will not change the mode automatically.",
	"upstream.installRequiresBots":         "Switch Game mode to Play against bots before installing or updating the Upstream patch.",
	"upstream.uninstallBlockedDependents":  "Cannot uninstall while these components require the Upstream patch: {components}. Remove them first.",
	"upstream.updateBlockedLocalSkin":      "Remove the Local skin plugin before updating the Upstream patch.",
	"upstream.uninstallSuccess":            "Upstream patch {tag} uninstalled.",
	"upstream.uninstallIncomplete":         "Uninstall incomplete. Remove these residual files before retrying: {paths}",
	"upstream.uninstallFailed":             "Could not uninstall the Upstream patch.",
	"upstream.uninstallBackupArchive":      "Backup archive: {path}",
	"upstream.uninstallResultRemoved":      "Removed files",
	"upstream.uninstallResultRestored":     "Restored original files",
	"upstream.uninstallResultBackedUp":     "Modified files backed up",
	"upstream.uninstallResultSkipped":      "Unowned files left untouched",
	"upstream.uninstallResultResiduals":    "Residual files blocking uninstall",
	"upstream.adopt":                       "Adopt legacy install",
	"upstream.adoptTitle":                  "Adopt legacy Upstream patch",
	"upstream.adoptConfirm":                "Adopt legacy Upstream patch {tag}?",
	"upstream.adoptRequirement":            "Confirming snapshots the current patch files, writes an adopted manifest, and then uninstalls the patch through the normal uninstall path. Original pre-install files are restored only when a usable pre-install backup exists.",
	"upstream.adoptAction":                 "Adopt and uninstall",
	"upstream.adoptRetry":                  "Retry adoption",
	"upstream.adoptProgress":               "Adopting and uninstalling Upstream patch...",
	"upstream.adoptSuccess":                "Legacy Upstream patch {tag} adopted and uninstalled.",
	"upstream.adoptFailed":                 "Could not adopt the legacy Upstream patch.",
	"upstream.adoptSnapshotArchive":        "Current files snapshot: {path}",
	"upstream.adoptManifestPath":           "Adoption manifest: {path}",
	"upstream.adoptFilesTitle":             "Installed patch files",
	"upstream.adoptFileMatching":           "Matching",
	"upstream.adoptFileModified":           "Modified",
	"upstream.adoptFileMissing":            "Missing",
	"upstream.adoptFileLine":               "{state}: {path}",
	"upstream.adoptMissingOriginals":       "Original pre-install files are unavailable for {count} files and cannot be restored after removal:",
	"upstream.adoptLegacyDetected":         "Legacy Upstream patch {tag} detected without a component manifest.",
	"upstream.adoptCancelHint":             "Cancel to leave all files unchanged.",
	"upstream.adoptBackup":                 "Back up current files",
	"upstream.adoptBackupProgress":         "Backing up current patch files...",
	"diff.custom":                          "Custom",
	"custom.rangeLabel":                    "Baseline range",
	"custom.rangeLowMedium":                "Low–Medium",
	"custom.rangeMediumHigh":               "Medium–High",
	"custom.scale":                         "Slider 0 = {lower} difficulty, 100 = {upper} difficulty; further right is closer to {upper}.",
	"custom.rangeUnavailable":              "This baseline range is unavailable. Install the required built-in profiles first.",
	"custom.unavailable":                   "Custom difficulty requires installed Low/Medium or Medium/High profiles.",
	"custom.timing":                        "Reaction timing",
	"custom.motion":                        "Movement tracking",
	"custom.precision":                     "Aim precision",
	"custom.timingInfo":                    "Controls reaction time, attack delay, and target acquisition speed. Lower values react and acquire more slowly; higher values react and acquire faster. Lower it if bots react too quickly, or raise it if they feel sluggish.",
	"custom.motionInfo":                    "Controls turn acceleration, tracking speed, look-around range, and dodge movement. Lower values move and track more slowly; higher values turn and track faster. Lower it if bots feel too agile, or raise it if tracking feels slow.",
	"custom.precisionInfo":                 "Controls aim acquisition and ready-angle tolerances. Lower values allow wider aim error; higher values tighten tolerances and aim more precisely. Lower it if bots aim too accurately, or raise it if they miss too often.",
	"custom.applied":                       "Applied Custom settings: {range}",
	"custom.currentActive":                 "Currently active: {level}",
	"custom.unsaved":                       "Unsaved changes",
	"custom.reset":                         "Reset",
	"custom.apply":                         "Apply",
	"custom.pending":                       "Custom profile applied. Restart CS2 to activate it.",
	"custom.appliedToast":                  "Custom profile applied for {range}.",
	"custom.guardTitle":                    "Unsaved Custom changes",
	"custom.guardBody":                     "Your Custom settings have unsaved changes. Keep editing or discard them before switching.",
	"custom.discard":                       "Discard changes",
	"custom.keepEditing":                   "Keep editing",
	"custom.context.update":                "The update kept or restored a usable difficulty.",
	"custom.outcome.last_good":             "The previous working Custom profile was restored.",
	"custom.outcome.medium":                "The Medium profile was restored.",
	"custom.outcome.unchanged":             "The active difficulty was left unchanged.",
	"errcat.custom_baseline":               "Custom difficulty baseline is unavailable.",
	"errcat.custom_recipe":                 "Custom settings are invalid.",
	"errcat.custom_generation":             "Could not generate the Custom profile.",
	"errcat.custom_validation":             "Generated Custom profile failed validation.",
	"errcat.custom_verification":           "Custom profile verification failed.",
	"tray.quit":                            "Quit",
	"skins.saveFailed":                     "Could not save the skin record.",
	"skins.featureTitle":                   "Local skins feature",
	"skins.featureEnable":                  "Enable local skins",
	"skins.featureOn":                      "Feature on",
	"skins.featureOff":                     "Feature off",
	"skins.featureInfo":                    "Turn on Local skins before installing the local skin plugin. Skin records remain editable.",
	"knives.info":                          "Choose knives and a trigger key. Press it in game to drop them. Changes save immediately to the panel and all three bot configs. Binds use subclass_create and write mp_drop_knife_enable.",
	"skins.closeCs2Hint":                   "Close Counter-Strike 2 to change local skin loading.",
	"skins.installNow":                     "Install now",
	"skins.retryInstall":                   "Retry install",
	"skins.overviewStatusEnabled":          "Local skin plugin: Enabled",
	"skins.overviewStatusUpdating":         "Local skin plugin: Updating...",
	"skins.overviewStatusFeatureOff":       "Local skin plugin: Feature off",
	"skins.overviewStatusNotInstalled":     "Local skin plugin: Not installed",
	"skins.overviewStatusBroken":           "Local skin plugin: Broken",
	"skins.overviewStatusOutdated":         "Local skin plugin: Outdated",
	"skins.overviewStatusLegacyLayout":     "Local skin plugin: Old addons layout",
	"skins.overviewStatusStored":           "Local skin plugin: Stored · Bot load off",
	"skins.overviewStatusStoredOnly":       "Local skin plugin: Stored",
	"skins.overviewCs2Short":               "CS2 running",
	"skins.manageLocalSkins":               "Manage local skins",
	"skins.uninstallFeatureAction":         "Disabling the Local skins feature will also uninstall the local skin plugin and turn off the Bot load preference. Skin records, the Upstream patch, shared runtime, and unowned files are preserved.",
	"skins.uninstallPreferenceAction":      "Turning off the Bot load preference will uninstall the local skin plugin while keeping the Local skins feature enabled. Skin records, the Upstream patch, shared runtime, and unowned files are preserved.",
	"skins.installing":                     "Installing local skin plugin...",
	"skins.installedNotice":                "Local skin plugin installed.",
	"skins.planATitle":                     "Switch to Bot mode",
	"skins.planABody":                      "The local skin plugin only works in Bot mode. Switch this profile to Bot mode before enabling it. No changes were made.",
	"skins.errorCs2Running":                "Close Counter-Strike 2 before installing the local skin plugin.",
	"skins.errorChecksum":                  "The bundled local skin plugin payload checksum is invalid.",
	"skins.errorBlocked":                   "Local skin plugin requirements are not met. Check the Upstream patch, CounterStrikeSharp runtime, CS2 build, and plugin probes.",
	"skins.vacNotice":                      "Third-party local skin plugins and counter-strike inventory tools can be detected by VAC or game servers. Validate every plugin and inventory source manually before use in Counter-Strike 2; this panel cannot guarantee account safety.",
	"skins.errorLegacyInventories":         "Legacy relative inventories.json files exist. The Upstream plugin prefers them over the Panel runtime inventory. Migrate or remove those files before enabling Local skins.",
	"skins.pluginBrokenDetail":             "Installed Local skin plugin files are missing or modified: {paths}. Repair or reinstall the Local skin plugin.",
	"skins.pluginBroken":                   "Installed Local skin plugin files are missing or modified. Repair or reinstall the Local skin plugin.",
	"skins.pluginOutdatedDetail":           "The installed Local skin plugin is outdated. Enable it to update to the bundled version.",
	"skins.errorLocked":                    "Another component operation is already running. Wait for it to finish.",
	"skins.errorInstallFailed":             "Could not install the local skin plugin.",
	"skins.uninstall":                      "Uninstall",
	"skins.uninstallTitle":                 "Uninstall local skin plugin",
	"skins.uninstallConfirm":               "Uninstall the local skin plugin?",
	"skins.uninstallRequirement":           "Close CS2 before continuing. Only plugin-owned files, the dedicated config, generated runtime inventory, and empty created directories are removed. Skin records, the Upstream patch, shared runtime, and unowned files are preserved.",
	"skins.uninstallAction":                "Uninstall plugin",
	"skins.uninstallRetry":                 "Retry uninstall",
	"skins.uninstallProgress":              "Uninstalling local skin plugin...",
	"skins.uninstallCs2Running":            "Close Counter-Strike 2 before uninstalling the local skin plugin.",
	"skins.uninstallSuccess":               "Local skin plugin uninstalled.",
	"skins.uninstallIncomplete":            "Uninstall incomplete. Remove these residual files before retrying: {paths}",
	"skins.uninstallFailed":                "Could not uninstall the local skin plugin.",
	"skins.uninstalledNotice":              "Local skin plugin uninstalled.",
	"skins.legacyTitle":                    "Legacy inventory file found",
	"skins.legacyBody":                     "An old relative inventories.json was found in the game directory. Back it up, import its valid records, and remove it from the game directory only after you confirm.",
	"skins.legacyFiles":                    "Detected files",
	"skins.legacyAction":                   "Migrate legacy inventories",
	"skins.legacyDialogTitle":              "Migrate legacy inventories?",
	"skins.legacyConfirm":                  "The Panel backs up these files before changing anything, validates every record, saves records to the Panel skin store, and removes the legacy files from the game directory. Cancel leaves the files unchanged.",
	"skins.legacyConfirmAction":            "Back up, import, and remove",
	"skins.legacyProgress":                 "Migrating legacy inventories...",
	"skins.legacySuccess":                  "Legacy inventories imported.",
	"skins.legacyResultImported":           "Imported SteamID64 records",
	"skins.legacyResultRemoved":            "Removed from game directory",
	"skins.legacyResultBackedUp":           "Backups",
	"skins.legacyErrorParse":               "The legacy inventories file could not be parsed. The original file and its backup were kept. Fix the file and try again.",
	"skins.legacyErrorInvalid":             "The legacy inventories file contains invalid records. The original file and its backup were kept. Fix the records and try again.",
	"skins.legacyErrorRead":                "The legacy inventories file could not be read. The original file and its backup were kept.",
	"skins.legacyErrorBackup":              "Could not back up the legacy inventories file. Nothing was changed.",
	"skins.legacyErrorRemove":              "The legacy inventories file records were imported, but the game-directory file could not be removed. The backup was kept.",
	"skins.legacyErrorFailed":              "Could not migrate the legacy inventories file. The original file and its backup were kept.",
	"skins.needAccount":                    "Select a SteamID64 first.",
	"skins.invalidRecord":                  "Invalid skin record.",
	"skins.errorStatTrak":                  "StatTrak must be -1 or more.",
	"skins.errorSeed":                      "Seed must be 0 to 1000.",
	"skins.errorWear":                      "Wear must be between 0 and 1.",
	"skins.errorPaint":                     "Paint must be 0 to 1000000.",
	"skins.errorDef":                       "Item definition must be 1 to 65535.",
	"skins.restartRequired":                "Restart CS2 to apply the saved skins.",
	"skins.saved":                          "Skin record saved.",
	"skins.save":                           "Save skin record",
	"skins.stattrak":                       "StatTrak",
	"skins.nametag":                        "Name tag",
	"skins.seed":                           "Seed",
	"skins.wear":                           "Wear",
	"skins.paint":                          "Paint",
	"skins.def":                            "Item definition",
	"skins.knife":                          "Knife record",
	"skins.mostRecentChanged":              "The most recent Steam account is {recent}, but {selected} is selected. Selection was not changed.",
	"skins.invalidSteamID":                 "Enter a valid 17-digit SteamID64.",
	"skins.useManual":                      "Use SteamID64",
	"skins.manualHint":                     "17-digit SteamID64",
	"skins.manualLabel":                    "Manual SteamID64",
	"skins.select":                         "Select",
	"skins.mostRecent":                     "Most recent",
	"skins.chooseAccount":                  "Choose a Steam account or enter a SteamID64.",
	"skins.noAccount":                      "No SteamID64 selected",
	"skins.selectedAccount":                "Selected SteamID64: {id}",
	"skins.account":                        "Steam account",
	"skins.mode":                           "Game mode",
	"skins.defaultDisabled":                "Default disabled",
	"skins.checksumMismatch":               "Mismatch",
	"skins.checksumVerified":               "Verified",
	"skins.checksumStatus":                 "Checksum status",
	"skins.payloadVersion":                 "Payload version",
	"skins.statusBroken":                   "Broken",
	"skins.statusOutdated":                 "Outdated",
	"skins.statusEnabled":                  "Enabled",
	"skins.statusStored":                   "Stored, not enabled in addons (not loaded in Online mode)",
	"skins.statusDisabled":                 "Disabled",
	"skins.statusNotInstalled":             "Not installed",
	"skins.linkCs2Running":                 "Close Counter-Strike 2 before changing local skin plugin links.",
	"skins.linkConflict":                   "A file or folder blocks the Local skin plugin link path. Remove it and retry.",
	"skins.linkFailed":                     "Could not change the Local skin plugin links. Close CS2 and retry.",
	"skins.legacyLayoutTitle":              "Old Local skin plugin layout detected",
	"skins.legacyLayoutBody":               "The Local skin plugin is installed directly in addons. Turn Enable local skins off, then on again to reinstall it in .cs2-panel-skins. The Panel does not move the old files automatically.",
	"skins.updatePlugin":                   "Update plugin",
	"skins.status":                         "Status",
	"skins.compatibility":                  "Compatibility",
	"skins.compatibilityCompatible":        "Compatible",
	"skins.compatibilityBlocked":           "Blocked",
	"skins.upstreamDependency":             "Upstream patch",
	"skins.runtimeDependency":              "CounterStrikeSharp runtime",
	"skins.dependencyInstalled":            "Installed",
	"skins.dependencyMissing":              "Missing",
	"skins.runtimeApiCompatibility":        "Runtime API compatibility",
	"skins.reasonMissingUpstreamPatch":     "Install the verified Upstream patch before enabling Local skins.",
	"skins.reasonMissingRuntime":           "The Upstream CounterStrikeSharp runtime is missing. Reinstall or repair the Upstream patch.",
	"skins.reasonPlatformMismatch":         "The installed components target another platform. Reinstall them for the detected CS2 platform.",
	"skins.reasonBuildMismatch":            "This CS2 build is not supported by the bundled Local skins plugin. Use the supported build or update the plugin.",
	"skins.reasonProbeFailure":             "Plugin signature probes failed. Reinstall the verified Upstream patch or update the plugin.",
	"skins.reasonDescriptorUnavailable":    "The bundled Local skins compatibility descriptor could not be loaded. Reinstall the Panel.",
	"skins.reasonRuntimeIncompatible":      "The Upstream CounterStrikeSharp runtime failed verification. Install the verified Upstream patch before enabling Local skins.",
	"skins.reasonPluginStateInvalid":       "The installed Local skin plugin state could not be read. Reinstall the plugin.",
	"skins.plugin":                         "Local skin plugin",
	"skins.title":                          "Local skins",
	"skins.equipment":                      "Equipment record",
	"skins.slot":                           "Equipment slot",
	"skins.slot.agents":                    "Agents",
	"skins.slot.collectible":               "Collectible",
	"skins.slot.ctWeapons":                 "CT weapons",
	"skins.slot.gloves":                    "Gloves",
	"skins.slot.graffiti":                  "Graffiti",
	"skins.slot.knives":                    "Knives",
	"skins.slot.loadout":                   "Loadout",
	"skins.slot.musicKit":                  "Music kit",
	"skins.slot.pet":                       "Pet",
	"skins.slot.tWeapons":                  "T weapons",
	"skins.preset":                         "Preset",
	"skins.presetCustom":                   "Custom",
	"skins.key":                            "Item key (ID)",
	"skins.team":                           "Team",
	"skins.style":                          "Style",
	"skins.tint":                           "Tint",
	"skins.charges":                        "Uses",
	"skins.musicId":                        "Music ID",
	"skins.petId":                          "Pet ID",
	"skins.uid":                            "UID",
	"skins.upgradeLevel":                   "Upgrade level",
	"skins.souvenir":                       "Souvenir",
	"skins.hash":                           "Hash",
	"skins.stickers":                       "Stickers JSON",
	"skins.keychains":                      "Keychains JSON",
	"skins.errorNametag":                   "Name tag must be valid UTF-8 and at most 64 characters.",
	"skins.errorStyle":                     "Style must be 0 or more.",
	"skins.errorTint":                      "Tint must be 0 or more.",
	"skins.errorCharges":                   "Uses must be 0 or more.",
	"skins.errorMusicID":                   "Music ID must be 0 or more.",
	"skins.errorPetID":                     "Pet ID must be 1 or more.",
	"skins.errorUID":                       "UID must be 0 or more.",
	"skins.errorUpgradeLevel":              "Upgrade level must be 0 or more.",
	"skins.errorSouvenir":                  "Souvenir must be true or false.",
	"skins.errorStickers":                  "Stickers must be valid JSON.",
	"skins.errorKeychains":                 "Keychains must be valid JSON.",
	"skins.errorKey":                       "Item key (ID) must be a valid positive number.",
	"skins.preset.agents-sas":              "SAS Agent",
	"skins.preset.agents-phoenix":          "Phoenix Connexion Agent",
	"skins.preset.collectible-pin":         "Genuine Collectible Pin",
	"skins.preset.ct-m4a1s-printstream":    "M4A1-S | Printstream",
	"skins.preset.ct-awp-dragon-lore":      "AWP | Dragon Lore",
	"skins.preset.gloves-sport-vice":       "Sport Gloves | Vice",
	"skins.preset.gloves-moto-cobalt":      "Moto Gloves | Cobalt",
	"skins.preset.graffiti-spray":          "Spray | Default",
	"skins.preset.knife-karambit-doppler":  "Karambit | Doppler",
	"skins.preset.knife-butterfly-fade":    "Butterfly Knife | Fade",
	"skins.preset.loadout-t-rifle":         "T Rifle Loadout",
	"skins.preset.loadout-ct-rifle":        "CT Rifle Loadout",
	"skins.preset.music-kit":               "Music Kit",
	"skins.preset.pet-chicken":             "Pet | Chicken",
	"skins.preset.t-ak47-redline":          "AK-47 | Redline",
	"skins.preset.t-glock-fade":            "Glock-18 | Fade",
	"knife.500":                            "Bayonet",
	"knife.503":                            "Classic Knife",
	"knife.505":                            "Flip Knife",
	"knife.506":                            "Gut Knife",
	"knife.507":                            "Karambit",
	"knife.508":                            "M9 Bayonet",
	"knife.509":                            "Huntsman Knife",
	"knife.512":                            "Falchion Knife",
	"knife.514":                            "Bowie Knife",
	"knife.515":                            "Butterfly Knife",
	"knife.516":                            "Shadow Daggers",
	"knife.517":                            "Paracord Knife",
	"knife.518":                            "Survival Knife",
	"knife.519":                            "Ursus Knife",
	"knife.520":                            "Navaja Knife",
	"knife.521":                            "Nomad Knife",
	"knife.522":                            "Stiletto Knife",
	"knife.523":                            "Talon Knife",
	"knife.525":                            "Skeleton Knife",
	"knife.526":                            "Kukri Knife",
}

func init() {
	if err := json.Unmarshal(i18nJSON, &dictionaries); err != nil {
		dictionaries = map[string]map[string]string{}
	}
	en := dictionaries["english"]
	if en == nil {
		en = map[string]string{}
		dictionaries["english"] = en
	}
	for k, v := range extraEN {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
	for _, lang := range Languages {
		d := dictionaries[lang.Code]
		if d == nil {
			d = map[string]string{}
			dictionaries[lang.Code] = d
		}
		if lang.Code == "english" {
			continue
		}
		b, err := extraDictFiles.ReadFile("data/extra/" + lang.Code + ".json")
		if err != nil {
			continue
		}
		var extra map[string]string
		if json.Unmarshal(b, &extra) != nil {
			continue
		}
		for k, v := range extra {
			if _, ok := d[k]; !ok {
				d[k] = v
			}
		}
	}
}
func translate(lang, key string) string {
	if d := dictionaries[lang]; d != nil {
		if v, ok := d[key]; ok && v != "" {
			return v
		}
	}
	if v, ok := dictionaries["english"][key]; ok {
		return v
	}
	return key
}

func fill(text string, params map[string]string) string {
	for k, v := range params {
		text = strings.ReplaceAll(text, "{"+k+"}", v)
	}
	return text
}

func (a *App) T(key string) string {
	return translate(a.language.Get(), key)
}

func (a *App) Tf(key string, params map[string]string) string {
	return fill(a.T(key), params)
}

func languageCodes() []string {
	out := make([]string, len(Languages))
	for i, l := range Languages {
		out[i] = l.Code
	}
	return out
}

func languageNative(code string) string {
	for _, l := range Languages {
		if l.Code == code {
			return l.Native
		}
	}
	return code
}

func languageNames() []string {
	out := make([]string, len(Languages))
	for i, l := range Languages {
		out[i] = l.Native
	}
	return out
}

func languageCode(native string) string {
	for _, l := range Languages {
		if l.Native == native {
			return l.Code
		}
	}
	return "english"
}
