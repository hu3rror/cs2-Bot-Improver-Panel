package main

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

//go:embed data/knives/*.png
var knifeImageFiles embed.FS

var knifeNames = map[string]string{
	"500": "Bayonet",
	"503": "Classic Knife",
	"505": "Flip Knife",
	"506": "Gut Knife",
	"507": "Karambit",
	"508": "M9 Bayonet",
	"509": "Huntsman Knife",
	"512": "Falchion Knife",
	"514": "Bowie Knife",
	"515": "Butterfly Knife",
	"516": "Shadow Daggers",
	"517": "Paracord Knife",
	"518": "Survival Knife",
	"519": "Ursus Knife",
	"520": "Navaja Knife",
	"521": "Nomad Knife",
	"522": "Stiletto Knife",
	"523": "Talon Knife",
	"525": "Skeleton Knife",
	"526": "Kukri Knife",
}

var knifeBitmaps = map[string]*ui.Bitmap{}

func init() {
	for _, id := range core.KnifeIDs {
		data, err := knifeImageFiles.ReadFile("data/knives/" + id + ".png")
		if err != nil {
			panic(fmt.Sprintf("knife image %s: %v", id, err))
		}
		bitmap, err := ui.DecodeBitmapScaled(data, 320)
		if err != nil {
			panic(fmt.Sprintf("knife image %s: %v", id, err))
		}
		knifeBitmaps[id] = bitmap
	}
}
