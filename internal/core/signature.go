package core

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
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

func readExactAt(r io.ReaderAt, off int64, size int) ([]byte, error) {
	buf := make([]byte, size)
	n, err := r.ReadAt(buf, off)
	if n == size {
		return buf, nil
	}
	if err == nil || errors.Is(err, io.EOF) {
		return nil, io.ErrUnexpectedEOF
	}
	return nil, err
}

func executableRangesAt(r io.ReaderAt, fileSize int64) ([]peRange, error) {
	if fileSize < 64 {
		return nil, errors.New("not a PE file")
	}
	header, err := readExactAt(r, 0, 64)
	if err != nil {
		return nil, err
	}
	if header[0] != 'M' || header[1] != 'Z' {
		return nil, errors.New("not a PE file")
	}
	peOff := int64(binary.LittleEndian.Uint32(header[0x3c:0x40]))
	if peOff < 0 || peOff+24 > fileSize {
		return nil, errors.New("invalid PE header offset")
	}
	peHeader, err := readExactAt(r, peOff, 24)
	if err != nil {
		return nil, err
	}
	if peHeader[0] != 'P' || peHeader[1] != 'E' || peHeader[2] != 0 || peHeader[3] != 0 {
		return nil, errors.New("missing PE signature")
	}
	coff := 4
	if binary.LittleEndian.Uint16(peHeader[coff:coff+2]) != 0x8664 {
		return nil, errors.New("not a x64 PE file")
	}
	sections := int(binary.LittleEndian.Uint16(peHeader[coff+2 : coff+4]))
	optSize := int(binary.LittleEndian.Uint16(peHeader[coff+16 : coff+18]))
	opt := peOff + int64(coff+20)
	if opt+2 > fileSize {
		return nil, errors.New("not a PE32+ file")
	}
	magic, err := readExactAt(r, opt, 2)
	if err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint16(magic) != 0x20b {
		return nil, errors.New("not a PE32+ file")
	}
	table := opt + int64(optSize)
	if table < 0 || table+int64(sections)*40 > fileSize {
		return nil, errors.New("invalid section table")
	}
	if sections == 0 {
		return nil, errors.New("PE file has no executable sections")
	}
	sectionData, err := readExactAt(r, table, sections*40)
	if err != nil {
		return nil, err
	}
	ranges := make([]peRange, 0, sections)
	for i := 0; i < sections; i++ {
		s := i * 40
		virtualSize := int64(binary.LittleEndian.Uint32(sectionData[s+8 : s+12]))
		rawSize := int64(binary.LittleEndian.Uint32(sectionData[s+16 : s+20]))
		rawOffset := int64(binary.LittleEndian.Uint32(sectionData[s+20 : s+24]))
		characteristics := binary.LittleEndian.Uint32(sectionData[s+36 : s+40])
		if characteristics&0x20000000 == 0 {
			continue
		}
		size := rawSize
		if virtualSize > 0 && virtualSize < size {
			size = virtualSize
		}
		if size <= 0 || rawOffset < 0 || rawOffset+size > fileSize {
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

func (m *inspectionModule) findSignatureMatches(p SignaturePattern) ([]signatureMatch, error) {
	anchorStart, anchorLen, err := p.anchor()
	if err != nil {
		return nil, err
	}
	rawAnchor, _ := p.anchorBytes()
	var matches []signatureMatch
	seen := map[int64]bool{}
	scratch := m.scratch(inspectionChunkSize + len(p) - 1)
	for _, r := range m.ranges {
		start := r.offset
		end := r.offset + r.size
		scanStart := start + int64(anchorStart)
		scanEnd := end - int64(len(p)) + int64(anchorStart) + 1
		for blockStart := scanStart; blockStart < scanEnd; {
			blockEnd := blockStart + inspectionChunkSize
			if blockEnd > scanEnd {
				blockEnd = scanEnd
			}
			blockLen := int(blockEnd - blockStart)
			bufLen := blockLen + len(p) - 1
			buf := scratch[:bufLen]
			bufStart := blockStart - int64(anchorStart)
			if err := m.readAt(bufStart, buf); err != nil {
				return nil, err
			}
			window := buf[anchorStart : anchorStart+blockLen+anchorLen-1]
			offset := 0
			for offset < blockLen {
				idx := bytes.Index(window[offset:], rawAnchor)
				if idx < 0 {
					break
				}
				rel := offset + idx
				if rel >= blockLen {
					break
				}
				matchOff := bufStart + int64(rel)
				if !seen[matchOff] && p.matchesAt(buf, int64(rel)) {
					seen[matchOff] = true
					matches = append(matches, signatureMatch{offset: matchOff, end: end})
				}
				offset = rel + 1
			}
			blockStart = blockEnd
		}
	}
	return matches, nil
}

func (m *inspectionModule) probeMatches(p Probe) ([]signatureMatch, error) {
	pat, err := ParseSignaturePattern(p.Pattern)
	if err != nil {
		return nil, err
	}
	return m.findSignatureMatches(pat)
}

func (m *inspectionModule) verifyPatch(match signatureMatch, p Probe) error {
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
	off := match.offset + int64(p.Offset)
	rangeStart, rangeEnd := match.offset, match.end
	if off < rangeStart || off+int64(len(original)) > rangeEnd {
		return errors.New("patch range is outside executable section")
	}
	buf := make([]byte, len(original))
	if err := m.readAt(off, buf); err != nil {
		return err
	}
	if !original.matchesAt(buf, 0) {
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
	case "libserver.so":
		return filepath.Join(csgo, "bin", "linuxsteamrt64", "libserver.so")
	case "libengine2.so":
		return filepath.Join(csgo, "..", "bin", "linuxsteamrt64", "libengine2.so")
	}
	return ""
}

func inspectCompatibility(cache *inspectionFileCache, csgo string, probes []Probe) CompatibilityReport {
	if len(probes) == 0 {
		return CompatibilityReport{Supported: false}
	}
	report := CompatibilityReport{Supported: true}
	type moduleData struct {
		module *inspectionModule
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
			module, err := readInspectionModule(cache, csgo, p)
			if err != nil {
				m.err = err
			} else {
				m.module = module
			}
		}
		modules[name] = m
		return m
	}
	moduleNames := []string{"server.dll", "engine2.dll"}
	for _, p := range probes {
		if p.Module == "libserver.so" || p.Module == "libengine2.so" {
			moduleNames = []string{"libserver.so", "libengine2.so"}
			break
		}
	}
	for _, name := range moduleNames {
		m := load(name)
		check := ModuleCheck{Name: name, Supported: m.err == nil}
		if m.err != nil {
			check.Detail = m.err.Error()
			report.Supported = false
		} else {
			check.Detail = fmt.Sprintf("%d executable sections", len(m.module.ranges))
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
		matches, err := m.module.probeMatches(p)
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
			if err := m.module.verifyPatch(matches[0], p); err != nil {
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
	cache := newInspectionFileCache()
	defer cache.close()
	return inspectCS2Info(cache, csgo)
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
