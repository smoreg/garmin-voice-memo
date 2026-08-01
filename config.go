package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Config struct {
	WhisperBin   string `json:"whisper_bin,omitempty"`
	WhisperModel string `json:"whisper_model,omitempty"`
	// Language passed to whisper (e.g. "ru", "en"). Empty = autodetect.
	Language string `json:"language,omitempty"`
}

func appDir() string {
	if d := os.Getenv("GVMEMO_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "garmin-voice-memo")
}

func audioDir() string       { return filepath.Join(appDir(), "audio") }
func transcriptsDir() string { return filepath.Join(appDir(), "transcripts") }
func logsDir() string        { return filepath.Join(appDir(), "logs") }
func configPath() string     { return filepath.Join(appDir(), "config.json") }
func statePath() string      { return filepath.Join(appDir(), "state.json") }

func ensureDirs() error {
	for _, d := range []string{appDir(), audioDir(), transcriptsDir(), logsDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func loadConfig() Config {
	cfg := Config{}
	if data, err := os.ReadFile(configPath()); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	if cfg.WhisperModel == "" {
		cfg.WhisperModel = "small"
	}
	return cfg
}

// findTool resolves an executable: $PATH first, then common install locations
// (launchd runs agents with a minimal PATH that misses Homebrew).
func findTool(name string, extra ...string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	home, _ := os.UserHomeDir()
	candidates := append([]string{
		filepath.Join("/opt/homebrew/bin", name),
		filepath.Join("/usr/local/bin", name),
		filepath.Join(home, "bin", name),
	}, extra...)
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return c, nil
		}
	}
	return "", fmt.Errorf("%s not found (install it or add it to PATH)", name)
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// uniquePath returns p, or p with a numeric suffix if p already exists.
func uniquePath(p string) string {
	if !fileExists(p) {
		return p
	}
	ext := filepath.Ext(p)
	base := p[:len(p)-len(ext)]
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d%s", base, i, ext)
		if !fileExists(cand) {
			return cand
		}
	}
}

// tail returns the last n lines of s (for error reporting).
func tail(s string, n int) string {
	lines := splitLines(s)
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := ""
	for _, l := range lines {
		out += l + "\n"
	}
	return out
}
