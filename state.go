package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

// State is the dedup ledger. A voice note is identified by filename+size as
// reported over MTP, so already-downloaded notes are never fetched again —
// even after they are moved or post-processed locally. sha256 is recorded
// after download for downstream pipelines. BrainSynced is reserved for an
// external note-sync integration and is never set by gvmemo itself.

type FileRecord struct {
	Filename       string     `json:"filename"`
	Size           int64      `json:"size"`
	SHA256         string     `json:"sha256,omitempty"`
	DownloadedAt   time.Time  `json:"downloaded_at"`
	AudioPath      string     `json:"audio_path"`
	TranscriptPath string     `json:"transcript_path,omitempty"`
	TranscribedAt  *time.Time `json:"transcribed_at,omitempty"`
	BrainSynced    bool       `json:"brain_synced"`
}

type State struct {
	Version int                    `json:"version"`
	Files   map[string]*FileRecord `json:"files"`
}

func stateKey(name string, size int64) string {
	return fmt.Sprintf("%s|%d", name, size)
}

func loadState() (*State, error) {
	st := &State{Version: 1, Files: map[string]*FileRecord{}}
	data, err := os.ReadFile(statePath())
	if os.IsNotExist(err) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, st); err != nil {
		return nil, fmt.Errorf("corrupt state file %s: %v", statePath(), err)
	}
	if st.Files == nil {
		st.Files = map[string]*FileRecord{}
	}
	return st, nil
}

func (s *State) save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := statePath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, statePath())
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
