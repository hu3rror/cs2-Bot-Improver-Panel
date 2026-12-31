package main

import "testing"

func TestPlayOverviewShowsEnabledLocalSkinStatus(t *testing.T) {
	a, _, _, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	box := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
	if !box.Checked || box.Disabled {
		t.Fatalf("overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
	}
	if !tt.HasText(a.T("skins.statusEnabled")) {
		t.Fatalf("enabled local skin status missing: %v", tt.Texts())
	}
}
