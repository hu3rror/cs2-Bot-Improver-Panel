package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

type localSkinRuntimeRelease struct {
	commit string
	date   string
}

var localSkinTrustedRuntimeHashes = map[string]string{
	PlatformWindows: "dba4ff1ac77816873dff4a17c9f1c4fd35cf08c9df4104cd3e7c73208bc12bb8",
	PlatformLinux + "/" + LocalSkinRequiredRuntimeVersion: "0834ef4bf2f50c22b5bbe7501cc8c31d2e1893af7cc39c218f4942b6e8ee9a15",
}

var localSkinRuntimeReleases = map[string]localSkinRuntimeRelease{
	LocalSkinRequiredRuntimeVersion: {
		commit: "832d389",
		date:   "Nov 24 2026 09:32:02",
	},
}

func localSkinRuntimeCheck(csgo, runtimePath, version string) (bool, string) {
	if csgo == "" {
		return false, "missing"
	}
	fullPath := filepath.Join(csgo, filepath.FromSlash(runtimePath))
	info, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		return false, "missing"
	}
	if err != nil {
		return false, "incompatible"
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 64<<20 {
		return false, "incompatible"
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return false, "incompatible"
	}
	if verifyLocalSkinRuntime(data, runtimePath, version) {
		return true, ""
	}
	return false, "incompatible"
}

func verifyLocalSkinRuntime(data []byte, runtimePath, version string) bool {
	lower := strings.ToLower(runtimePath)
	sum := sha256.Sum256(data)
	sumHex := hex.EncodeToString(sum[:])
	if strings.HasSuffix(lower, ".dll") {
		if trusted, ok := localSkinTrustedRuntimeHashes[PlatformWindows]; ok && sumHex == trusted {
			return true
		}
		return verifyPERuntimeMetadata(data, version)
	}
	if strings.HasSuffix(lower, ".so") {
		if trusted, ok := localSkinTrustedRuntimeHashes[PlatformLinux+"/"+version]; ok && sumHex == trusted {
			return true
		}
		return verifyELFRuntimeMetadata(data, version)
	}
	return false
}

