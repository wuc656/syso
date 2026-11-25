package ico

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type badReader struct {
	blockRead bool
	data      []byte
	offset    int
}

func (r *badReader) Read(b []byte) (int, error) {
	if r.blockRead {
		return 0, errors.New("you cannot read from bad reader")
	}
	if r.offset == len(r.data) {
		return 0, io.EOF
	}
	n := copy(b, r.data[r.offset:])
	r.offset += n
	return n, nil
}

func (r *badReader) ReadAt(b []byte, offset int64) (int, error) {
	if r.blockRead {
		return 0, errors.New("you cannot read from bad reader")
	}
	if int(offset) >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(b, r.data[offset:])
	if n+r.offset == len(r.data) {
		return n, io.EOF
	}
	return n, nil
}

func TestDecodeAll(t *testing.T) {
	for _, tc := range []struct {
		Filename string
		Count    int
	}{
		{"icon.ico", 9},
	} {
		f, err := os.Open(filepath.Join("..", "..", "testdata", tc.Filename))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()

		g, err := DecodeAll(f)
		if err != nil {
			t.Fatal(err)
		}

		if len(g.entries) != tc.Count {
			t.Fatalf("wrong entries length; expected 9, got %d", len(g.entries))
		}
		if len(g.Images) != tc.Count {
			t.Fatalf("wrong images length; expected 9, got %d", len(g.Images))
		}

		for i, img := range g.Images {
			img.ID = i + 1
		}

		// Test small buffer reading on Group
		smallBuf := make([]byte, 5)
		totalRead := 0
		var collected []byte
		for {
			n, err := g.Read(smallBuf)
			if n > 0 {
				totalRead += n
				collected = append(collected, smallBuf[:n]...)
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("failed reading group in small chunks: %v", err)
			}
		}
		if int64(totalRead) != g.Size() {
			t.Fatalf("wrong group read size; expected %d, got %d", g.Size(), totalRead)
		}

		// Test repeatable read
		fullBuf := make([]byte, g.Size())
		n, err := io.ReadFull(g, fullBuf)
		if err != nil {
			t.Fatalf("failed repeatable read: %v", err)
		}
		if int64(n) != g.Size() || !bytes.Equal(fullBuf, collected) {
			t.Fatalf("repeatable read mismatch")
		}

		// Test image read and repeatable read
		img := g.Images[0]
		imgBuf, err := io.ReadAll(img)
		if err != nil {
			t.Fatal(err)
		}
		if int64(len(imgBuf)) != img.Size() {
			t.Fatalf("wrong image size; expected %d, got %d", img.Size(), len(imgBuf))
		}
		imgBuf2, err := io.ReadAll(img)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(imgBuf, imgBuf2) {
			t.Fatal("image re-read mismatch")
		}
	}
}

func TestDecodeAll_invalidReader(t *testing.T) {
	for _, tc := range []Reader{
		&badReader{blockRead: true},
		&badReader{data: []byte{0, 0, 0, 0, 0, 0}},
		&badReader{data: []byte{0, 0, 1, 0, 0, 0}},
		&badReader{data: []byte{0, 0, 1, 0, 1, 0}},
	} {
		if _, err := DecodeAll(tc); err == nil {
			t.Fatal("expected failure, got no error")
		}
	}
}
