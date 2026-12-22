package core

import (
	"os"
	"path/filepath"
)

type FilesReport struct {
	OK        bool     `json:"ok"`
	Total     int      `json:"total"`
	Present   int      `json:"present"`
	Missing   []string `json:"missing"`
	Misplaced []string `json:"misplaced"`
}

var ExpectedFiles = []string{
	"addons/BotController/bin/win64/BotController.dll",
	"addons/BotHider/bin/win64/BotHider.dll",
	"addons/BotVision/bin/win64/BotVision.dll",
	"addons/counterstrikesharp/plugins/BotAI/BotAI.dll",
	"addons/counterstrikesharp/plugins/BotAimImprover/BotAimImprover.dll",
	"addons/counterstrikesharp/plugins/BotBuy/BotBuy.dll",
	"addons/counterstrikesharp/plugins/BotControllerImpl/BotControllerImpl.dll",
	"addons/counterstrikesharp/plugins/BotHiderImpl/BotHiderImpl.dll",
	"addons/counterstrikesharp/plugins/BotRandomizer/BotRandomizer.dll",
	"addons/counterstrikesharp/plugins/BotState/BotState.dll",
	"addons/counterstrikesharp/plugins/NadeSystem/NadeSystem.dll",
	"addons/counterstrikesharp/plugins/RoundDamageRecap/RoundDamageRecap.dll",
	"addons/counterstrikesharp/shared/0Harmony/0Harmony.dll",
	"addons/counterstrikesharp/shared/BotControllerApi/BotControllerApi.dll",
	"addons/counterstrikesharp/shared/BotHiderApi/BotHiderApi.dll",
	"addons/metamod/BotController.vdf",
	"addons/metamod/BotHider.vdf",
	"addons/metamod/BotVision.vdf",
	"backup/Online/gameinfo.gi",
	"backup/WithBots/gameinfo.gi",
	"cfg/bot_buy.cfg",
	"cfg/gamemode_armsrace.cfg",
	"cfg/gamemode_casual.cfg",
	"cfg/gamemode_competitive.cfg",
	"cfg/gamemode_competitive2v2.cfg",
	"cfg/gamemode_competitive2v2_offline.cfg",
	"cfg/gamemode_competitive_offline.cfg",
	"cfg/gamemode_custom.cfg",
	"cfg/gamemode_deathmatch.cfg",
	"cfg/gamemode_dm_freeforall.cfg",
	"cfg/gamemode_retakecasual.cfg",
	"cfg/gamemode_rush.cfg",
	"cfg/gamemode_rush_offline.cfg",
	"cfg/gamemode_teamdeathmatch.cfg",
	"cfg/gamemode_workshop.cfg",
	"cfg/my_bot_ffa_config.cfg",
	"cfg/my_bot_normal_config.cfg",
	"cfg/my_bot_rush_config.cfg",
	"gameinfo.gi",
	"overrides/High/botprofile.vpk",
	"overrides/Low/botprofile.vpk",
	"overrides/Medium/botprofile.vpk",
	"overrides/botprofile.vpk",
}

func ValidateFiles(csgo string) FilesReport {
	r := FilesReport{Total: len(ExpectedFiles)}
	if !IsCSGO(csgo) {
		r.Missing = append([]string{}, ExpectedFiles...)
		return r
	}
	for _, rel := range ExpectedFiles {
		if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(rel))); err == nil {
			r.Present++
			continue
		}
		if _, err := os.Stat(filepath.Join(csgo, "..", filepath.FromSlash(rel))); err == nil {
			r.Misplaced = append(r.Misplaced, rel)
			continue
		}
		r.Missing = append(r.Missing, rel)
	}
	r.OK = len(r.Missing) == 0 && len(r.Misplaced) == 0
	return r
}
