package core

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type SteamAccount struct {
	SteamID64   string `json:"steam_id64"`
	MostRecent  bool   `json:"most_recent"`
	PersonaName string `json:"persona_name,omitempty"`
	AccountName string `json:"account_name,omitempty"`
}

func (a SteamAccount) Username() string {
	if name := strings.TrimSpace(a.PersonaName); name != "" {
		return name
	}
	return strings.TrimSpace(a.AccountName)
}

type SteamIDDetection struct {
	Accounts          []SteamAccount `json:"accounts"`
	MostRecentSteamID string         `json:"most_recent_steam_id,omitempty"`
}

type SteamIDSelection struct {
	Selected          string
	RequiresChoice    bool
	MostRecentChanged bool
}

func ReadSteamAccounts(root string) ([]SteamAccount, error) {
	if root == "" {
		return nil, nil
	}
	var data []byte
	var err error
	for _, rel := range []string{filepath.Join("config", "loginusers.vdf"), "loginusers.vdf"} {
		data, err = os.ReadFile(filepath.Join(root, rel))
		if err == nil {
			return parseLoginUsers(data), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return nil, nil
}

func DetectLocalSteamAccounts(csgo string) SteamIDDetection {
	byID := map[string]*SteamAccount{}
	for _, root := range launchRoots(csgo) {
		accounts, err := ReadSteamAccounts(root)
		if err != nil {
			continue
		}
		for _, account := range accounts {
			existing, ok := byID[account.SteamID64]
			if !ok {
				copy := account
				byID[account.SteamID64] = &copy
				continue
			}
			existing.MostRecent = existing.MostRecent || account.MostRecent
			if existing.PersonaName == "" {
				existing.PersonaName = account.PersonaName
			}
			if existing.AccountName == "" {
				existing.AccountName = account.AccountName
			}
		}
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	detection := SteamIDDetection{Accounts: make([]SteamAccount, 0, len(ids))}
	recent := ""
	recentCount := 0
	for _, id := range ids {
		account := *byID[id]
		detection.Accounts = append(detection.Accounts, account)
		if account.MostRecent {
			recent = account.SteamID64
			recentCount++
		}
	}
	if recentCount == 1 {
		detection.MostRecentSteamID = recent
	}
	return detection
}

func ResolveSteamIDSelection(detection SteamIDDetection, store SkinRecordStore) SteamIDSelection {
	selected := ""
	if store.SelectedSteamID != "" {
		if id, err := ValidateSteamID64(store.SelectedSteamID); err == nil {
			selected = id
		}
	}
	if selected == "" && store.ManualSteamID != "" {
		if id, err := ValidateSteamID64(store.ManualSteamID); err == nil {
			selected = id
		}
	}
	if selected == "" && len(detection.Accounts) == 1 {
		selected = detection.Accounts[0].SteamID64
	}
	result := SteamIDSelection{
		Selected:       selected,
		RequiresChoice: selected == "" && len(detection.Accounts) != 1,
	}
	if selected != "" && detection.MostRecentSteamID != "" && detection.MostRecentSteamID != selected {
		result.MostRecentChanged = true
	}
	return result
}

func parseLoginUsers(data []byte) []SteamAccount {
	tokens := tokenizeVDF(data)
	accounts := make([]SteamAccount, 0)
	for i := 0; i < len(tokens); i++ {
		if !strings.EqualFold(tokens[i], "users") || i+1 >= len(tokens) || tokens[i+1] != "{" {
			continue
		}
		i += 2
		for i < len(tokens) {
			if tokens[i] == "}" {
				break
			}
			key := tokens[i]
			i++
			if i >= len(tokens) || tokens[i] != "{" {
				if i < len(tokens) {
					i++
				}
				continue
			}
			i++
			block := parseLoginUserBlock(tokens, &i)
			id, err := ValidateSteamID64(key)
			if err != nil {
				continue
			}
			accounts = append(accounts, SteamAccount{
				SteamID64:   id,
				MostRecent:  block.mostRecent,
				PersonaName: block.personaName,
				AccountName: block.accountName,
			})
		}
		break
	}
	sort.Slice(accounts, func(i, j int) bool { return accounts[i].SteamID64 < accounts[j].SteamID64 })
	return accounts
}

type loginUserBlock struct {
	mostRecent  bool
	personaName string
	accountName string
}

func parseLoginUserBlock(tokens []string, i *int) loginUserBlock {
	depth := 1
	var block loginUserBlock
	for *i < len(tokens) {
		tok := tokens[*i]
		*i++
		switch tok {
		case "{":
			depth++
		case "}":
			depth--
			if depth == 0 {
				return block
			}
		default:
			if depth != 1 || *i >= len(tokens) {
				continue
			}
			value := tokens[*i]
			*i++
			if value == "{" {
				depth++
				continue
			}
			switch {
			case strings.EqualFold(tok, "MostRecent") && value == "1":
				block.mostRecent = true
			case strings.EqualFold(tok, "PersonaName"):
				block.personaName = value
			case strings.EqualFold(tok, "AccountName"):
				block.accountName = value
			}
		}
	}
	return block
}

func tokenizeVDF(data []byte) []string {
	if len(data) >= 3 && data[0] == 0xef && data[1] == 0xbb && data[2] == 0xbf {
		data = data[3:]
	}
	tokens := make([]string, 0, 64)
	for i := 0; i < len(data); {
		c := data[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\v' || c == '\f' {
			i++
			continue
		}
		if c == '/' && i+1 < len(data) && data[i+1] == '/' {
			i += 2
			for i < len(data) && data[i] != '\n' {
				i++
			}
			continue
		}
		if c == '{' || c == '}' {
			tokens = append(tokens, string(c))
			i++
			continue
		}
		if c == '"' {
			i++
			var b strings.Builder
			for i < len(data) && data[i] != '"' {
				if data[i] == '\\' && i+1 < len(data) {
					i++
					switch data[i] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					case 'r':
						b.WriteByte('\r')
					default:
						b.WriteByte(data[i])
					}
					i++
					continue
				}
				b.WriteByte(data[i])
				i++
			}
			if i < len(data) {
				i++
			}
			tokens = append(tokens, b.String())
			continue
		}
		start := i
		for i < len(data) {
			ch := data[i]
			if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' || ch == '{' || ch == '}' || ch == '"' {
				break
			}
			i++
		}
		tokens = append(tokens, string(data[start:i]))
	}
	return tokens
}
