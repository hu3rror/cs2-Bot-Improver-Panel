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
	"runtime"
	"strconv"
	"strings"
	"sync"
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

type scanRange struct {
	offset   int64
	size     int64
	rangeEnd int64
}

type moduleProbe struct {
	index int
	compiledProbe
}

type moduleScan struct {
	module *inspectionModule
	probes []moduleProbe
	maxLen int
}

type probeMatchState struct {
	count int64
	first signatureMatch
}

type scanJob struct {
	scan       *moduleScan
	offset     int64
	rangeEnd   int64
	chunkStart int64
	chunkEnd   int64
	readLen    int64
}

func subtractRange(pieces []peRange, cut peRange) []peRange {
	cutEnd := cut.offset + cut.size
	var out []peRange
	for _, p := range pieces {
		pEnd := p.offset + p.size
		if cutEnd <= p.offset || cut.offset >= pEnd {
			out = append(out, p)
			continue
		}
		if cut.offset > p.offset {
			out = append(out, peRange{offset: p.offset, size: cut.offset - p.offset})
		}
		if cutEnd < pEnd {
			out = append(out, peRange{offset: cutEnd, size: pEnd - cutEnd})
		}
	}
	return out
}

func scanRangesFor(ranges []peRange) []scanRange {
	var out []scanRange
	for i, r := range ranges {
		pieces := []peRange{r}
		for _, prev := range ranges[:i] {
			pieces = subtractRange(pieces, prev)
		}
		end := r.offset + r.size
		for _, p := range pieces {
			out = append(out, scanRange{offset: p.offset, size: p.size, rangeEnd: end})
		}
	}
	return out
}

func buildScanJobs(scans []*moduleScan) []scanJob {
	var jobs []scanJob
	for _, s := range scans {
		if s == nil || s.module == nil || len(s.probes) == 0 {
			continue
		}
		for _, r := range scanRangesFor(s.module.ranges) {
			overlap := int64(s.maxLen) - 1
			if overlap < 0 {
				overlap = 0
			}
			for chunkStart := int64(0); chunkStart < r.size; chunkStart += inspectionChunkSize {
				chunkEnd := chunkStart + inspectionChunkSize
				if chunkEnd > r.size {
					chunkEnd = r.size
				}
				readEnd := chunkEnd + overlap
				if readEnd > r.size {
					readEnd = r.size
				}
				jobs = append(jobs, scanJob{
					scan:       s,
					offset:     r.offset,
					rangeEnd:   r.rangeEnd,
					chunkStart: chunkStart,
					chunkEnd:   chunkEnd,
					readLen:    readEnd - chunkStart,
				})
			}
		}
	}
	return jobs
}

type scanWorker struct {
	buf     []byte
	matches []probeMatchState
}

func (w *scanWorker) process(job scanJob) error {
	if cap(w.buf) < int(job.readLen) {
		w.buf = make([]byte, int(job.readLen))
	}
	buf := w.buf[:int(job.readLen)]
	if err := job.scan.module.readChunk(job.offset+job.chunkStart, buf); err != nil {
		return err
	}
	ownLen := int(job.chunkEnd - job.chunkStart)
	for _, mp := range job.scan.probes {
		maxRel := len(buf) - len(mp.pattern)
		if maxRel < 0 {
			continue
		}
		if maxRel >= ownLen {
			maxRel = ownLen - 1
		}
		window := buf[mp.anchorStart : maxRel+mp.anchorStart+mp.anchorLen]
		offset := 0
		for offset < len(window) {
			idx := bytes.Index(window[offset:], mp.anchor)
			if idx < 0 {
				break
			}
			rel := offset + idx
			if rel > maxRel {
				break
			}
			if mp.pattern.matchesAt(buf, int64(rel)) {
				matchOff := job.offset + job.chunkStart + int64(rel)
				state := &w.matches[mp.index]
				if state.count == 0 {
					state.first = signatureMatch{offset: matchOff, end: job.rangeEnd}
				}
				state.count++
			}
			offset = rel + 1
		}
	}
	return nil
}

