package main

import (
	"fmt"
	"log"
	"os"
)

const version = "0.1.0"

func usage() {
	fmt.Fprint(os.Stderr, `gvmemo — sync Garmin voice notes to your Mac over USB

Usage: gvmemo <command>

Commands:
  probe            Check that the watch is reachable over MTP and show what would sync
  sync             Download new voice notes, transcribe them, update state
  status           Show sync state and pending items
  agent-tick       One background iteration (used by the LaunchAgent)
  install-agent    Install the launchd agent (auto-sync when the watch is plugged in)
  uninstall-agent  Remove the launchd agent
  version          Print version
`)
}

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "probe":
		err = cmdProbe()
	case "sync":
		err = runSyncLocked()
	case "status":
		err = cmdStatus()
	case "agent-tick":
		err = cmdAgentTick()
	case "install-agent":
		err = cmdInstallAgent()
	case "uninstall-agent":
		err = cmdUninstallAgent()
	case "version":
		fmt.Println(version)
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		log.Fatalf("gvmemo %s: %v", os.Args[1], err)
	}
}
