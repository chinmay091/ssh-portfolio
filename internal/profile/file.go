package profile

import (
	"context"
	"fmt"
	"os"
)

// FileSource loads the profile from a local JSON file. It is used for
// local development and as a fallback when the HTTP source is unavailable.
type FileSource struct {
	Path string
}

// Load reads and parses the profile file.
func (f *FileSource) Load(_ context.Context) (*Profile, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, fmt.Errorf("profile: reading %s: %w", f.Path, err)
	}
	return Parse(data)
}
