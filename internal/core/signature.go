package core

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type SignaturePattern []int16

const patternWildcard int16 = -1

func ParseSignaturePattern(s string) (SignaturePattern, error) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return nil, errors.New("empty signature pattern")
	}
	out := make(SignaturePattern, 0, len(fields))
	for _, token := range fields {
		switch token {
		case "?":
			out = append(out, patternWildcard)
		default:
			if len(token) != 2 {
				return nil, fmt.Errorf("invalid byte token %q", token)
			}
			b, err := hex.DecodeString(token)
			if err != nil {
				return nil, fmt.Errorf("invalid byte token %q", token)
			}
			out = append(out, int16(b[0]))
		}
	}
	return out, nil
}

type peRange struct {
	offset int64
	size   int64
}

func executableRanges(data []byte) ([]peRange, error) {
	if len(data) < 64 || data[0] != 'M' || data[1] != 'Z' {
		return nil, errors.New("not a PE file")
	}
	peOff := int64(binary.LittleEndian.Uint32(data[0x3c:0x40]))
	if peOff < 0 || peOff+24 > int64(len(data)) {
		return nil, errors.New("invalid PE header offset")
	}
	if data[peOff] != 'P' || data[peOff+1] != 'E' || data[peOff+2] != 0 || data[peOff+3] != 0 {
		return nil, errors.New("missing PE signature")
	}
	coff := peOff + 4
	if binary.LittleEndian.Uint16(data[coff:coff+2]) != 0x8664 {
		return nil, errors.New("not a x64 PE file")
	}
	sections := int(binary.LittleEndian.Uint16(data[coff+2 : coff+4]))
	optSize := int(binary.LittleEndian.Uint16(data[coff+16 : coff+18]))
	opt := coff + 20
	if opt+2 > int64(len(data)) || binary.LittleEndian.Uint16(data[opt:opt+2]) != 0x20b {
		return nil, errors.New("not a PE32+ file")
	}
	table := opt + int64(optSize)
	if table < 0 || table+int64(sections)*40 > int64(len(data)) {
		return nil, errors.New("invalid section table")
	}
	ranges := make([]peRange, 0, sections)
	for i := 0; i < sections; i++ {
		s := table + int64(i)*40
		virtualSize := int64(binary.LittleEndian.Uint32(data[s+8 : s+12]))
		rawSize := int64(binary.LittleEndian.Uint32(data[s+16 : s+20]))
		rawOffset := int64(binary.LittleEndian.Uint32(data[s+20 : s+24]))
		characteristics := binary.LittleEndian.Uint32(data[s+36 : s+40])
		if characteristics&0x20000000 == 0 {
			continue
		}
		size := rawSize
		if virtualSize > 0 && virtualSize < size {
			size = virtualSize
		}
		if size <= 0 || rawOffset < 0 || rawOffset+size > int64(len(data)) {
			continue
		}
		ranges = append(ranges, peRange{offset: rawOffset, size: size})
	}
	if len(ranges) == 0 {
		return nil, errors.New("PE file has no executable sections")
	}
	return ranges, nil
}

func (p SignaturePattern) anchor() (int, int, error) {
	bestStart, bestLen := -1, 0
	start, run := -1, 0
	for i, b := range p {
		if b == patternWildcard {
			if run > bestLen {
				bestStart, bestLen = start, run
			}
			run = 0
			start = -1
			continue
		}
		if run == 0 {
			start = i
		}
		run++
	}
	if run > bestLen {
		bestStart, bestLen = start, run
	}
	if bestLen == 0 {
		return 0, 0, errors.New("signature pattern is all wildcards")
	}
	return bestStart, bestLen, nil
}

func (p SignaturePattern) anchorBytes() ([]byte, int) {
	start, length, _ := p.anchor()
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		out[i] = byte(p[start+i])
	}
	return out, start
}

func (p SignaturePattern) matchesAt(data []byte, off int64) bool {
	if off < 0 || off+int64(len(p)) > int64(len(data)) {
		return false
	}
	for i, want := range p {
		if want != patternWildcard && data[off+int64(i)] != byte(want) {
			return false
		}
	}
	return true
}

type signatureMatch struct {
	offset int64
	end    int64
}

