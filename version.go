package main

import (
	_ "embed"
	"encoding/json"
	"log"

	"github.com/egoist/mygo"
)

//go:embed mygo.json
var mygoConfigJSON []byte

func (a *App) version() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	var cfg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(mygoConfigJSON, &cfg); err != nil {
		log.Printf("version config: %v", err)
		return ""
	}
	return cfg.Version
}
