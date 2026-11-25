package syso

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/wuc656/syso/pkg/coff"
	"github.com/wuc656/syso/pkg/common"
	"github.com/wuc656/syso/pkg/ico"
	"github.com/wuc656/syso/pkg/rsrc"
)

// FileResource represents a file resource that can be found at Path.
type FileResource struct {
	ID   int
	Name string
	Path string
}

// Validate returns an error if the resource is invalid.
func (r *FileResource) Validate() error {
	if r.Path == "" {
		return errors.New("no file path given")
	} else if r.ID == 0 && r.Name == "" {
		return errors.New("neither id nor name given")
	} else if r.ID != 0 && r.Name != "" {
		return errors.New("id and name cannot be set together")
	} else if r.ID < 0 || r.ID > 65535 {
		return fmt.Errorf("invalid id: %d (must be between 1 and 65535)", r.ID)
	}
	return nil
}

// Config is a syso config data.
type Config struct {
	Icons        []*FileResource
	Manifest     *FileResource
	VersionInfos []*VersionInfoResource
}

// ParseConfig reads JSON-formatted syso config from r and returns Config object.
func ParseConfig(r io.Reader) (*Config, error) {
	var c Config
	if err := json.NewDecoder(r).Decode(&c); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}
	for i, icon := range c.Icons {
		if err := icon.Validate(); err != nil {
			return nil, fmt.Errorf("failed to validate icon #%d: %w", i, err)
		}
		for j, icon2 := range c.Icons[:i] {
			if icon.ID != 0 && icon2.ID != 0 && icon2.ID == icon.ID {
				return nil, fmt.Errorf("icon #%d's id and icon #%d's id are same", i, j)
			} else if icon.Name != "" && icon2.Name != "" && icon2.Name == icon.Name {
				return nil, fmt.Errorf("icon #%d's name and icon #%d's name are same", i, j)
			}
		}
	}
	if c.Manifest != nil {
		if err := c.Manifest.Validate(); err != nil {
			return nil, fmt.Errorf("failed to validate manifest: %w", err)
		}
	}
	for i, vi := range c.VersionInfos {
		if err := vi.Validate(); err != nil {
			return nil, fmt.Errorf("failed to validate version info #%d: %w", i, err)
		}
		for j, vi2 := range c.VersionInfos[:i] {
			if vi.ID != nil && vi2.ID != nil && *vi.ID == *vi2.ID {
				return nil, fmt.Errorf("version info #%d's id and version info #%d's id are same", i, j)
			} else if vi.Name != nil && vi2.Name != nil && *vi.Name == *vi2.Name {
				return nil, fmt.Errorf("version info #%d's name and version info #%d's name are same", i, j)
			}
		}
	}
	return &c, nil
}

// EmbedIcon embeds an icon into c.
func EmbedIcon(c *coff.File, icon *FileResource) error {
	if err := icon.Validate(); err != nil {
		return fmt.Errorf("invalid icon: %w", err)
	}
	r, err := getOrCreateRSRCSection(c)
	if err != nil {
		return fmt.Errorf("failed to get or create .rsrc section: %w", err)
	}
	f, err := os.Open(icon.Path)
	if err != nil {
		return fmt.Errorf("failed to open icon file: %w", err)
	}
	defer f.Close()
	icons, err := ico.DecodeAll(f)
	if err != nil {
		return fmt.Errorf("failed to decode icon file: %w", err)
	}
	lastID := 1
	for i, img := range icons.Images {
		id, err := findPossibleID(r, lastID)
		if err != nil {
			return fmt.Errorf("failed to find resource ID for icon image #%d: %w", i, err)
		}
		img.ID = id
		lastID = id + 1
		if err := r.AddResourceByID(rsrc.IconResource, img.ID, img); err != nil {
			return fmt.Errorf("failed to add icon image #%d: %w", i, err)
		}
	}
	if icon.ID != 0 {
		err = r.AddResourceByID(rsrc.IconGroupResource, icon.ID, icons)
	} else {
		err = r.AddResourceByName(rsrc.IconGroupResource, icon.Name, icons)
	}
	if err != nil {
		return fmt.Errorf("failed to add icon group resource: %w", err)
	}
	return nil
}

// EmbedManifest embeds a manifest into c.
func EmbedManifest(c *coff.File, manifest *FileResource) error {
	if err := manifest.Validate(); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}
	r, err := getOrCreateRSRCSection(c)
	if err != nil {
		return fmt.Errorf("failed to get or create .rsrc section: %w", err)
	}
	f, err := os.Open(manifest.Path)
	if err != nil {
		return fmt.Errorf("failed to open manifest file: %w", err)
	}
	defer f.Close()
	b, err := common.NewBlob(f)
	if err != nil {
		return err
	}
	if manifest.ID != 0 {
		err = r.AddResourceByID(rsrc.ManifestResource, manifest.ID, b)
	} else {
		err = r.AddResourceByName(rsrc.ManifestResource, manifest.Name, b)
	}
	if err != nil {
		return fmt.Errorf("failed to add manifest resource: %w", err)
	}
	return nil
}

func getOrCreateRSRCSection(c *coff.File) (*rsrc.Section, error) {
	s, err := c.Section(".rsrc")
	if err != nil {
		if err == coff.ErrSectionNotFound {
			s = rsrc.New()
			if err := c.AddSection(s); err != nil {
				return nil, errors.New("failed to add new .rsrc section")
			}
		} else {
			return nil, fmt.Errorf("failed to get .rsrc section: %w", err)
		}
	}
	r, ok := s.(*rsrc.Section)
	if !ok {
		return nil, errors.New("the .rsrc section is not a valid rsrc section")
	}
	return r, nil
}

func findPossibleID(r *rsrc.Section, from int) (int, error) {
	for ; from <= 65535; from++ {
		if !r.ResourceIDExists(from) {
			return from, nil
		}
	}
	return 0, errors.New("no available resource id below 65536")
}