func verifyPERuntimeMetadata(data []byte, version string) bool {
	if len(data) < 0x40 || data[0] != 'M' || data[1] != 'Z' {
		return false
	}
	peOff := int(binary.LittleEndian.Uint32(data[0x3c:0x40]))
	if peOff < 0 || peOff+24 > len(data) || !bytes.Equal(data[peOff:peOff+4], []byte{'P', 'E', 0, 0}) {
		return false
	}
	coff := peOff + 4
	if binary.LittleEndian.Uint16(data[coff:coff+2]) != 0x8664 {
		return false
	}
	numSections := int(binary.LittleEndian.Uint16(data[coff+2 : coff+4]))
	optSize := int(binary.LittleEndian.Uint16(data[coff+16 : coff+18]))
	opt := coff + 20
	if optSize < 112+24 || opt+optSize > len(data) || binary.LittleEndian.Uint16(data[opt:opt+2]) != 0x20b {
		return false
	}
	numDirs := int(binary.LittleEndian.Uint32(data[opt+108 : opt+112]))
	if numDirs < 3 {
		return false
	}
	resourceRVA := binary.LittleEndian.Uint32(data[opt+112+16 : opt+112+20])
	resourceSize := binary.LittleEndian.Uint32(data[opt+112+20 : opt+112+24])
	if resourceRVA == 0 || resourceSize == 0 || numSections <= 0 {
		return false
	}
	secOff := opt + optSize
	if secOff+numSections*40 > len(data) {
		return false
	}
	mapRVA := func(rva uint32, size int) (int, bool) {
		for i := 0; i < numSections; i++ {
			s := secOff + i*40
			vsize := binary.LittleEndian.Uint32(data[s+8 : s+12])
			va := binary.LittleEndian.Uint32(data[s+12 : s+16])
			rawSize := binary.LittleEndian.Uint32(data[s+16 : s+20])
			rawPtr := binary.LittleEndian.Uint32(data[s+20 : s+24])
			limit := vsize
			if rawSize > limit {
				limit = rawSize
			}
			if rva < va || uint64(rva-va) >= uint64(limit) {
				continue
			}
			delta := uint64(rva - va)
			offset := uint64(rawPtr) + delta
			end := offset + uint64(size)
			if delta >= uint64(rawSize) || end > uint64(len(data)) {
				return 0, false
			}
			return int(offset), true
		}
		return 0, false
	}
	rootOff, ok := mapRVA(resourceRVA, int(resourceSize))
	if !ok || rootOff+16 > len(data) {
		return false
	}
	resourceBase := rootOff
	versionDirOff := -1
	readDirEntries := func(dirOff int) ([]struct {
		id     uint32
		offset uint32
	}, bool) {
		if dirOff < 0 || dirOff+16 > len(data) {
			return nil, false
		}
		named := int(binary.LittleEndian.Uint16(data[dirOff+12 : dirOff+14]))
		ids := int(binary.LittleEndian.Uint16(data[dirOff+14 : dirOff+16]))
		total := named + ids
		if total < 0 || total > 4096 || dirOff+16+total*8 > len(data) {
			return nil, false
		}
		entries := make([]struct {
			id     uint32
			offset uint32
		}, 0, total)
		for i := 0; i < total; i++ {
			p := dirOff + 16 + i*8
			name := binary.LittleEndian.Uint32(data[p : p+4])
			off := binary.LittleEndian.Uint32(data[p+4 : p+8])
			if name&0x80000000 != 0 {
				continue
			}
			entries = append(entries, struct {
				id     uint32
				offset uint32
			}{id: name, offset: off})
		}
		return entries, true
	}
	rootEntries, ok := readDirEntries(resourceBase)
	if !ok {
		return false
	}
	for _, e := range rootEntries {
		if e.id == 16 && e.offset&0x80000000 != 0 {
			versionDirOff = resourceBase + int(e.offset&0x7fffffff)
			break
		}
	}
	if versionDirOff < 0 {
		return false
	}
	nameEntries, ok := readDirEntries(versionDirOff)
	if !ok || len(nameEntries) == 0 {
		return false
	}
	langDirOff := -1
	for _, e := range nameEntries {
		if e.offset&0x80000000 != 0 {
			langDirOff = resourceBase + int(e.offset&0x7fffffff)
			break
		}
	}
	if langDirOff < 0 {
		return false
	}
	langEntries, ok := readDirEntries(langDirOff)
	if !ok {
		return false
	}
	blob := []byte(nil)
	for _, e := range langEntries {
		if e.offset&0x80000000 != 0 {
			continue
		}
		dataEntry := resourceBase + int(e.offset&0x7fffffff)
		if dataEntry < 0 || dataEntry+16 > len(data) {
			return false
		}
		dataRVA := binary.LittleEndian.Uint32(data[dataEntry : dataEntry+4])
		dataSize := int(binary.LittleEndian.Uint32(data[dataEntry+4 : dataEntry+8]))
		if dataSize <= 0 || dataSize > 4<<20 {
			continue
		}
		if blobOff, ok := mapRVA(dataRVA, dataSize); ok {
			blob = data[blobOff : blobOff+dataSize]
			break
		}
	}
	if len(blob) == 0 {
		return false
	}
	values := map[string]string{}
	if !collectVSVersionStrings(blob, values, 0) {
		return false
	}
	nameFound := false
	for _, key := range []string{"productname", "filedescription", "internalname", "originalfilename"} {
		if strings.Contains(strings.ToLower(values[key]), "counterstrikesharp") {
			nameFound = true
			break
		}
	}
	if !nameFound {
		return false
	}
	for _, key := range []string{"fileversion", "productversion"} {
		if peVersionMatches(values[key], version) {
			return true
		}
	}
	return false
}

func collectVSVersionStrings(blob []byte, values map[string]string, depth int) bool {
	if depth > 6 || len(blob) < 6 {
		return false
	}
	pos := 0
	for pos+6 <= len(blob) {
		length := int(binary.LittleEndian.Uint16(blob[pos : pos+2]))
		valueLength := int(binary.LittleEndian.Uint16(blob[pos+2 : pos+4]))
		valueType := int(binary.LittleEndian.Uint16(blob[pos+4 : pos+6]))
		if length < 6 || pos+length > len(blob) {
			return false
		}
		block := blob[pos : pos+length]
		key, keyEnd := readUTF16Z(block, 6)
		if keyEnd < 0 {
			return false
		}
		valueStart := align4(keyEnd)
		if valueStart > len(block) {
			return false
		}
		valueBytes := valueLength
		if valueType == 1 {
			valueBytes = valueLength * 2
		}
		valueEnd := valueStart + valueBytes
		if valueEnd > len(block) {
			return false
		}
		keyLower := strings.ToLower(key)
		if depth >= 2 && valueLength > 0 {
			raw := block[valueStart:valueEnd]
			if valueType == 1 {
				values[keyLower] = decodeUTF16Z(raw)
			}
		}
		childrenStart := align4(valueEnd)
		if childrenStart < len(block) {
			collectVSVersionStrings(block[childrenStart:], values, depth+1)
		}
		pos = align4(pos + length)
	}
	return len(values) > 0 || depth > 0
}

func readUTF16Z(data []byte, start int) (string, int) {
	if start < 0 || start >= len(data) {
		return "", -1
	}
	units := make([]uint16, 0)
	for i := start; i+1 < len(data); i += 2 {
		u := binary.LittleEndian.Uint16(data[i : i+2])
		if u == 0 {
			return string(utf16.Decode(units)), i + 2
		}
		units = append(units, u)
	}
	return "", -1
}

func decodeUTF16Z(data []byte) string {
	units := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		u := binary.LittleEndian.Uint16(data[i : i+2])
		if u == 0 {
			break
		}
		units = append(units, u)
	}
	return string(utf16.Decode(units))
}

