package core

type PanelState struct {
	Mode         ModeInfo
	Difficulty   DifficultyInfo
	Presets      PresetsState
	BotItems     BotItemsState
	Rules        RulesState
	DropKnives   DropKnivesState
	Inconsistent []string
}

func ReadPanelState(csgo, desired string) PanelState {
	running := CS2Running()
	copies, cfgErr := loadCfgs(csgo)
	present := CfgPresent(csgo)
	state := PanelState{
		Mode:       readMode(csgo, desired, running),
		Difficulty: readDifficulty(csgo, running),
		Presets:    presetsState(running, present, copies, cfgErr),
		BotItems:   botItemsState(csgo, running, present, copies, cfgErr),
		Rules:      rulesState(running, present, copies, cfgErr),
		DropKnives: dropKnivesState(running, present, copies, cfgErr),
	}
	state.Inconsistent = append(state.Inconsistent, state.Presets.Inconsistent...)
	state.Inconsistent = append(state.Inconsistent, state.BotItems.Inconsistent...)
	state.Inconsistent = append(state.Inconsistent, state.Rules.Inconsistent...)
	state.Inconsistent = append(state.Inconsistent, state.DropKnives.Inconsistent...)
	return state
}
