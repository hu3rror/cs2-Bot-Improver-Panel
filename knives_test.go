package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestKnifeCatalogCoversAllIDs(t *testing.T) {
	for _, id := range core.KnifeIDs {
		if knifeNames[id] == "" {
			t.Errorf("knife %s: missing name", id)
		}
	}
	if len(knifeNames) != len(core.KnifeIDs) {
		t.Errorf("knife names = %d, want %d", len(knifeNames), len(core.KnifeIDs))
	}
}

func TestDropKnivesGridColumnsAtWindowWidths(t *testing.T) {
	_, _, a := dropKnivesViewFixture(t, `bind kp_1 "subclass_create 500"`)
	tt := openDropKnivesPage(t, a)
	for _, tc := range []struct {
		width   float32
		columns int
	}{
		{980, 4},
		{780, 3},
	} {
		t.Run(fmt.Sprintf("%.0fpx", tc.width), func(t *testing.T) {
			tt.Resize(tc.width, 2400)
			tt.Frame()
			columns := map[int]bool{}
			for _, id := range core.KnifeIDs {
				info, ok := tt.AccessByRole(ui.RoleButton, knifeNames[id]+" ("+id+")")
				if !ok {
					t.Fatalf("missing card for knife %s", id)
				}
				columns[int(info.Bounds.X+0.5)] = true
			}
			if len(columns) != tc.columns {
				t.Fatalf("columns = %d, want %d at width %.0f", len(columns), tc.columns, tc.width)
			}
		})
	}
}

func TestDropKnivesCardShowsKnifeNamesAndCount(t *testing.T) {
	csgo, _, a := dropKnivesViewFixture(t, `bind kp_1 "subclass_create 500"`)
	tt := openDropKnivesPage(t, a)
	if !tt.HasText("Bayonet") || !tt.HasText("526") {
		t.Fatalf("knife catalog missing from page: %v", tt.Texts())
	}
	if !tt.HasText("1 selected") {
		t.Fatalf("selected count not shown: %v", tt.Texts())
	}
	if err := tt.Click("Classic Knife (503)"); err != nil {
		t.Fatalf("click Classic Knife: %v", err)
	}
	tt.Frame()
	if !tt.HasText("2 selected") {
		t.Fatalf("selected count not updated: %v", tt.Texts())
	}
	if d := core.ReadDropKnives(csgo); strings.Join(d.Selected, ",") != "500,503" {
		t.Fatalf("selected = %v, want 500,503", d.Selected)
	}
}
