package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Config maps a configuration name to a database DSN.
type Config map[string]string

// defaultConfigPath is the configuration file name looked up next to the
// Markdown file and in the current directory.
const defaultConfigPath = "db.json"

// LoadConfig resolves the database configuration. When path is not empty (the
// user-provided -c value), only that file is read and a missing file is
// reported as "config <path> not found". Otherwise the first of these sources
// that exists is used as a whole, and the rest are not read:
//  1. a "db.json" section in markdown, which must be followed by a ```json code
//     fence holding the configuration. Only used when markdownPath is not empty.
//  2. the db.json file in the same folder as markdownPath. Only used when
//     markdownPath is not empty.
//  3. the db.json file in the current directory.
//
// If none exists, an empty Config is returned.
func LoadConfig(path, markdown, markdownPath string) (Config, error) {
	if path != "" {
		cfg, err := readConfigFile(path, false)
		if err != nil {
			return nil, err
		}
		return cfg, nil
	}
	if markdownPath != "" {
		cfg, found, err := configFromMarkdown(markdown)
		if err != nil {
			return nil, err
		}
		if found {
			return cfg, nil
		}
		cfg, err = readConfigFile(filepath.Join(filepath.Dir(markdownPath), defaultConfigPath), true)
		if err != nil {
			return nil, err
		}
		if cfg != nil {
			return cfg, nil
		}
	}
	cfg, err := readConfigFile(defaultConfigPath, true)
	if err != nil {
		return nil, err
	}
	if cfg != nil {
		return cfg, nil
	}
	return Config{}, nil
}

// readConfigFile reads and parses a JSON configuration file. When optional is
// true, a missing file returns a nil Config instead of an error.
func readConfigFile(path string, optional bool) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			if optional {
				return nil, nil
			}
			return nil, fmt.Errorf("config %s not found", path)
		}
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

// configFromMarkdown extracts the configuration from a "db.json" section of the
// Markdown file. The section is a "db.json" line followed by a ```json code
// fence. Lines inside any code fence are ignored, so a "db.json" example shown
// in a fenced block is not mistaken for a real one. found reports whether such
// a section exists.
func configFromMarkdown(markdown string) (Config, bool, error) {
	lines := strings.SplitAfter(markdown, "\n")
	inFence := false
	fenceLen := 0
	for i := range lines {
		trimmed := trimmedLine(lines[i])
		run := 0
		for run < len(trimmed) && trimmed[run] == '`' {
			run++
		}
		if inFence {
			// A fence only closes on a backtick run at least as long as
			// the one that opened it, with no info string.
			if run >= fenceLen && strings.TrimSpace(trimmed[run:]) == "" {
				inFence = false
			}
			continue
		}
		if run >= 3 {
			inFence = true
			fenceLen = run
			continue
		}
		if trimmed != defaultConfigPath {
			continue
		}
		if i+1 >= len(lines) || trimmedLine(lines[i+1]) != "```json" {
			return nil, true, errors.New(`config section "db.json" must be followed by a ` + "```json" + ` code fence`)
		}
		var content strings.Builder
		for j := i + 2; ; j++ {
			if j >= len(lines) {
				return nil, true, errors.New(`config section "db.json" has an unclosed ` + "```json" + ` code fence`)
			}
			if trimmedLine(lines[j]) == "```" {
				break
			}
			content.WriteString(lines[j])
		}
		var cfg Config
		if err := json.Unmarshal([]byte(content.String()), &cfg); err != nil {
			return nil, true, fmt.Errorf("parse config: %w", err)
		}
		return cfg, true, nil
	}
	return nil, false, nil
}

func trimmedLine(line string) string {
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
}
