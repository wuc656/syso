// Package coff provides COFF(Common Object File Format)-related
// functionalities.
package coff

import (
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/wuc656/syso/pkg/common"
)

// common errors
var (
	ErrSectionExists   = errors.New("section with given name already exists")
	ErrSectionNotFound = errors.New("section not found")
)

type rawFileHeader struct {
	Machine              uint16
	NumberOfSections     uint16
	TimeDateStamp        uint32
	PointerToSymbolTable uint32
	NumberOfSymbols      uint32
	SizeOfOptionalHeader uint16
	Characteristics      uint16
}

// File is a COFF file.
type File struct {
	arch            string
	machineType     uint16
	sections        []*section
	symbolsOffset   uint32
	strings         []*_string
	stringTable     map[string]*_string
	stringTableSize uint32
}

// Borrowed from akavel/rsrc
const (
	_IMAGE_REL_AMD64_ADDR32NB = 0x03
	_IMAGE_REL_I386_DIR32NB   = 0x07
	_IMAGE_REL_ARM64_ADDR32NB = 0x02
	_IMAGE_REL_ARM_ADDR32NB   = 0x02
)

// New returns newly created COFF file.
func New() *File {
	return &File{
		stringTable: make(map[string]*_string),
		arch:        "amd64",
		machineType: _IMAGE_REL_AMD64_ADDR32NB,
	}
}

func (f *File) Arch() string {
	return f.arch
}

func (f *File) characteristics() uint16 {
	switch f.arch {
	case "i386", "arm":
		return pe.IMAGE_FILE_32BIT_MACHINE
	default:
		return 0
	}
}

func (f *File) SetArch(architecture string) error {
	switch architecture {
	case "amd64":
		f.arch = "amd64"
		f.machineType = _IMAGE_REL_AMD64_ADDR32NB
	case "arm64":
		f.arch = "arm64"
		f.machineType = _IMAGE_REL_ARM64_ADDR32NB
	case "i386":
		f.arch = "i386"
		f.machineType = _IMAGE_REL_I386_DIR32NB
	case "arm":
		f.arch = "arm"
		f.machineType = _IMAGE_REL_ARM_ADDR32NB
	default:
		return fmt.Errorf("invalid architecture")
	}
	return nil
}

// AddSection adds section s to file.
func (f *File) AddSection(s Section) error {
	for _, sec := range f.sections {
		if sec.Name() == s.Name() {
			return ErrSectionExists
		}
	}
	f.sections = append(f.sections, &section{
		Section: s,
	})
	if len(s.Name()) > 8 {
		if _, ok := f.stringTable[s.Name()]; !ok {
			str := &_string{
				b: []byte(s.Name() + "\x00"), // null-terminated UTF-8 encoded string
			}
			f.strings = append(f.strings, str)
			f.stringTable[s.Name()] = str
		}
	}
	return nil
}

// Section finds a section by its name and returns it if found.
func (f *File) Section(name string) (Section, error) {
	for _, s := range f.sections {
		if s.Name() == name {
			return s.Section, nil
		}
	}
	return nil, ErrSectionNotFound
}

const (
	rawFileHeaderSize    = 20
	rawSectionHeaderSize = 40
	rawRelocationSize    = 10
	rawSymbolSize        = 18
)

func (f *File) freeze() {
	offset := uint32(rawFileHeaderSize)
	offset += uint32(rawSectionHeaderSize * len(f.sections))
	for _, s := range f.sections {
		s.dataOffset = offset
		offset += uint32(s.Size())
	}
	for _, s := range f.sections {
		s.relocationsOffset = offset
		offset += uint32(rawRelocationSize * len(s.Relocations()))
	}
	f.symbolsOffset = offset
	offset += uint32(rawSymbolSize * len(f.sections))
	offset += 4  // string table size
	so := offset // start offset of string table
	for _, s := range f.strings {
		s.offset = offset
		offset += uint32(len(s.b))
	}
	f.stringTableSize = offset - so + 4
}

// WriteTo writes COFF file data to w.
func (f *File) WriteTo(w io.Writer) (int64, error) {
	var written int64

	f.freeze()

	var fileMachine uint16 = pe.IMAGE_FILE_MACHINE_AMD64
	switch f.arch {
	case "i386":
		fileMachine = pe.IMAGE_FILE_MACHINE_I386
	case "arm64":
		fileMachine = pe.IMAGE_FILE_MACHINE_ARM64
	case "arm":
		fileMachine = pe.IMAGE_FILE_MACHINE_ARM
	}
	n, err := common.BinaryWriteTo(w, &rawFileHeader{
		Machine:              fileMachine,
		NumberOfSections:     uint16(len(f.sections)),
		PointerToSymbolTable: f.symbolsOffset,
		NumberOfSymbols:      uint32(len(f.sections)),
		Characteristics:      f.characteristics(),
	})
	if err != nil {
		return written, err
	}
	written += n

	for _, s := range f.sections {
		var name [8]byte
		if len(s.Name()) > 8 {
			copy(name[:], fmt.Sprintf("/%d", f.stringTable[s.Name()].offset))
		} else {
			copy(name[:], s.Name())
		}
		n, err := common.BinaryWriteTo(w, &rawSectionHeader{
			Name:                 name,
			SizeOfRawData:        uint32(s.Size()),
			PointerToRawData:     s.dataOffset,
			PointerToRelocations: s.relocationsOffset,
			NumberOfRelocations:  uint16(len(s.Relocations())),
			Characteristics:      0x40000040, // IMAGE_SCN_MEM_READ|IMAGE_SCN_CNT_INITIALIZED_DATA
		})
		if err != nil {
			return written, err
		}
		written += n
	}

	for _, s := range f.sections {
		n, err := s.WriteTo(w)
		if err != nil {
			return written, err
		}
		written += n
	}

	for i, s := range f.sections {
		for _, r := range s.Relocations() {
			n, err := common.BinaryWriteTo(w, &rawRelocation{
				VirtualAddress:   r.VirtualAddress(),
				SymbolTableIndex: uint32(i),
				Type:             f.machineType, // IMAGE_REL_I386_DIR32NB, etc..
			})
			if err != nil {
				return written, err
			}
			written += n
		}
	}

	for i, s := range f.sections {
		var name [8]byte
		if len(s.Name()) > 8 {
			binary.LittleEndian.PutUint32(name[4:], f.stringTable[s.Name()].offset)
		} else {
			copy(name[:], s.Name())
		}
		n, err := common.BinaryWriteTo(w, &rawSymbol{
			Name:          name,
			SectionNumber: uint16(i) + 1,
			StorageClass:  3, // IMAGE_SYM_CLASS_STATIC
		})
		if err != nil {
			return written, err
		}
		written += n
	}

	n, err = common.BinaryWriteTo(w, f.stringTableSize)
	if err != nil {
		return written, err
	}
	written += n
	for _, s := range f.strings {
		n, err := common.BinaryWriteTo(w, s.b)
		if err != nil {
			return written, err
		}
		written += n
	}

	return written, nil
}
