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
		"https://github.com/ianlucas/cs2-css-inventory-simulator/releases/download/3.8.4/InventorySimulator-v3.8.4.zip",
		"Release source commit: 0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6",
		"Evaluated source commit: 22d6c4272e13f6ea5e64e492b5ffe37f64089b0e",
	} {
		if !strings.Contains(string(noticeBytes), want) {
			t.Fatalf("THIRD_PARTY_NOTICES.md missing %q", want)
		}
	}
	if strings.Contains(string(noticeBytes), "releases/download/v3.8.4") {
		t.Fatal("THIRD_PARTY_NOTICES.md has invalid release URL")
	}
}
