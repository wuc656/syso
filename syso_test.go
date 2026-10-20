package syso

import (
	"strings"
	"testing"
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
