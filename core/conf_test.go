package core

import (
	"os"
	"path/filepath"
	"testing"
)

func chdirTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })
	return dir
}

func TestLoadConfigUsesGivenPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "other.json")
	if err := os.WriteFile(path, []byte(`{"db-sqlite":"sqlite://other.db"}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path, "db.json\n```json\n{\"db-sqlite\":\"sqlite://markdown.db\"}\n```\n", filepath.Join(dir, "todos.md"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg["db-sqlite"] != "sqlite://other.db" {
		t.Fatalf("db-sqlite = %q, want sqlite://other.db", cfg["db-sqlite"])
	}
}

func TestLoadConfigReportsMissingGivenPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	_, err := LoadConfig(path, "", "")
	if err == nil {
		t.Fatal("LoadConfig accepted a missing config path")
	}
	if err.Error() != "config "+path+" not found" {
		t.Fatalf("error = %q, want config %s not found", err, path)
	}
}

func TestLoadConfigReadsMarkdownDBJSONSection(t *testing.T) {
	markdown := "# Todos\n\ndb.json\n```json\n{\"db-sqlite\":\"sqlite://markdown.db\"}\n```\n\ndb=db-sqlite|name=get\n```sql\nSELECT 1\n```\n"
	chdirTemp(t)

	cfg, err := LoadConfig("", markdown, "todos.md")
	if err != nil {
		t.Fatal(err)
	}
	if cfg["db-sqlite"] != "sqlite://markdown.db" {
		t.Fatalf("db-sqlite = %q, want sqlite://markdown.db", cfg["db-sqlite"])
	}
}

func TestLoadConfigIgnoresMarkdownDBJSONInsideExampleFences(t *testing.T) {
	markdown := "```markdown\ndb.json\n```json\n{\"db-sqlite\":\"sqlite://ignored.db\"}\n```\n```\n"
	dir := chdirTemp(t)
	if err := os.WriteFile(filepath.Join(dir, defaultConfigPath), []byte(`{"db-sqlite":"sqlite://default.db"}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig("", markdown, "todos.md")
	if err != nil {
		t.Fatal(err)
	}
	if cfg["db-sqlite"] != "sqlite://default.db" {
		t.Fatalf("db-sqlite = %q, want sqlite://default.db", cfg["db-sqlite"])
	}
}

func TestLoadConfigMarkdownFolderBeatsCurrentDirectory(t *testing.T) {
	cwd := chdirTemp(t)
	mdDir := filepath.Join(cwd, "notes")
	if err := os.Mkdir(mdDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mdDir, defaultConfigPath), []byte(`{"db-sqlite":"sqlite://folder.db"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, defaultConfigPath), []byte(`{"db-sqlite":"sqlite://cwd.db","db-redis":"redis://cwd"}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig("", "", filepath.Join("notes", "todos.md"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg["db-sqlite"] != "sqlite://folder.db" {
		t.Fatalf("db-sqlite = %q, want sqlite://folder.db", cfg["db-sqlite"])
	}
	if _, ok := cfg["db-redis"]; ok {
		t.Fatalf("cfg = %v, want current directory db.json not read", cfg)
	}
}

func TestLoadConfigMarkdownSectionBeatsFolderFile(t *testing.T) {
	dir := chdirTemp(t)
	if err := os.WriteFile(filepath.Join(dir, defaultConfigPath), []byte(`{"db-sqlite":"sqlite://file.db"}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig("", "db.json\n```json\n{\"db-sqlite\":\"sqlite://markdown.db\"}\n```\n", "todos.md")
	if err != nil {
		t.Fatal(err)
	}
	if cfg["db-sqlite"] != "sqlite://markdown.db" {
		t.Fatalf("db-sqlite = %q, want sqlite://markdown.db", cfg["db-sqlite"])
	}
}

func TestLoadConfigFallsBackToDefaultConfigPath(t *testing.T) {
	dir := chdirTemp(t)
	if err := os.WriteFile(filepath.Join(dir, defaultConfigPath), []byte(`{"db-sqlite":"sqlite://default.db"}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg["db-sqlite"] != "sqlite://default.db" {
		t.Fatalf("db-sqlite = %q, want sqlite://default.db", cfg["db-sqlite"])
	}
}

func TestLoadConfigWithoutAnySourceReturnsEmptyConfig(t *testing.T) {
	chdirTemp(t)

	cfg, err := LoadConfig("", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg) != 0 {
		t.Fatalf("cfg = %v, want empty", cfg)
	}
}

func TestFindQueryReportsConnectionNotFound(t *testing.T) {
	_, err := FindQuery("db=dev|name=get\n```sql\nSELECT 1\n```\n", "get", Config{})
	if err == nil || err.Error() != `connection "dev" is not configured` {
		t.Fatalf("error = %v, want connection \"dev\" is not configured", err)
	}
}
