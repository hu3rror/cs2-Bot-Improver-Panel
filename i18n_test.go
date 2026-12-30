package main

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var placeholderRe = regexp.MustCompile(`\{[a-zA-Z]+\}`)

func placeholders(s string) []string {
	out := placeholderRe.FindAllString(s, -1)
	sort.Strings(out)
	return out
}

func TestChineseCoversAddedKeys(t *testing.T) {
	for key := range extraEN {
		if got := translate("schinese", key); got == "" {
			t.Errorf("schinese missing key %q", key)
		}
	}
	if got := translate("schinese", "aim.head"); got != "头部" {
		t.Errorf("aim.head = %q", got)
	}
	if got := translate("tchinese", "aim.head"); got == "" || got == "Head" {
		t.Errorf("tchinese aim.head = %q", got)
	}
}

func TestAllLocalesCoverAddedKeys(t *testing.T) {
	for _, lang := range Languages {
		if lang.Code == "english" {
			for key, en := range extraEN {
				if got := translate("english", key); got == "" || got != en {
					t.Errorf("english: %q = %q, want %q", key, got, en)
				}
			}
			continue
		}
		b, err := extraDictFiles.ReadFile("data/extra/" + lang.Code + ".json")
		if err != nil {
			t.Errorf("%s: missing extra dictionary: %v", lang.Code, err)
			continue
		}
		var raw map[string]string
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Errorf("%s: invalid extra dictionary: %v", lang.Code, err)
			continue
		}
		for key, en := range extraEN {
			if strings.TrimSpace(raw[key]) == "" {
				t.Errorf("%s: missing key %q", lang.Code, key)
				continue
			}
			got := translate(lang.Code, key)
			if want := placeholders(en); strings.Join(placeholders(got), ",") != strings.Join(want, ",") {
				t.Errorf("%s: %q placeholders = %v, want %v", lang.Code, key, placeholders(got), want)
			}
		}
	}
	if got := translate("tchinese", "settings.choose"); got == translate("schinese", "settings.choose") {
		t.Errorf("tchinese settings.choose is not distinct from schinese: %q", got)
	}
	const simplifiedOnly = "设选检测开关览规则机损备删显错误动复绑键请这个为时后将来说会当无确认语应丢闭资夹项页载启发运结并写盖数伤"
	for key := range extraEN {
		value := translate("tchinese", key)
		if i := strings.IndexAny(value, simplifiedOnly); i >= 0 {
			t.Errorf("tchinese %q contains simplified character %q: %q", key, string(value[i]), value)
		}
	}
}

func TestMergedTooltipKeysUseExtraDictionary(t *testing.T) {
	for _, key := range []string{"knives.info", "skins.featureInfo"} {
		if _, ok := extraEN[key]; !ok {
			t.Errorf("%q missing from extraEN", key)
		}
	}
}
