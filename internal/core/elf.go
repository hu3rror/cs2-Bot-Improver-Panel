package core

import (
	"encoding/binary"
	"errors"
)

func elfExecutableRangesAt(r interface {
	ReadAt([]byte, int64) (int, error)
}, fileSize int64) ([]peRange, error) {
	if fileSize < 64 {
		return nil, errors.New("not an ELF file")
	}
	header, err := readExactAt(r, 0, 64)
	if err != nil {
		return nil, err
	}
	if header[0] != 0x7f || header[1] != 'E' || header[2] != 'L' || header[3] != 'F' {
		return nil, errors.New("not an ELF file")
	}
	if header[4] != 2 {
		return nil, errors.New("not a 64-bit ELF file")
	}
	if header[5] != 1 {
		return nil, errors.New("not a little-endian ELF file")
	}
	if binary.LittleEndian.Uint16(header[18:20]) != 0x3e {
		return nil, errors.New("not an x86-64 ELF file")
	}
	sectionOffset := int64(binary.LittleEndian.Uint64(header[40:48]))
	sectionEntrySize := int64(binary.LittleEndian.Uint16(header[58:60]))
	sectionCount := int64(binary.LittleEndian.Uint16(header[60:62]))
	if sectionEntrySize < 64 {
		return nil, errors.New("invalid ELF section table")
	}
	if sectionCount == 0 {
		return nil, errors.New("ELF file has no executable sections")
	}
	if sectionOffset < 0 || sectionOffset+sectionCount*sectionEntrySize > fileSize {
		return nil, errors.New("invalid ELF section table")
	}
	sectionData, err := readExactAt(r, sectionOffset, int(sectionCount*sectionEntrySize))
	if err != nil {
		return nil, err
	}
	ranges := make([]peRange, 0, sectionCount)
	for i := int64(0); i < sectionCount; i++ {
		s := int(i * sectionEntrySize)
		sectionType := binary.LittleEndian.Uint32(sectionData[s+4 : s+8])
		flags := binary.LittleEndian.Uint64(sectionData[s+8 : s+16])
		offset := int64(binary.LittleEndian.Uint64(sectionData[s+24 : s+32]))
		size := int64(binary.LittleEndian.Uint64(sectionData[s+32 : s+40]))
		if flags&0x4 == 0 || sectionType == 8 {
			continue
		}
		if size <= 0 || offset < 0 || offset+size > fileSize {
			continue
		}
		ranges = append(ranges, peRange{offset: offset, size: size})
	}
	if len(ranges) == 0 {
		return nil, errors.New("ELF file has no executable sections")
	}
	return ranges, nil
}
