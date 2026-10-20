package coff

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"testing"
)

func TestNewFile(t *testing.T) {
	f := New()
	if f.Arch() != "amd64" {
		t.Fatalf("expected amd64, got %s", f.Arch())
	}
	if f.machineType != _IMAGE_REL_AMD64_ADDR32NB {
		t.Fatalf("expected AMD64 relocation type %d, got %d", _IMAGE_REL_AMD64_ADDR32NB, f.machineType)
	}

	buf := new(bytes.Buffer)
	if _, err := f.WriteTo(buf); err != nil {
		t.Fatal(err)
	}

	var header rawFileHeader
	if err := binary.Read(bytes.NewReader(buf.Bytes()), binary.LittleEndian, &header); err != nil {
		t.Fatal(err)
	}
	if header.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		t.Fatalf("expected machine %x, got %x", pe.IMAGE_FILE_MACHINE_AMD64, header.Machine)
	}
	if header.Characteristics != 0 {
		t.Fatalf("expected characteristics 0 for amd64, got %x", header.Characteristics)
	}
}

func TestSetArch(t *testing.T) {
	f := New()
	if err := f.SetArch("i386"); err != nil {
		t.Fatal(err)
	}
	if f.machineType != _IMAGE_REL_I386_DIR32NB {
		t.Fatalf("expected i386 relocation type %d, got %d", _IMAGE_REL_I386_DIR32NB, f.machineType)
	}

	buf := new(bytes.Buffer)
	if _, err := f.WriteTo(buf); err != nil {
		t.Fatal(err)
	}

	var header rawFileHeader
	if err := binary.Read(bytes.NewReader(buf.Bytes()), binary.LittleEndian, &header); err != nil {
		t.Fatal(err)
	}
	if header.Machine != pe.IMAGE_FILE_MACHINE_I386 {
		t.Fatalf("expected machine %x, got %x", pe.IMAGE_FILE_MACHINE_I386, header.Machine)
	}
	if header.Characteristics != pe.IMAGE_FILE_32BIT_MACHINE {
		t.Fatalf("expected characteristics %x, got %x", pe.IMAGE_FILE_32BIT_MACHINE, header.Characteristics)
	}
}