func align4(v int) int {
	return (v + 3) &^ 3
}

func peVersionMatches(got, want string) bool {
	got = strings.TrimSpace(strings.TrimRight(got, "\x00"))
	if got == want {
		return true
	}
	if !strings.HasPrefix(got, want+".") {
		return false
	}
	for _, part := range strings.Split(strings.TrimPrefix(got, want+"."), ".") {
		if part != "0" {
			return false
		}
	}
	return true
}

func verifyELFRuntimeMetadata(data []byte, version string) bool {
	if len(data) < 64 || data[0] != 0x7f || data[1] != 'E' || data[2] != 'L' || data[3] != 'F' {
		return false
	}
	if data[4] != 2 || data[5] != 1 || binary.LittleEndian.Uint16(data[16:18]) != 3 || binary.LittleEndian.Uint16(data[18:20]) != 0x3e {
		return false
	}
	if _, err := elfExecutableRangesAt(bytes.NewReader(data), int64(len(data))); err != nil {
		return false
	}
	sectionOffset := int64(binary.LittleEndian.Uint64(data[40:48]))
	sectionEntrySize := int64(binary.LittleEndian.Uint16(data[58:60]))
	sectionCount := int64(binary.LittleEndian.Uint16(data[60:62]))
	stringIndex := int64(binary.LittleEndian.Uint16(data[62:64]))
	if sectionEntrySize < 64 || sectionCount <= 0 || stringIndex <= 0 || stringIndex >= sectionCount || sectionOffset < 0 || sectionOffset+sectionCount*sectionEntrySize > int64(len(data)) {
		return false
	}
	sectionHeader := func(i int64) (uint32, uint32, uint64, int64, int64, bool) {
		s := int(sectionOffset + i*sectionEntrySize)
		nameIndex := binary.LittleEndian.Uint32(data[s : s+4])
		sectionType := binary.LittleEndian.Uint32(data[s+4 : s+8])
		flags := binary.LittleEndian.Uint64(data[s+8 : s+16])
		offset := int64(binary.LittleEndian.Uint64(data[s+24 : s+32]))
		size := int64(binary.LittleEndian.Uint64(data[s+32 : s+40]))
		if offset < 0 || size < 0 || offset+size > int64(len(data)) {
			return 0, 0, 0, 0, 0, false
		}
		return nameIndex, sectionType, flags, offset, size, true
	}
	_, stringType, _, stringFileOffset, stringSize, ok := sectionHeader(stringIndex)
	if !ok || stringType != 3 || stringSize <= 0 {
		return false
	}
	stringTable := data[stringFileOffset : stringFileOffset+stringSize]
	sectionName := func(index uint32) string {
		if int64(index) >= int64(len(stringTable)) {
			return ""
		}
		rest := stringTable[index:]
		end := bytes.IndexByte(rest, 0)
		if end < 0 {
			return ""
		}
		return string(rest[:end])
	}
	for i := int64(1); i < sectionCount; i++ {
		nameIndex, sectionType, flags, offset, size, ok := sectionHeader(i)
		if !ok {
			return false
		}
		if sectionName(nameIndex) != ".rodata" {
			continue
		}
		if flags&0x4 != 0 || flags&0x2 == 0 || flags&0x1 != 0 || sectionType == 8 || size <= 0 {
			return false
		}
		return elfVersionMetadataMatches(data[offset:offset+size], version)
	}
	return false
}

func elfVersionMetadataMatches(section []byte, version string) bool {
	release, known := localSkinRuntimeReleases[version]
	if !known {
		return false
	}
	needle := []byte("v" + version + " @ ")
	license := []byte("GNU GPLv3\x00")
	search := 0
	for {
		found := bytes.Index(section[search:], needle)
		if found < 0 {
			return false
		}
		idx := search + found
		search = idx + 1
		if idx < len(license) || !bytes.Equal(section[idx-len(license):idx], license) {
			continue
		}
		tokenEnd := bytes.IndexByte(section[idx:], 0)
		if tokenEnd < 0 {
			continue
		}
		commit := string(section[idx+len(needle) : idx+tokenEnd])
		if commit != release.commit {
			continue
		}
		rest := section[idx+tokenEnd+1:]
		date, rest, ok := nextNulToken(rest)
		if !ok || date != release.date {
			continue
		}
		suite, rest, ok := nextNulToken(rest)
		if !ok || suite != "CSSHARP" {
			continue
		}
		author, rest, ok := nextNulToken(rest)
		if !ok || author != "Roflmuffin" {
			continue
		}
		product, _, ok := nextNulToken(rest)
		if !ok || !strings.EqualFold(product, "CounterStrikeSharp") {
			continue
		}
		return true
	}
}

func nextNulToken(data []byte) (string, []byte, bool) {
	end := bytes.IndexByte(data, 0)
	if end < 0 {
		return "", nil, false
	}
	return string(data[:end]), data[end+1:], true
}
