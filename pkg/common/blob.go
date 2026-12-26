package common

import (
	"fmt"
	"io"
)

// Blob represents arbitrary data that can be embedded in an object file.
type Blob interface {
	io.Reader
	Size() int64
}

type dataBlob struct {
	data   []byte
	offset int64
}

// NewBlob creates a blob from r by reading all data from it.
func NewBlob(r io.Reader) (Blob, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}
	return &dataBlob{
		data: b,
	}, nil
}

// NewBytesBlob creates a Blob directly from byte slice without extra read calls.
func NewBytesBlob(b []byte) Blob {
	return &dataBlob{
		data: b,
	}
}

func (b *dataBlob) Read(p []byte) (int, error) {
	if b.offset >= int64(len(b.data)) {
		b.offset = 0 // reset offset so it can be re-read across multiple writes
		return 0, io.EOF
	}
	n := copy(p[:], b.data[b.offset:])
	b.offset += int64(n)
	return n, nil
}

func (b *dataBlob) Size() int64 {
	return int64(len(b.data))
}

// Reset resets the read offset to the beginning of the blob.
func (b *dataBlob) Reset() {
	b.offset = 0
}
