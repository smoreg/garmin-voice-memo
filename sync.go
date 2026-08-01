package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func acquireLock() (func(), error) {
	p := filepath.Join(appDir(), ".lock")
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintf(f, "%d\n", os.Getpid())
			f.Close()
			return func() { os.Remove(p) }, nil
		}
		st, serr := os.Stat(p)
		if serr == nil && time.Since(st.ModTime()) > 2*time.Hour {
			os.Remove(p) // stale lock from a crashed run
			continue
		}
		break
	}
	return nil, fmt.Errorf("another sync is already running (lock: %s)", p)
}

func runSyncLocked() error {
	if err := ensureDirs(); err != nil {
		return err
	}
	unlock, err := acquireLock()
	if err != nil {
		return err
	}
	defer unlock()
	return runSync()
}

func scanWatch() ([]MTPFile, map[int]bool, error) {
	foldersOut, err := runMTP(3*time.Minute, "mtp-folders")
	if err != nil {
		return nil, nil, err
	}
	audioIDs := audioFolderIDs(parseMTPFolders(foldersOut))
	filesOut, err := runMTP(5*time.Minute, "mtp-files")
	if err != nil {
		return nil, nil, err
	}
	notes := selectVoiceNotes(parseMTPFiles(filesOut), audioIDs)
	return notes, audioIDs, nil
}

func runSync() error {
	cfg := loadConfig()
	st, err := loadState()
	if err != nil {
		return err
	}

	log.Printf("[%s] scanning watch over MTP...", time.Now().Format("2006-01-02 15:04:05"))
	notes, audioIDs, err := scanWatch()
	if err != nil {
		return err
	}
	if len(audioIDs) == 0 && len(notes) > 0 {
		log.Printf("warning: no audio folder found on device, considering every .wav file")
	}

	downloaded := 0
	for _, f := range notes {
		key := stateKey(f.Name, f.Size)
		if _, ok := st.Files[key]; ok {
			continue
		}
		dest := uniquePath(filepath.Join(audioDir(), f.Name))
		log.Printf("downloading %s (%d bytes)", f.Name, f.Size)
		if err := downloadFile(f.ID, dest); err != nil {
			log.Printf("  download failed: %v", err)
			continue
		}
		if st2, err := os.Stat(dest); err != nil || st2.Size() != f.Size {
			log.Printf("  download incomplete (got %v, want %d bytes), will retry next sync", fileSizeOrErr(dest), f.Size)
			os.Remove(dest)
			continue
		}
		sum, err := sha256File(dest)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(appDir(), dest)
		st.Files[key] = &FileRecord{
			Filename:     f.Name,
			Size:         f.Size,
			SHA256:       sum,
			DownloadedAt: time.Now(),
			AudioPath:    rel,
		}
		if err := st.save(); err != nil {
			return err
		}
		downloaded++
	}

	// Transcription pass covers both fresh downloads and files whose
	// transcription failed on a previous run.
	transcribed := 0
	for _, rec := range sortedRecords(st) {
		if rec.TranscriptPath != "" {
			continue
		}
		log.Printf("transcribing %s ...", rec.Filename)
		text, err := transcribe(cfg, filepath.Join(appDir(), rec.AudioPath))
		if err != nil {
			log.Printf("  %v", err)
			continue
		}
		path, err := writeTranscript(rec, text)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(appDir(), path)
		now := time.Now()
		rec.TranscriptPath = rel
		rec.TranscribedAt = &now
		if err := st.save(); err != nil {
			return err
		}
		transcribed++
	}

	log.Printf("sync done: %d downloaded, %d transcribed, %d notes tracked", downloaded, transcribed, len(st.Files))
	return nil
}

func sortedRecords(st *State) []*FileRecord {
	recs := make([]*FileRecord, 0, len(st.Files))
	for _, r := range st.Files {
		recs = append(recs, r)
	}
	sort.Slice(recs, func(i, j int) bool { return recs[i].Filename < recs[j].Filename })
	return recs
}

func fileSizeOrErr(p string) any {
	st, err := os.Stat(p)
	if err != nil {
		return err
	}
	return st.Size()
}

func cmdProbe() error {
	if err := ensureDirs(); err != nil {
		return err
	}
	if usbPresent() {
		log.Printf("USB: Garmin device detected (vendor 0x091e)")
	} else {
		log.Printf("USB: no Garmin device detected — plug the watch in first")
	}
	notes, audioIDs, err := scanWatch()
	if err != nil {
		return err
	}
	log.Printf("MTP: connection OK, voice-note folders found: %d", len(audioIDs))
	st, err := loadState()
	if err != nil {
		return err
	}
	newCount := 0
	for _, f := range notes {
		_, known := st.Files[stateKey(f.Name, f.Size)]
		mark := "already synced"
		if !known {
			mark = "NEW"
			newCount++
		}
		log.Printf("  %s (%d bytes) — %s", f.Name, f.Size, mark)
	}
	log.Printf("%d voice notes on watch, %d new", len(notes), newCount)
	return nil
}

func cmdStatus() error {
	st, err := loadState()
	if err != nil {
		return err
	}
	pendingTranscript, pendingBrain := 0, 0
	for _, r := range st.Files {
		if r.TranscriptPath == "" {
			pendingTranscript++
		}
		if !r.BrainSynced {
			pendingBrain++
		}
	}
	log.Printf("app dir:      %s", appDir())
	log.Printf("notes tracked:  %d", len(st.Files))
	log.Printf("awaiting transcription: %d", pendingTranscript)
	log.Printf("not yet in downstream sync (brain_synced=false): %d", pendingBrain)
	return nil
}
