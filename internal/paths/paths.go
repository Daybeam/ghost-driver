package paths

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
)

var (
	dataRootOnce   sync.Once
	dataRoot       string
	dataRootErr    error

	configRootOnce sync.Once
	configRoot     string
	configRootErr  error
)

// ResetTestCache resets the sync.Once cache for isolated test runs.
// Only for use in tests.
func ResetTestCache() {
	dataRootOnce = sync.Once{}
	configRootOnce = sync.Once{}
}

// DataRoot returns the resolved data root directory.
// Resolution chain: GHOST_STATE_DIR > os.Executable() > XDG_DATA_HOME/ghost-driver > error
func DataRoot() (string, error) {
	dataRootOnce.Do(func() {
		dataRoot, dataRootErr = resolveDataRoot()
	})
	return dataRoot, dataRootErr
}

// DataRootOrFail returns the data root directory or panics/fails with a clear message.
func DataRootOrFail() string {
	root, err := DataRoot()
	if err != nil {
		log.Fatalf("[ghost-driver] FATAL: cannot resolve state directory: %v. Please set GHOST_STATE_DIR environment variable.", err)
	}
	return root
}

// ConfigRoot returns the resolved config root directory.
// Resolution chain: GHOST_CONFIG_DIR > os.Executable() > XDG_CONFIG_HOME/ghost-driver > error
func ConfigRoot() (string, error) {
	configRootOnce.Do(func() {
		configRoot, configRootErr = resolveConfigRoot()
	})
	return configRoot, configRootErr
}

// ConfigRootOrFail returns the config root directory or fails with a clear message.
func ConfigRootOrFail() string {
	root, err := ConfigRoot()
	if err != nil {
		log.Fatalf("[ghost-driver] FATAL: cannot resolve config directory: %v. Please set GHOST_CONFIG_DIR environment variable.", err)
	}
	return root
}

func resolveDataRoot() (string, error) {
	// 1. Environment variable
	if v := os.Getenv("GHOST_STATE_DIR"); v != "" {
		return v, nil
	}

	// 2. Binary-relative (os.Executable)
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "memory"), nil
	}

	// 3. XDG_DATA_HOME/ghost-driver or ~/.local/share/ghost-driver
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		return filepath.Join(dataHome, "ghost-driver"), nil
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "share", "ghost-driver"), nil
	}

	return "", errors.New("all resolution methods failed (no GHOST_STATE_DIR, os.Executable failed, no XDG_DATA_HOME, no home directory)")
}

func resolveConfigRoot() (string, error) {
	// 1. Environment variable
	if v := os.Getenv("GHOST_CONFIG_DIR"); v != "" {
		return v, nil
	}

	// 2. Binary-relative (os.Executable)
	if exe, err := os.Executable(); err == nil {
		return filepath.Dir(exe), nil
	}

	// 3. XDG_CONFIG_HOME/ghost-driver or ~/.config/ghost-driver
	if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
		return filepath.Join(configHome, "ghost-driver"), nil
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "ghost-driver"), nil
	}

	return "", errors.New("all resolution methods failed (no GHOST_CONFIG_DIR, os.Executable failed, no XDG_CONFIG_HOME, no home directory)")
}
