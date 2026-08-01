package main

import "testing"

const sampleFiles = `libmtp version: 1.1.23

Listing File Information on Device with name: fenix 8
File ID: 58
   Filename: 2026-08-01_10-52-03.wav
   File size 1234567 (0x000000000012D687) bytes
   Parent ID: 10
   Storage ID: 0x00010001
   Filetype: RIFF WAVE file
File ID: 59
   Filename: track.mp3
   File size 999 (0x00000000000003E7) bytes
   Parent ID: 22
   Storage ID: 0x00010001
   Filetype: ISO MPEG-1 Audio Layer 3
File ID: 60
   Filename: note2.WAV
   File size 42 (0x000000000000002A) bytes
   Parent ID: 10
   Storage ID: 0x00010001
   Filetype: RIFF WAVE file
`

const sampleFolders = `Attempting to connect device(s)
Storage: Internal Storage
10	audio
22	    Music
31	    GARMIN
`

func TestParseMTPFiles(t *testing.T) {
	files := parseMTPFiles(sampleFiles)
	if len(files) != 3 {
		t.Fatalf("want 3 files, got %d: %+v", len(files), files)
	}
	f := files[0]
	if f.ID != 58 || f.Name != "2026-08-01_10-52-03.wav" || f.Size != 1234567 || f.ParentID != 10 {
		t.Errorf("unexpected first file: %+v", f)
	}
}

func TestParseMTPFolders(t *testing.T) {
	folders := parseMTPFolders(sampleFolders)
	if len(folders) != 3 {
		t.Fatalf("want 3 folders, got %d: %+v", len(folders), folders)
	}
	if folders[0].ID != 10 || folders[0].Name != "audio" {
		t.Errorf("unexpected first folder: %+v", folders[0])
	}
}

func TestSelectVoiceNotes(t *testing.T) {
	files := parseMTPFiles(sampleFiles)
	audioIDs := audioFolderIDs(parseMTPFolders(sampleFolders))

	notes := selectVoiceNotes(files, audioIDs)
	if len(notes) != 2 {
		t.Fatalf("want 2 voice notes, got %d: %+v", len(notes), notes)
	}
	for _, n := range notes {
		if n.ParentID != 10 {
			t.Errorf("note outside audio folder selected: %+v", n)
		}
	}

	// No audio folder on device -> fall back to every .wav.
	fallback := selectVoiceNotes(files, map[int]bool{})
	if len(fallback) != 2 {
		t.Fatalf("fallback: want 2 wav files, got %d", len(fallback))
	}
}

func TestStateKey(t *testing.T) {
	if stateKey("a.wav", 10) == stateKey("a.wav", 11) {
		t.Error("size must be part of the dedup key")
	}
}