func findSignatureMatches(data []byte, ranges []peRange, p SignaturePattern) ([]signatureMatch, error) {
	anchorStart, _, err := p.anchor()
	if err != nil {
		return nil, err
	}
	rawAnchor, _ := p.anchorBytes()
	var matches []signatureMatch
	seen := map[int64]bool{}
	for _, r := range ranges {
		start := r.offset
		end := r.offset + r.size
		for pos := start; pos < end; {
			idx := bytes.Index(data[pos:end], rawAnchor)
			if idx < 0 {
				break
			}
			fileOff := pos + int64(idx)
			matchOff := fileOff - int64(anchorStart)
			if matchOff >= r.offset && matchOff+int64(len(p)) <= end && p.matchesAt(data, matchOff) {
				if !seen[matchOff] {
					seen[matchOff] = true
					matches = append(matches, signatureMatch{offset: matchOff, end: end})
				}
			}
			pos = fileOff + 1
		}
	}
	return matches, nil
}

func probeMatches(data []byte, ranges []peRange, p Probe) ([]signatureMatch, error) {
	pat, err := ParseSignaturePattern(p.Pattern)
	if err != nil {
		return nil, err
	}
	return findSignatureMatches(data, ranges, pat)
}

func verifyPatch(data []byte, m signatureMatch, p Probe) error {
	original, err := ParseSignaturePattern(p.ExpectedOriginal)
	if err != nil {
		return err
	}
	patch, err := ParseSignaturePattern(p.Patch)
	if err != nil {
		return err
	}
	if len(original) != len(patch) {
		return errors.New("patch length differs from expected original")
	}
	off := m.offset + int64(p.Offset)
	rangeStart, rangeEnd := m.offset, m.end
	if off < rangeStart || off+int64(len(original)) > rangeEnd {
		return errors.New("patch range is outside executable section")
	}
	if !original.matchesAt(data, off) {
		return errors.New("expected original bytes do not match")
	}
	return nil
}

type ModuleCheck struct {
	Name      string `json:"name"`
	Supported bool   `json:"supported"`
	Detail    string `json:"detail,omitempty"`
}

type ProbeResult struct {
	Name      string `json:"name"`
	Module    string `json:"module"`
	Supported bool   `json:"supported"`
	Detail    string `json:"detail,omitempty"`
}

type CompatibilityReport struct {
	Supported bool          `json:"supported"`
	Modules   []ModuleCheck `json:"modules,omitempty"`
	Probes    []ProbeResult `json:"probes,omitempty"`
}

func (r CompatibilityReport) LogText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "supported=%t", r.Supported)
	for _, m := range r.Modules {
		fmt.Fprintf(&b, "\n%s supported=%t", m.Name, m.Supported)
		if m.Detail != "" {
			fmt.Fprintf(&b, " detail=%s", m.Detail)
		}
	}
	passed := 0
	for _, p := range r.Probes {
		if p.Supported {
			passed++
		}
		fmt.Fprintf(&b, "\n%s supported=%t", p.Name, p.Supported)
		if p.Module != "" {
			fmt.Fprintf(&b, " module=%s", p.Module)
		}
		if p.Detail != "" {
			fmt.Fprintf(&b, " detail=%s", p.Detail)
		}
	}
	if len(r.Probes) == 0 {
		fmt.Fprintf(&b, "\nprobes supported=false detail=no probes configured")
	} else {
		fmt.Fprintf(&b, "\nsignatures supported=%t detail=%d/%d match", passed == len(r.Probes), passed, len(r.Probes))
	}
	return b.String()
}

func modulePath(csgo, module string) string {
	switch module {
	case "server.dll":
		return filepath.Join(csgo, "bin", "win64", "server.dll")
	case "engine2.dll":
		return filepath.Join(csgo, "..", "bin", "win64", "engine2.dll")
	}
	return ""
}

