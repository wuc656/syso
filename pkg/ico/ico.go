package ico

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/wuc656/syso/pkg/common"
)

// Image represents a single icon image.
type Image struct {
	ID     int // ID must be set manually
	data   []byte
	offset int64
}

// Read copies image data to p.
func (i *Image) Read(p []byte) (int, error) {
	if i.offset >= int64(len(i.data)) {
		i.offset = 0 // reset offset for repeatable reads across multiple writes
		return 0, io.EOF
	}
	n := copy(p[:], i.data[i.offset:])
	i.offset += int64(n)
	return n, nil
}

// Size returns image's size.
func (i *Image) Size() int64 {
	return int64(len(i.data))
}

// Reset resets the read offset to the beginning of the image.
func (i *Image) Reset() {
	i.offset = 0
}

const (
	groupDirectorySize      = 6
	groupDirectoryEntrySize = 14
)

// Group represents an icon group.
type Group struct {
	dir     *directory
	entries []*directoryEntry
	Images  []*Image
	offset  int64
	buf     []byte
}

func (g *Group) bytes() ([]byte, error) {
	buf := new(bytes.Buffer)
	_, err := common.BinaryWriteTo(buf, &groupDirectory{
		Type:  1,
		Count: uint16(len(g.entries)),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to write icon group directory: %w", err)
	}
	for i, e := range g.entries {
		if g.Images[i].ID == 0 {
			return nil, fmt.Errorf("image #%d doesn't have an id", i)
		}
		_, err := common.BinaryWriteTo(buf, &groupDirectoryEntry{
			Width:      e.Width,
			Height:     e.Height,
			ColorCount: e.ColorCount,
			Reserved:   e.Reserved,
			Planes:     e.Planes,
			BitCount:   e.BitCount,
			BytesInRes: e.BytesInRes,
			ID:         uint16(g.Images[i].ID),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to write icon group directory entry #%d: %w", i, err)
		}
	}
	return buf.Bytes(), nil
}

func (g *Group) Read(p []byte) (int, error) {
	if g.offset == 0 || g.buf == nil {
		data, err := g.bytes()
		if err != nil {
			return 0, err
		}
		g.buf = data
	}
	if g.offset >= int64(len(g.buf)) {
		g.offset = 0 // reset for repeatable reads
		g.buf = nil
		return 0, io.EOF
	}
	n := copy(p, g.buf[g.offset:])
	g.offset += int64(n)
	return n, nil
}

// Size returns total byte size when g treated as a Blob.
func (g *Group) Size() int64 {
	return int64(groupDirectorySize + len(g.entries)*groupDirectoryEntrySize)
}

// Reset resets the read offset to the beginning of the group.
func (g *Group) Reset() {
	g.offset = 0
	g.buf = nil
}

// DecodeAll reads an ICO file from r and returns representation
// of the icon group.
func DecodeAll(r Reader) (*Group, error) {
	var d directory
	if err := binary.Read(r, binary.LittleEndian, &d); err != nil {
		return nil, fmt.Errorf("failed to read icon directory: %w", err)
	}
	if d.Reserved != 0 || d.Type != 1 || d.Count == 0 {
		return nil, errors.New("bad ICO file")
	}

	entries := make([]*directoryEntry, 0, d.Count)
	images := make([]*Image, 0, d.Count)
	for i := uint16(0); i < d.Count; i++ {
		var e directoryEntry
		if err := binary.Read(r, binary.LittleEndian, &e); err != nil {
			return nil, fmt.Errorf("failed to read icon directory entry #%d: %w", i, err)
		}
		entries = append(entries, &e)
		data, err := io.ReadAll(io.NewSectionReader(r, int64(e.ImageOffset), int64(e.BytesInRes)))
		if err != nil {
			return nil, fmt.Errorf("failed to read icon image #%d's data: %w", i, err)
		}
		images = append(images, &Image{
			data: data,
		})
	}

	return &Group{
		dir:     &d,
		entries: entries,
		Images:  images,
	}, nil
}
