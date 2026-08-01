package main

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// MTP access is done by shelling out to the libmtp CLI tools
// (mtp-folders, mtp-files, mtp-getfile). Each invocation opens its own
// connection to the device; only one MTP client can talk to the watch at
// a time, so Garmin Express / OpenMTP / Android File Transfer must be closed.

type MTPFile struct {
	ID       int
	Name     string
	Size     int64
	ParentID int
	Filetype string
}

type MTPFolder struct {
	ID   int
	Name string
}

const mtpHint = "hint: make sure the watch is plugged in and no other MTP app is running (Garmin Express, OpenMTP, Android File Transfer)"

func runMTP(timeout time.Duration, tool string, args ...string) (string, error) {
	bin, err := findTool(tool)
	if err != nil {
		return "", fmt.Errorf("%v; install with: brew install libmtp", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	s := string(out)
	if ctx.Err() != nil {
		return s, fmt.Errorf("%s timed out after %s; %s", tool, timeout, mtpHint)
	}
	if err != nil {
		return s, fmt.Errorf("%s failed: %v\n%s%s", tool, err, tail(s, 12), mtpHint)
	}
	return s, nil
}

var (
	reFileID   = regexp.MustCompile(`^File ID:\s*(\d+)`)
	reFilename = regexp.MustCompile(`^\s*Filename:\s*(.+?)\s*$`)
	reFileSize = regexp.MustCompile(`^\s*File size[:\s]+(\d+)`)
	reParentID = regexp.MustCompile(`^\s*Parent ID:\s*(\d+)`)
	reFiletype = regexp.MustCompile(`^\s*Filetype:\s*(.+?)\s*$`)
	reFolder   = regexp.MustCompile(`^(\d+)\s+(\S.*?)\s*$`)
)

func parseMTPFiles(out string) []MTPFile {
	var files []MTPFile
	var cur *MTPFile
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if m := reFileID.FindStringSubmatch(line); m != nil {
			if cur != nil {
				files = append(files, *cur)
			}
			id, _ := strconv.Atoi(m[1])
			cur = &MTPFile{ID: id, ParentID: -1}
			continue
		}
		if cur == nil {
			continue
		}
		switch {
		case reFilename.MatchString(line):
			cur.Name = reFilename.FindStringSubmatch(line)[1]
		case reFileSize.MatchString(line):
			cur.Size, _ = strconv.ParseInt(reFileSize.FindStringSubmatch(line)[1], 10, 64)
		case reParentID.MatchString(line):
			cur.ParentID, _ = strconv.Atoi(reParentID.FindStringSubmatch(line)[1])
		case reFiletype.MatchString(line):
			cur.Filetype = reFiletype.FindStringSubmatch(line)[1]
		}
	}
	if cur != nil {
		files = append(files, *cur)
	}
	return files
}

func parseMTPFolders(out string) []MTPFolder {
	var folders []MTPFolder
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if m := reFolder.FindStringSubmatch(sc.Text()); m != nil {
			id, _ := strconv.Atoi(m[1])
			folders = append(folders, MTPFolder{ID: id, Name: m[2]})
		}
	}
	return folders
}

// voiceNoteFolderNames are folder names (lowercase) where Garmin watches
// keep voice recordings. fenix 8 uses "audio".
var voiceNoteFolderNames = map[string]bool{
	"audio":       true,
	"voice notes": true,
	"voicenotes":  true,
}

func audioFolderIDs(folders []MTPFolder) map[int]bool {
	ids := map[int]bool{}
	for _, f := range folders {
		if voiceNoteFolderNames[strings.ToLower(f.Name)] {
			ids[f.ID] = true
		}
	}
	return ids
}

// selectVoiceNotes picks .wav files inside known voice-note folders.
// If no such folder exists on the device, it falls back to every .wav file.
func selectVoiceNotes(files []MTPFile, audioIDs map[int]bool) []MTPFile {
	var notes []MTPFile
	for _, f := range files {
		if !strings.EqualFold(filepath.Ext(f.Name), ".wav") {
			continue
		}
		if len(audioIDs) == 0 || audioIDs[f.ParentID] {
			notes = append(notes, f)
		}
	}
	return notes
}

func downloadFile(id int, dest string) error {
	_, err := runMTP(10*time.Minute, "mtp-getfile", strconv.Itoa(id), dest)
	return err
}

func splitLines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}
