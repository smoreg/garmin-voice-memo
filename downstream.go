package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Downstream integration: external note pipelines consume transcripts via
// `gvmemo pending` and acknowledge them with `gvmemo mark-synced`, so the
// brain_synced flag in state.json acts as their dedup cursor.

func usbPresent() bool {
	out, err := exec.Command("/usr/sbin/ioreg", "-p", "IOUSB", "-l").Output()
	if err != nil {
		return false
	}
	// Garmin USB vendor ID 0x091e as ioreg prints it (decimal).
	return strings.Contains(string(out), `"idVendor" = 2334`)
}

type pendingItem struct {
	Key          string `json:"key"`
	Filename     string `json:"filename"`
	DownloadedAt string `json:"downloaded_at"`
	Audio        string `json:"audio"`
	Transcript   string `json:"transcript"`
}

func cmdPending() error {
	st, err := loadState()
	if err != nil {
		return err
	}
	items := []pendingItem{}
	for key, r := range st.Files {
		if r.TranscriptPath == "" || r.BrainSynced {
			continue
		}
		items = append(items, pendingItem{
			Key:          key,
			Filename:     r.Filename,
			DownloadedAt: r.DownloadedAt.Format("2006-01-02T15:04:05Z07:00"),
			Audio:        filepath.Join(appDir(), r.AudioPath),
			Transcript:   filepath.Join(appDir(), r.TranscriptPath),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].DownloadedAt < items[j].DownloadedAt })
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(items)
}

func cmdMarkSynced(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: gvmemo mark-synced --all | <key>...")
	}
	st, err := loadState()
	if err != nil {
		return err
	}
	if args[0] == "--all" {
		for _, r := range st.Files {
			if r.TranscriptPath != "" {
				r.BrainSynced = true
			}
		}
	} else {
		for _, key := range args {
			r, ok := st.Files[key]
			if !ok {
				return fmt.Errorf("unknown key: %q", key)
			}
			r.BrainSynced = true
		}
	}
	return st.save()
}
