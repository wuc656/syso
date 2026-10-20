package rsrc

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/wuc656/syso/pkg/common"
	"github.com/wuc656/syso/pkg/ico"
)

func TestAddIconByName(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "testdata", "golang.ico"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	icons, err := ico.DecodeAll(f)
	if err != nil {
		t.Fatal(err)
	}

	r := New()
	if err := r.AddResourceByName(IconResource, "ICON", icons.Images[0]); err != nil {
		t.Fatal(err)
	}

	b := new(bytes.Buffer)
	n, err := r.WriteTo(b)
	if err != nil {
		t.Fatal(err)
	}
	if n != int64(r.Size()) {
		t.Fatalf("expected written size %d == r.Size() %d", n, r.Size())
	}
	t.Logf("wrote %d bytes", n)
}

func TestDeterministicMultipleNamedResources(t *testing.T) {
	r1 := New()
	if err := r1.AddResourceByName(ManifestResource, "Z_NAME", common.NewBytesBlob([]byte("test1"))); err != nil {
		t.Fatal(err)
	}
	if err := r1.AddResourceByName(ManifestResource, "A_NAME", common.NewBytesBlob([]byte("test22"))); err != nil {
		t.Fatal(err)
	}

	b1 := new(bytes.Buffer)
	if _, err := r1.WriteTo(b1); err != nil {
		t.Fatal(err)
	}

	r2 := New()
	if err := r2.AddResourceByName(ManifestResource, "A_NAME", common.NewBytesBlob([]byte("test22"))); err != nil {
		t.Fatal(err)
	}
	if err := r2.AddResourceByName(ManifestResource, "Z_NAME", common.NewBytesBlob([]byte("test1"))); err != nil {
		t.Fatal(err)
	}

	b2 := new(bytes.Buffer)
	if _, err := r2.WriteTo(b2); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(b1.Bytes(), b2.Bytes()) {
		t.Fatalf("resource section output is non-deterministic for multiple named entries")
	}
}
