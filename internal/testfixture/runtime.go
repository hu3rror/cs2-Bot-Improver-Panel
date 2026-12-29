package testfixture

import (
	"encoding/binary"
	"unicode/utf16"
)

func utf16le(s string) []byte {
	units := utf16.Encode([]rune(s))
	out := make([]byte, 0, len(units)*2)
	for _, u := range units {
		out = append(out, byte(u), byte(u>>8))
	}
	return out
}

func align4(v int) int {
	return (v + 3) &^ 3
}

func versionNode(key string, value []byte, valueLength int, valueType int, children []byte) []byte {
	keyBytes := append(utf16le(key), 0, 0)
	headerSpace := align4(6 + len(keyBytes))
	childrenStart := align4(headerSpace + len(value))
	total := childrenStart + len(children)
	out := make([]byte, total)
	binary.LittleEndian.PutUint16(out[0:2], uint16(total))
	binary.LittleEndian.PutUint16(out[2:4], uint16(valueLength))
	binary.LittleEndian.PutUint16(out[4:6], uint16(valueType))
	copy(out[6:], keyBytes)
	copy(out[headerSpace:], value)
	copy(out[childrenStart:], children)
	return out
}

func versionStringNode(key, value string) []byte {
	raw := append(utf16le(value), 0, 0)
	return versionNode(key, raw, len([]rune(value))+1, 1, nil)
}

func BuildVersionInfo(product, version string) []byte {
	strNodes := versionStringNode("ProductName", product)
	strNodes = append(strNodes, versionStringNode("FileDescription", product)...)
	strNodes = append(strNodes, versionStringNode("OriginalFilename", product+".dll")...)
	strNodes = append(strNodes, versionStringNode("FileVersion", version)...)
	strNodes = append(strNodes, versionStringNode("ProductVersion", version)...)
	table := versionNode("040904b0", nil, 0, 1, strNodes)
	sfi := versionNode("StringFileInfo", nil, 0, 1, table)

	var fixed [52]byte
	binary.LittleEndian.PutUint32(fixed[0:4], 0xFEEF04BD)
	binary.LittleEndian.PutUint32(fixed[4:8], 0x00010000)
	parts := [4]uint16{1, 0, 381, 0}
	if version != "" {
		var nums [4]uint16
		idx := 0
		cur := 0
		for i := 0; i <= len(version); i++ {
			if i == len(version) || version[i] == '.' {
				if idx < 4 {
					nums[idx] = uint16(cur)
					idx++
				}
				cur = 0
			} else if version[i] >= '0' && version[i] <= '9' {
				cur = cur*10 + int(version[i]-'0')
			}
		}
		parts = nums
	}
	ms := uint32(parts[0])<<16 | uint32(parts[1])
	ls := uint32(parts[2])<<16 | uint32(parts[3])
	binary.LittleEndian.PutUint32(fixed[8:12], ms)
	binary.LittleEndian.PutUint32(fixed[12:16], ls)
	binary.LittleEndian.PutUint32(fixed[16:20], ms)
	binary.LittleEndian.PutUint32(fixed[20:24], ls)
	binary.LittleEndian.PutUint32(fixed[24:28], 0x3f)
	binary.LittleEndian.PutUint32(fixed[28:32], 0)
	binary.LittleEndian.PutUint32(fixed[32:36], 0x40004)
	binary.LittleEndian.PutUint32(fixed[36:40], 1)
	binary.LittleEndian.PutUint32(fixed[40:44], 0)
	return versionNode("VS_VERSION_INFO", fixed[:], 52, 0, sfi)
}

func buildResourceSection(versionInfo []byte) []byte {
	const blobOffset = 0x58
	rsrc := make([]byte, blobOffset)
	writeDir := func(off int, entries int) {
		binary.LittleEndian.PutUint16(rsrc[off+12:off+14], 0)
		binary.LittleEndian.PutUint16(rsrc[off+14:off+16], uint16(entries))
	}
	writeEntry := func(off int, id uint32, target uint32) {
		binary.LittleEndian.PutUint32(rsrc[off:off+4], id)
		binary.LittleEndian.PutUint32(rsrc[off+4:off+8], target)
	}
	writeDir(0, 1)
	writeEntry(16, 16, 0x80000000|0x18)
	writeDir(0x18, 1)
	writeEntry(0x18+16, 1, 0x80000000|0x30)
	writeDir(0x30, 1)
	writeEntry(0x30+16, 0x409, 0x48)
	binary.LittleEndian.PutUint32(rsrc[0x48:0x4c], 0x2000+blobOffset)
	binary.LittleEndian.PutUint32(rsrc[0x4c:0x50], uint32(len(versionInfo)))
	return append(rsrc, versionInfo...)
}

