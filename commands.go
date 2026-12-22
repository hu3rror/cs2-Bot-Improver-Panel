package main

import (
	_ "embed"
	"strings"
)

//go:embed data/commands.txt
var embeddedCommands string

type cmdSection struct {
	Title string
	Lines []string
}

type Team struct {
	Name string
	CT   string
	T    string
}

const (
	headerGameMode       = "GAME MODE"
	headerConnection     = "CONNECTION"
	headerAimStyle       = "BOT AIM STYLE"
	headerNadeThrowing   = "BOT NADE THROWING"
	headerBotManagement  = "BOT MANAGEMENT"
	headerAddTeams       = "ADD TEAMS"
	headerCoordinatedBuy = "COORDINATED BUY"
)

var commandHeaders = map[string]bool{
	headerGameMode:       true,
	headerConnection:     true,
	headerAimStyle:       true,
	headerNadeThrowing:   true,
	headerBotManagement:  true,
	headerAddTeams:       true,
	headerCoordinatedBuy: true,
}

func isCommandHeader(line string) bool {
	return commandHeaders[line]
}

func textLines(text string) []string {
	var lines []string
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if line := strings.TrimSpace(raw); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func parseCommandSections(text string) []cmdSection {
	var sections []cmdSection
	inTeams := false
	for _, line := range textLines(text) {
		switch {
		case line == headerAddTeams:
			inTeams = true
		case isCommandHeader(line):
			inTeams = false
			sections = append(sections, cmdSection{Title: line})
		case !inTeams && len(sections) > 0:
			last := &sections[len(sections)-1]
			last.Lines = append(last.Lines, line)
		}
	}
	return sections
}

func parseTeams(text string) []Team {
	lines := textLines(text)
	start, end := -1, len(lines)
	for i, line := range lines {
		if line == headerAddTeams {
			start = i
			continue
		}
		if start >= 0 && line == headerCoordinatedBuy {
			end = i
			break
		}
	}
	if start < 0 {
		return nil
	}
	var raw []Team
	for _, line := range lines[start+1 : end] {
		if name, ok := teamHeaderName(line); ok {
			raw = append(raw, Team{Name: name})
			continue
		}
		if len(raw) == 0 {
			continue
		}
		last := &raw[len(raw)-1]
		switch {
		case strings.HasPrefix(line, "bot_add_ct"):
			last.CT = line
		case strings.HasPrefix(line, "bot_add_t"):
			last.T = line
		}
	}
	teams := raw[:0]
	for _, t := range raw {
		if t.Name != "" && (t.CT != "" || t.T != "") {
			teams = append(teams, t)
		}
	}
	return teams
}

func teamHeaderName(line string) (string, bool) {
	dot := strings.IndexByte(line, '.')
	if dot <= 0 || !allDigits(line[:dot]) {
		return "", false
	}
	name := strings.TrimSpace(line[dot+1:])
	return name, name != ""
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

var (
	teams            = parseTeams(embeddedCommands)
	embeddedSections = parseCommandSections(embeddedCommands)
)

func commandSectionLines(title string) []string {
	for _, section := range embeddedSections {
		if section.Title == title {
			return section.Lines
		}
	}
	return nil
}
