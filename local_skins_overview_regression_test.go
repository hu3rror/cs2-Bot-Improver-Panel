package main

import "testing"

func TestPlayOverviewShowsReadOnlyCompactLocalSkinStatus(t *testing.T) {
	t.Run("bot enabled shows compact status and manage entry", func(t *testing.T) {
		a, _, _, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		if tt.HasText("Enable local skins in Bot mode") {
			t.Fatalf("Play still exposes skin toggle: %v", tt.Texts())
		}
		if !tt.HasText(a.T("skins.overviewStatusEnabled")) {
			t.Fatalf("enabled compact status missing: %v", tt.Texts())
		}
		if err := tt.Click(a.T("skins.manageLocalSkins")); err != nil {
			t.Fatalf("open local skins management: %v", err)
		}
		tt.Frame()
		if a.page.Peek() != pageLocalSkins {
			t.Fatalf("page = %q, want local skins", a.page.Peek())
		}
	})

	t.Run("online hides local skin overview", func(t *testing.T) {
		a, _, _, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		if tt.HasText(a.T("skins.manageLocalSkins")) || tt.HasText(a.T("skins.overviewStatusEnabled")) {
			t.Fatalf("online Play shows local skin overview: %v", tt.Texts())
		}
	})
}
