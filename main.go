package main

import (
	"fmt"
	"log"
	"os"
)

const version = "0.2.0"

func usage() {
	fmt.Fprint(os.Stderr, `gvmemo — sync Garmin voice notes to your Mac over USB

Usage: gvmemo [command]

Running gvmemo with no command is the same as "gvmemo sync".

Commands:
  sync         Download new voice notes from the watch and transcribe them
  probe        Check that the watch is reachable over MTP and show what would sync
  status       Show sync state and pending items
  pending      List transcribed notes not yet consumed downstream (JSON)
  mark-synced  Mark notes as consumed: gvmemo mark-synced --all | <key>...
  connected    Exit 0 if a Garmin device is on USB, 1 otherwise
  version      Print version
`)
}

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	cmd := "sync"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "sync":
		err = runSyncLocked()
	case "probe":
		err = cmdProbe()
	case "status":
		err = cmdStatus()
	case "pending":
		err = cmdPending()
	case "mark-synced":
		err = cmdMarkSynced(args[1:])
	case "connected":
		if !usbPresent() {
			os.Exit(1)
		}
	case "version":
		fmt.Println(version)
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		log.Fatalf("gvmemo %s: %v", cmd, err)
	}
}