func WindowsRuntime(product, version string) []byte {
	versionInfo := BuildVersionInfo(product, version)
	rsrc := buildResourceSection(versionInfo)
	const (
		peOff      = 0x80
		optSize    = 0xF0
		textRaw    = 0x200
		rsrcRaw    = 0x400
		textRVA    = 0x1000
		rsrcRVA    = 0x2000
		sectionOff = peOff + 4 + 20 + optSize
	)
	text := []byte{0xC3, 0x90, 0x90, 0x90}
	data := make([]byte, rsrcRaw+align4(len(rsrc)))
	copy(data[textRaw:], text)
	copy(data[rsrcRaw:], rsrc)
	data[0], data[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(data[0x3c:0x40], peOff)
	copy(data[peOff:peOff+4], []byte{'P', 'E', 0, 0})
	coff := peOff + 4
	binary.LittleEndian.PutUint16(data[coff:coff+2], 0x8664)
	binary.LittleEndian.PutUint16(data[coff+2:coff+4], 2)
	binary.LittleEndian.PutUint16(data[coff+16:coff+18], optSize)
	opt := coff + 20
	binary.LittleEndian.PutUint16(data[opt:opt+2], 0x20b)
	binary.LittleEndian.PutUint32(data[opt+56:opt+60], uint32(len(data)))
	binary.LittleEndian.PutUint32(data[opt+60:opt+64], 0x400)
	binary.LittleEndian.PutUint32(data[opt+108:opt+112], 16)
	binary.LittleEndian.PutUint32(data[opt+112+16:opt+112+20], rsrcRVA)
	binary.LittleEndian.PutUint32(data[opt+112+20:opt+112+24], uint32(len(rsrc)))
	writeSection := func(off int, name string, vsize, va, rawSize, rawPtr uint32, chars uint32) {
		copy(data[off:off+8], []byte(name))
		binary.LittleEndian.PutUint32(data[off+8:off+12], vsize)
		binary.LittleEndian.PutUint32(data[off+12:off+16], va)
		binary.LittleEndian.PutUint32(data[off+16:off+20], rawSize)
		binary.LittleEndian.PutUint32(data[off+20:off+24], rawPtr)
		binary.LittleEndian.PutUint32(data[off+36:off+40], chars)
	}
	writeSection(sectionOff, ".text", uint32(len(text)), textRVA, uint32(len(text)), textRaw, 0x60000020)
	writeSection(sectionOff+40, ".rsrc", uint32(len(rsrc)), rsrcRVA, uint32(align4(len(rsrc))), rsrcRaw, 0x40000040)
	return data
}

func LinuxRuntime(product, version string) []byte {
	const sectionTable = 64
	const sectionEntrySize = 64
	const sectionCount = 4
	const codeOffset = 0x180
	const rodataOffset = 0x190
	rodata := []byte("GNU GPLv3\x00v" + version + " @ 832d389\x00Nov 24 2026 09:32:02\x00CSSHARP\x00Roflmuffin\x00" + product + "\x00")
	shstrtabOffset := align4(rodataOffset + len(rodata))
	shstrtab := []byte("\x00.text\x00.rodata\x00.shstrtab\x00")
	data := make([]byte, shstrtabOffset+len(shstrtab))
	copy(data[codeOffset:], []byte{0xC3, 0x90, 0x90, 0x90})
	copy(data[rodataOffset:], rodata)
	copy(data[shstrtabOffset:], shstrtab)
	copy(data[0:4], []byte{0x7f, 'E', 'L', 'F'})
	data[4] = 2
	data[5] = 1
	data[6] = 1
	binary.LittleEndian.PutUint16(data[16:18], 3)
	binary.LittleEndian.PutUint16(data[18:20], 0x3e)
	binary.LittleEndian.PutUint32(data[20:24], 1)
	binary.LittleEndian.PutUint64(data[40:48], uint64(sectionTable))
	binary.LittleEndian.PutUint16(data[52:54], 64)
	binary.LittleEndian.PutUint16(data[58:60], uint16(sectionEntrySize))
	binary.LittleEndian.PutUint16(data[60:62], uint16(sectionCount))
	binary.LittleEndian.PutUint16(data[62:64], 3)
	writeSection := func(off int, name uint32, secType uint32, flags uint64, offset uint64, size uint64) {
		binary.LittleEndian.PutUint32(data[off:off+4], name)
		binary.LittleEndian.PutUint32(data[off+4:off+8], secType)
		binary.LittleEndian.PutUint64(data[off+8:off+16], flags)
		binary.LittleEndian.PutUint64(data[off+24:off+32], offset)
		binary.LittleEndian.PutUint64(data[off+32:off+40], size)
		binary.LittleEndian.PutUint64(data[off+48:off+56], 1)
	}
	writeSection(sectionTable, 0, 0, 0, 0, 0)
	writeSection(sectionTable+sectionEntrySize, 1, 1, 0x6, codeOffset, 4)
	writeSection(sectionTable+2*sectionEntrySize, 7, 1, 0x2, rodataOffset, uint64(len(rodata)))
	writeSection(sectionTable+3*sectionEntrySize, 15, 3, 0, uint64(shstrtabOffset), uint64(len(shstrtab)))
	return data
}
