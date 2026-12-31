package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

type appError struct {
	Code          string
	Category      string
	Detail        string
	CustomOutcome string
	CustomContext string
}

var knownErrorCategories = map[string]bool{
	"path": true, "permission": true, "steam": true, "parse": true,
	"io": true, "config": true, "internal": true,
}

type errorRule struct {
	prefix   string
	code     string
	category string
}

var errorRules = []errorRule{
	{"CS2 directory not set", "E1001", "path"},
	{"bot config files not found", "E1002", "path"},
	{"game mode unknown", "E1003", "parse"},
	{"mode source missing: ", "E1004", "path"},
	{"difficulty source missing: ", "E1005", "path"},
	{"backup/Online/gameinfo.gi still has bot search paths", "E1006", "path"},
	{"backup/WithBots/gameinfo.gi has no bot search paths", "E1007", "path"},
	{"gameinfo.gi did not switch to bots", "E1008", "io"},
	{"gameinfo.gi did not switch to online", "E1009", "io"},
	{"difficulty copy verification failed", "E1010", "io"},
	{"steam executable not found", "E1011", "steam"},
	{"steam root not found", "E1012", "steam"},
	{"launch steam: ", "E1013", "steam"},
	{core.LaunchOptionsErrorPrefix, "E1014", "steam"},
	{"c4 timer must be between 10 and 999", "E1015", "config"},
	{"molotov multiplier must be 0 or more", "E1016", "config"},
	{"unknown mode ", "E1017", "config"},
	{"unknown difficulty level ", "E1018", "config"},
	{"unknown aim preset ", "E1019", "config"},
	{"unknown nades preset ", "E1020", "config"},
	{"unknown bot item ", "E1021", "config"},
	{"unknown boolean rule ", "E1022", "config"},
	{"unknown knife subclass ", "E1023", "config"},
	{"invalid bind key ", "E1024", "config"},
	{"save config: ", "E1025", "config"},
	{"core.json is not a JSON object", "E1026", "parse"},
	{"pre-install file backup: ", "E1027", "io"},
	{"invalid component manifest", "E1028", "parse"},
	{"component file ownership conflict", "E1029", "config"},
	{"another component operation is already running", "E1033", "io"},
	{"duplicate patch target", "E1034", "config"},
	{"installed file verification failed", "E1035", "io"},
	{"generated file verification failed", "E1036", "io"},
	{"duplicate component target", "E1037", "config"},
	{"component directory is not a directory", "E1038", "path"},
	{"install parent is not a directory", "E1039", "path"},
	{"custom difficulty baseline", "E1040", "custom_baseline"},
	{"custom difficulty recipe", "E1041", "custom_recipe"},
	{"custom difficulty generation", "E1042", "custom_generation"},
	{"custom difficulty validation", "E1043", "custom_validation"},
	{"custom difficulty verification", "E1044", "custom_verification"},
	{"close Counter-Strike 2 before uninstalling the upstream patch", "E1045", "io"},
	{"switch to Online mode before uninstalling the upstream patch", "E1046", "config"},
	{"component is required by another installed component", "E1047", "config"},
	{"upstream patch uninstall incomplete", "E1048", "io"},
	{"uninstall target is not a regular file: ", "E1049", "path"},
	{"unsafe uninstall target ", "E1050", "path"},
	{"component backup ", "E1051", "io"},
	{"gameinfo.gi backup is not valid Online mode", "E1052", "path"},
	{"gameinfo.gi is not valid Online mode", "E1053", "path"},
	{"state directory not set", "E1054", "path"},
	{"legacy upstream patch adoption requires explicit confirmation", "E1055", "config"},
	{"legacy upstream patch installation not detected", "E1056", "path"},
	{"upstream patch is already owned by a component manifest", "E1057", "config"},
	{"invalid SteamID64", "E1058", "config"},
	{"unsupported skin record store version", "E1059", "config"},
	{"invalid skin record store", "E1060", "config"},
	{"invalid skin record", "E1061", "config"},
	{"skin record store read: ", "E1062", "io"},
	{"skin record store parse: ", "E1063", "parse"},
	{"skin record store write: ", "E1064", "io"},
	{"skin record store encode: ", "E1065", "io"},
	{"no active skin record", "E1066", "config"},
	{"skin inventory projection encode: ", "E1067", "io"},
	{"close Counter-Strike 2 before installing the local skin plugin", "E1068", "io"},
	{"local skin plugin payload checksum mismatch", "E1069", "io"},
	{"local skin plugin is blocked", "E1070", "config"},
	{"unsafe local skin plugin path", "E1071", "path"},
	{"local skin plugin archive", "E1072", "parse"},
	{"local skin runtime inventory write: ", "E1073", "io"},
	{"close Counter-Strike 2 before uninstalling the local skin plugin", "E1074", "io"},
	{"local skin plugin uninstall incomplete", "E1075", "io"},
	{"legacy skin inventory migration requires explicit confirmation", "E1077", "config"},
	{"legacy skin inventory not detected", "E1078", "path"},
	{"legacy skin inventory parse: ", "E1079", "parse"},
	{"legacy skin inventory invalid: ", "E1080", "config"},
	{"legacy skin inventory read: ", "E1081", "io"},
	{"legacy skin inventory backup: ", "E1082", "io"},
	{"legacy skin inventory remove: ", "E1083", "io"},
	{"legacy skin inventory path: ", "E1084", "path"},
	{"install the upstream patch before switching to Bot mode", "E1086", "config"},
	{"close Counter-Strike 2 before changing local skin plugin links", "E1087", "io"},
	{"local skin plugin link path is occupied", "E1088", "io"},
	{"local skin plugin link failed", "E1089", "io"},
	{"local skin plugin uses legacy addons layout", "E1090", "config"},
	{"local skin plugin is not installed", "E1091", "config"},
}

func classifyError(err error) appError {
	msg := err.Error()
	var custom *core.CustomDifficultyError
	hasCustom := errors.As(err, &custom)
	for _, rule := range errorRules {
		if strings.HasPrefix(msg, rule.prefix) {
			out := appError{Code: rule.code, Category: rule.category, Detail: msg}
			if hasCustom {
				out.CustomOutcome = string(custom.Outcome)
				out.CustomContext = custom.Context
			}
			return out
		}
	}
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) || strings.Contains(msg, "invalid character") || strings.Contains(msg, "unexpected end of JSON") {
		return appError{Code: "E1031", Category: "parse", Detail: msg}
	}
	if errors.Is(err, os.ErrPermission) {
		return appError{Code: "E1030", Category: "permission", Detail: msg}
	}
	if errors.Is(err, os.ErrNotExist) {
		return appError{Code: "E1032", Category: "path", Detail: msg}
	}
	return appError{Code: "E1099", Category: "internal", Detail: msg}
}