func inspectCompatibility(cache *inspectionFileCache, csgo string, probes []Probe) CompatibilityReport {
	if len(probes) == 0 {
		return CompatibilityReport{Supported: false}
	}
	report := CompatibilityReport{Supported: true}
	type moduleData struct {
		data   []byte
		ranges []peRange
		err    error
	}
	modules := map[string]*moduleData{}
	load := func(name string) *moduleData {
		if m, ok := modules[name]; ok {
			return m
		}
		m := &moduleData{}
		p := modulePath(csgo, name)
		if p == "" {
			m.err = fmt.Errorf("unsupported module %q", name)
		} else {
			data, ranges, err := readInspectionModule(cache, csgo, p)
			if err != nil {
				m.err = err
			} else {
				m.data, m.ranges = data, ranges
			}
		}
		modules[name] = m
		return m
	}
	for _, name := range []string{"server.dll", "engine2.dll"} {
		m := load(name)
		check := ModuleCheck{Name: name, Supported: m.err == nil}
		if m.err != nil {
			check.Detail = m.err.Error()
			report.Supported = false
		} else {
			check.Detail = fmt.Sprintf("%d executable sections", len(m.ranges))
		}
		report.Modules = append(report.Modules, check)
	}
	for _, p := range probes {
		result := ProbeResult{Name: p.Name, Module: p.Module}
		m := load(p.Module)
		if m.err != nil {
			report.Supported = false
			result.Detail = p.Module + ": " + m.err.Error()
			report.Probes = append(report.Probes, result)
			continue
		}
		matches, err := probeMatches(m.data, m.ranges, p)
		if err != nil {
			report.Supported = false
			result.Detail = err.Error()
			report.Probes = append(report.Probes, result)
			continue
		}
		if len(matches) == 0 {
			report.Supported = false
			result.Detail = "MISSING"
			report.Probes = append(report.Probes, result)
			continue
		}
		if len(matches) > 1 {
			report.Supported = false
			result.Detail = fmt.Sprintf("AMBIGUOUS (%d matches)", len(matches))
			report.Probes = append(report.Probes, result)
			continue
		}
		if strings.TrimSpace(p.ExpectedOriginal) != "" {
			if err := verifyPatch(m.data, matches[0], p); err != nil {
				report.Supported = false
				result.Detail = "PATCH FAIL: " + err.Error()
				report.Probes = append(report.Probes, result)
				continue
			}
		}
		result.Supported = true
		report.Probes = append(report.Probes, result)
	}
	return report
}

type CS2Info struct {
	BuildID        string
	PatchVersion   string
	SourceRevision string
	ClientVersion  string
	ServerVersion  string
	VersionDate    string
}

var buildIDPattern = regexp.MustCompile(`(?m)"buildid"\s+"([0-9]+)"`)

func inspectCS2Info(cache *inspectionFileCache, csgo string) (CS2Info, error) {
	root := SteamRootFromCSGO(csgo)
	if root == "" {
		return CS2Info{}, errors.New("locate Steam root from CS:GO directory")
	}
	manifestPath := filepath.Join(root, "steamapps", "appmanifest_730.acf")
	manifest, err := readInspectionFile(cache, csgo, manifestPath)
	if err != nil {
		return CS2Info{}, err
	}
	m := buildIDPattern.FindSubmatch(manifest)
	if len(m) != 2 {
		return CS2Info{}, fmt.Errorf("%s has no buildid", manifestPath)
	}
	info := CS2Info{BuildID: string(m[1])}
	steamInf, err := readInspectionFile(cache, csgo, filepath.Join(csgo, "steam.inf"))
	if err != nil {
		return CS2Info{}, err
	}
	text := strings.TrimPrefix(string(steamInf), "\ufeff")
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch k {
		case "PatchVersion":
			info.PatchVersion = v
		case "SourceRevision":
			info.SourceRevision = v
		case "ClientVersion":
			info.ClientVersion = v
		case "ServerVersion":
			info.ServerVersion = v
		case "VersionDate":
			info.VersionDate = v
		}
	}
	return info, nil
}

func InspectCS2Info(csgo string) (CS2Info, error) {
	return inspectCS2Info(newInspectionFileCache(), csgo)
}

func parseOffset(v any) (int, error) {
	switch n := v.(type) {
	case float64:
		if n != float64(int(n)) {
			return 0, errors.New("offset is not an integer")
		}
		return int(n), nil
	case string:
		return strconv.Atoi(n)
	default:
		return 0, errors.New("offset is not a number")
	}
}
