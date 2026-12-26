package syso

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wuc656/syso/pkg/coff"
)

func TestParseConfig_VersionInfos(t *testing.T) {
	jsonConf := `{
		"VersionInfos": [
			{
				"ID": 1,
				"Fixed": {
					"FileVersion": "1.0.0.1",
					"ProductVersion": "1.0.0.2"
				}
			},
			{
				"ID": 1,
				"Fixed": {
					"FileVersion": "2.0.0.1"
				}
			}
		]
	}`

	_, err := ParseConfig(strings.NewReader(jsonConf))
	if err == nil {
		t.Fatal("expected duplicate version info id error, got nil")
	}
}

func TestFileResource_ValidateIDRange(t *testing.T) {
	res := &FileResource{
		ID:   70000,
		Path: "test.ico",
	}
	if err := res.Validate(); err == nil {
		t.Fatal("expected error for id > 65535, got nil")
	}
}

func TestEmbedAllResources(t *testing.T) {
	manifestPath := filepath.Join(t.TempDir(), "app.manifest")
	if err := os.WriteFile(manifestPath, []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"></assembly>`), 0644); err != nil {
		t.Fatal(err)
	}

	c := coff.New()
	if err := EmbedIcon(c, &FileResource{ID: 1, Path: filepath.Join("testdata", "icon.ico")}); err != nil {
		t.Fatalf("EmbedIcon failed: %v", err)
	}
	if err := EmbedManifest(c, &FileResource{ID: 1, Path: manifestPath}); err != nil {
		t.Fatalf("EmbedManifest failed: %v", err)
	}

	viID := 1
	fileVer := "1.2.3.4"
	prodVer := "1.2.3.0"
	prodName := "syso-test"
	lang := "0409"
	charset := "04b0"
	vi := &VersionInfoResource{
		ID: &viID,
		Fixed: &VersionInfoFixed{
			FileVersion:    &fileVer,
			ProductVersion: &prodVer,
		},
		StringTables: []*VersionInfoStringTable{
			{
				Strings: &VersionInfoStrings{
					ProductName: &prodName,
				},
			},
		},
		Translations: []*VersionInfoTranslation{
			{
				Language: &lang,
				Charset:  &charset,
			},
		},
	}
	if err := EmbedVersionInfo(c, vi); err != nil {
		t.Fatalf("EmbedVersionInfo failed: %v", err)
	}

	var buf1, buf2 bytes.Buffer
	n1, err := c.WriteTo(&buf1)
	if err != nil {
		t.Fatalf("first WriteTo failed: %v", err)
	}
	if n1 <= 0 {
		t.Fatalf("expected positive written bytes, got %d", n1)
	}

	n2, err := c.WriteTo(&buf2)
	if err != nil {
		t.Fatalf("second WriteTo failed: %v", err)
	}
	if n1 != n2 || !bytes.Equal(buf1.Bytes(), buf2.Bytes()) {
		t.Fatalf("repeatable WriteTo mismatch: n1=%d, n2=%d", n1, n2)
	}
}
