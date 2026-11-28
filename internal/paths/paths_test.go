package paths_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Daybeam/ghost-driver/internal/paths"
)

func TestDataRoot_EnvSet(t *testing.T) {
	paths.ResetTestCache()
	t.Setenv("GHOST_STATE_DIR", "/custom/state")
	t.Setenv("GHOST_CONFIG_DIR", "")

	root, err := paths.DataRoot()
	if err != nil {
		t.Fatalf("DataRoot() with env set: unexpected error: %v", err)
	}
	if root != "/custom/state" {
		t.Errorf("DataRoot() = %q, want %q", root, "/custom/state")
	}
}

func TestConfigRoot_EnvSet(t *testing.T) {
	paths.ResetTestCache()
	t.Setenv("GHOST_STATE_DIR", "")
	t.Setenv("GHOST_CONFIG_DIR", "/custom/config")

	root, err := paths.ConfigRoot()
	if err != nil {
		t.Fatalf("ConfigRoot() with env set: unexpected error: %v", err)
	}
	if root != "/custom/config" {
		t.Errorf("ConfigRoot() = %q, want %q", root, "/custom/config")
	}
}

func TestDataRoot_ExeFallback(t *testing.T) {
	paths.ResetTestCache()
	t.Setenv("GHOST_STATE_DIR", "")
	t.Setenv("GHOST_CONFIG_DIR", "")

	root, err := paths.DataRoot()
	if err != nil {
		t.Fatalf("DataRoot(): unexpected error: %v", err)
	}
	// Should resolve to binary-relative memory dir
	exe, _ := os.Executable()
	expected := filepath.Join(filepath.Dir(exe), "memory")
	if root != expected {
		t.Errorf("DataRoot() = %q, want %q", root, expected)
	}
}

func TestConfigRoot_ExeFallback(t *testing.T) {
	paths.ResetTestCache()
	t.Setenv("GHOST_STATE_DIR", "")
	t.Setenv("GHOST_CONFIG_DIR", "")

	root, err := paths.ConfigRoot()
	if err != nil {
		t.Fatalf("ConfigRoot(): unexpected error: %v", err)
	}
	// Should resolve to binary dir (not memory/ subdir)
	exe, _ := os.Executable()
	expected := filepath.Dir(exe)
	if root != expected {
		t.Errorf("ConfigRoot() = %q, want %q", root, expected)
	}
}

func TestDataRootOrFail_EnvSet(t *testing.T) {
	paths.ResetTestCache()
	t.Setenv("GHOST_STATE_DIR", "/test/state")
	t.Setenv("GHOST_CONFIG_DIR", "")

	root := paths.DataRootOrFail()
	if root != "/test/state" {
		t.Errorf("DataRootOrFail() = %q, want %q", root, "/test/state")
	}
}

func TestConfigRootOrFail_EnvSet(t *testing.T) {
	paths.ResetTestCache()
	t.Setenv("GHOST_STATE_DIR", "")
	t.Setenv("GHOST_CONFIG_DIR", "/test/config")

	root := paths.ConfigRootOrFail()
	if root != "/test/config" {
		t.Errorf("ConfigRootOrFail() = %q, want %q", root, "/test/config")
	}
}
