package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func whisperPath(cfg Config) (string, error) {
	if p := os.Getenv("GVMEMO_WHISPER"); p != "" {
		return p, nil
	}
	if cfg.WhisperBin != "" {
		return cfg.WhisperBin, nil
	}
	home, _ := os.UserHomeDir()
	return findTool("whisper",
		filepath.Join(home, "Library", "Python", "3.12", "bin", "whisper"),
		filepath.Join(home, "Library", "Python", "3.11", "bin", "whisper"),
	)
}

func transcribe(cfg Config, wavPath string) (string, error) {
	bin, err := whisperPath(cfg)
	if err != nil {
		return "", fmt.Errorf("%v; install with: pip install openai-whisper", err)
	}
	tmp, err := os.MkdirTemp("", "gvmemo-whisper-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)

	args := []string{wavPath, "--model", cfg.WhisperModel, "--output_format", "txt", "--output_dir", tmp}
	if cfg.Language != "" {
		args = append(args, "--language", cfg.Language)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("whisper failed: %v\n%s", err, tail(string(out), 10))
	}
	txts, _ := filepath.Glob(filepath.Join(tmp, "*.txt"))
	if len(txts) == 0 {
		return "", errors.New("whisper produced no output file")
	}
	data, err := os.ReadFile(txts[0])
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// writeTranscript stores the text as a small markdown file with frontmatter,
// so downstream pipelines can match it back to the audio by name and hash.
func writeTranscript(rec *FileRecord, text string) (string, error) {
	base := strings.TrimSuffix(rec.Filename, filepath.Ext(rec.Filename))
	path := uniquePath(filepath.Join(transcriptsDir(), base+".md"))
	body := fmt.Sprintf(`---
source: %s
size: %d
sha256: %s
downloaded: %s
---

%s
`, rec.Filename, rec.Size, rec.SHA256, rec.DownloadedAt.Format(time.RFC3339), text)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
