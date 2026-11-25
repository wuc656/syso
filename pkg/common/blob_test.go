package common

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type badReader struct{}

func (*badReader) Read([]byte) (int, error) {
	return 0, errors.New("you cannot read from bad reader")
}

func TestNewBlob(t *testing.T) {
	for _, tc := range []struct {
		Reader io.Reader
		Size   int64
		Data   []byte
	}{
		{bytes.NewReader([]byte{}), 0, []byte{}},
		{bytes.NewReader([]byte("\x00\x00\x00\x00")), 4, []byte{0, 0, 0, 0}},
	} {
		b, err := NewBlob(tc.Reader)
		if err != nil {
			t.Fatal(err)
		}
		if size := b.Size(); size != tc.Size {
			t.Fatalf("wrong size; expected %d, got %d", tc.Size, size)
		}
		buf := make([]byte, tc.Size)
		n, err := b.Read(buf)
		if err != nil && err != io.EOF {
			t.Fatal(err)
		}
		if n != int(tc.Size) {
			t.Fatalf("wrong read length; expected %d, got %d", tc.Size, n)
		}
		if !bytes.Equal(buf, tc.Data) {
			t.Fatalf("wrong data; expected %+q, got %+q", tc.Data, buf)
		}

		// Verify EOF on subsequent read
		n2, err2 := b.Read(make([]byte, 10))
		if n2 != 0 || err2 != io.EOF {
			t.Fatalf("expected (0, io.EOF), got (%d, %v)", n2, err2)
		}

		// Verify repeatable read
		buf2 := make([]byte, tc.Size)
		n3, _ := b.Read(buf2)
		if n3 != int(tc.Size) || !bytes.Equal(buf2, tc.Data) {
			t.Fatalf("failed to re-read: expected %v, got %v", tc.Data, buf2)
		}
	}
}

func TestNewBlob_invalidReader(t *testing.T) {
	for _, tc := range []io.Reader{
		&badReader{},
	} {
		b, err := NewBlob(tc)
		if err == nil {
			t.Fatalf("expected failure for reader type %T, got no error", b)
		}
		if b != nil {
			t.Fatal("must not create dataBlob instance")
		}
	}
}