func scanModuleProbes(scans []*moduleScan, probeCount int) ([]probeMatchState, map[*inspectionModule]error) {
	states := make([]probeMatchState, probeCount)
	moduleErrors := map[*inspectionModule]error{}
	jobs := buildScanJobs(scans)
	if len(jobs) == 0 {
		return states, moduleErrors
	}
	workers := runtime.GOMAXPROCS(0)
	if workers > len(jobs) {
		workers = len(jobs)
	}
	jobChannel := make(chan scanJob, len(jobs))
	for _, job := range jobs {
		jobChannel <- job
	}
	close(jobChannel)
	workerStates := make([]scanWorker, workers)
	for i := range workerStates {
		workerStates[i].matches = make([]probeMatchState, probeCount)
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workerStates {
		go func(w *scanWorker) {
			defer wg.Done()
			for job := range jobChannel {
				if err := w.process(job); err != nil {
					mu.Lock()
					if _, ok := moduleErrors[job.scan.module]; !ok {
						moduleErrors[job.scan.module] = err
					}
					mu.Unlock()
				}
			}
		}(&workerStates[i])
	}
	wg.Wait()
	for i := range workerStates {
		for idx := range workerStates[i].matches {
			state := workerStates[i].matches[idx]
			if state.count == 0 {
				continue
			}
			if states[idx].count == 0 {
				states[idx].first = state.first
			}
			states[idx].count += state.count
		}
	}
	return states, moduleErrors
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

type inspectionModuleData struct {
	module *inspectionModule
	err    error
}

type compiledProbe struct {
	pattern     SignaturePattern
	anchorStart int
	anchorLen   int
	anchor      []byte
	err         error
}

func compileProbe(p Probe) compiledProbe {
	pattern, err := ParseSignaturePattern(p.Pattern)
	if err != nil {
		return compiledProbe{err: err}
	}
	start, length, err := pattern.anchor()
	if err != nil {
		return compiledProbe{err: err}
	}
	anchor := make([]byte, length)
	for i := 0; i < length; i++ {
		anchor[i] = byte(pattern[start+i])
	}
	return compiledProbe{
		pattern:     pattern,
		anchorStart: start,
		anchorLen:   length,
		anchor:      anchor,
	}
}

func inspectCompatibility(cache *inspectionFileCache, csgo string, probes []Probe) CompatibilityReport {
	if len(probes) == 0 {
		return CompatibilityReport{Supported: false}
	}
	report := CompatibilityReport{Supported: true}
	modules := map[string]*inspectionModuleData{}
	load := func(name string) *inspectionModuleData {
		if m, ok := modules[name]; ok {
			return m
		}
		m := &inspectionModuleData{}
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
		load(name)
	}
	compiled := make([]compiledProbe, len(probes))
	for i, p := range probes {
		load(p.Module)
		compiled[i] = compileProbe(p)
	}
	scanByModule := map[string]*moduleScan{}
	for i, p := range probes {
		data := modules[p.Module]
		if data.err != nil || compiled[i].err != nil {
			continue
		}
		scan := scanByModule[p.Module]
		if scan == nil {
			scan = &moduleScan{module: data.module}
			scanByModule[p.Module] = scan
		}
		cp := compiled[i]
		scan.probes = append(scan.probes, moduleProbe{index: i, compiledProbe: cp})
		if len(cp.pattern) > scan.maxLen {
			scan.maxLen = len(cp.pattern)
		}
	}
	seenScan := map[string]bool{}
	var scans []*moduleScan
	for _, p := range probes {
		scan := scanByModule[p.Module]
		if scan == nil || seenScan[p.Module] {
			continue
		}
		seenScan[p.Module] = true
		scans = append(scans, scan)
	}
	matchStates, moduleErrors := scanModuleProbes(scans, len(probes))
	for _, data := range modules {
		if data.module == nil {
			continue
		}
		if err := moduleErrors[data.module]; err != nil {
			data.err = err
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
	results := make([]ProbeResult, len(probes))
	for i, p := range probes {
		result := ProbeResult{Name: p.Name, Module: p.Module}
		data := modules[p.Module]
		switch {
		case data.err != nil:
			result.Detail = p.Module + ": " + data.err.Error()
		case compiled[i].err != nil:
			result.Detail = compiled[i].err.Error()
		case matchStates[i].count == 0:
			result.Detail = "MISSING"
		case matchStates[i].count > 1:
			result.Detail = fmt.Sprintf("AMBIGUOUS (%d matches)", matchStates[i].count)
		default:
			if strings.TrimSpace(p.ExpectedOriginal) != "" {
				if err := data.module.verifyPatch(matchStates[i].first, p); err != nil {
					result.Detail = "PATCH FAIL: " + err.Error()
					results[i] = result
					report.Supported = false
					continue
				}
			}
			result.Supported = true
		}
		results[i] = result
		if !result.Supported {
			report.Supported = false
		}
	}
	report.Probes = results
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
