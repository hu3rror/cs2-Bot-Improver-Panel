package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestPackagedResourcesIncludeThirdPartyNotices(t *testing.T) {
	configBytes, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatalf("read mygo.json: %v", err)
	}
	var config struct {
		Resources []string `json:"resources"`
	}
	if err := json.Unmarshal(configBytes, &config); err != nil {
		t.Fatalf("parse mygo.json: %v", err)
	}
	for _, resource := range []string{"THIRD_PARTY_NOTICES.md", "internal/core/local_skin_plugin/License.txt"} {
		if !slices.Contains(config.Resources, resource) {
			t.Fatalf("mygo.json resources = %v, want %s", config.Resources, resource)
		}
	}
	noticeBytes, err := os.ReadFile("THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatalf("read THIRD_PARTY_NOTICES.md: %v", err)
	}
	licenseBytes, err := os.ReadFile("internal/core/local_skin_plugin/License.txt")
	if err != nil {
		t.Fatalf("read License.txt: %v", err)
	}
	for name, content := range map[string]string{
		"THIRD_PARTY_NOTICES.md": string(noticeBytes),
		"License.txt":            string(licenseBytes),
	} {
		for _, want := range []string{
			"MIT License",
			"Copyright (c) 2024 - present",
			"Permission is hereby granted",
		} {
			if !strings.Contains(content, want) {
				t.Fatalf("%s missing %q", name, want)
			}
		}
	}
	for _, want := range []string{
		"Valve Corporation",
		"Inventory Simulator",
		"Upstream repository: https://github.com/ianlucas/cs2-css-inventory-simulator",
		"Upstream release tag: 3.8.4",
		"Upstream release source commit: 0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6",
		"Evaluated upstream main commit: 22d6c4272e13f6ea5e64e492b5ffe37f64089b0e",
		"Fork repository: https://github.com/hu3rror/cs2-css-inventory-simulator",
		"Fork branch / tag: panel-local / panel-local-v3.8.4",
		"Patch commit: e0b8d56a5b0aa1d086abbc463711f63142064188",
		"Artifact commit: 147b1cab1c68409f208bbc9b8b0f801046262300",
		"Provenance commit: ce001285537f503a77daf07dc8e835f7dcc34d2a",
		"InventorySimulator-v3.8.4.zip` (78012 bytes)",
		"934fc6714d6d8b3ac34a81760e825025904eeafb4ee18359bbaa5b04047e42c4",
		"License: MIT (`License.txt`, SHA-256 `6a86b76d8990a9ea81a839d4426971831e34a4413ce9aa50ad052b1c21e638c8`)",
	} {
		if !strings.Contains(string(noticeBytes), want) {
			t.Fatalf("THIRD_PARTY_NOTICES.md missing %q", want)
		}
	}
	if strings.Contains(string(noticeBytes), "releases/download/v3.8.4") {
		t.Fatal("THIRD_PARTY_NOTICES.md has invalid release URL")
	}
	if strings.Contains(string(noticeBytes), "2c10a8ea1026c2e054aa7928a958a01b1695261381266ceb18c5459662268783") {
		t.Fatal("THIRD_PARTY_NOTICES.md still contains the old archive SHA-256")
	}
}
