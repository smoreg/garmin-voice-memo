package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	agentLabel = "com.smoreg.gvmemo"
	// Garmin USB vendor ID 0x091e as ioreg prints it (decimal).
	garminVendorNeedle = `"idVendor" = 2334`
	maxSyncAttempts    = 3
)

func plistPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", agentLabel+".plist")
}

func usbPresent() bool {
	out, err := exec.Command("/usr/sbin/ioreg", "-p", "IOUSB", "-l").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), garminVendorNeedle)
}

// cmdAgentTick runs every StartInterval seconds. The session marker makes
// sync fire once per plug-in instead of hammering the watch while it charges:
// it is created when the watch appears and removed when the watch is gone.
func cmdAgentTick() error {
	if err := ensureDirs(); err != nil {
		return err
	}
	marker := filepath.Join(appDir(), ".device_session")
	if !usbPresent() {
		os.Remove(marker)
		return nil
	}
	content := ""
	if b, err := os.ReadFile(marker); err == nil {
		content = strings.TrimSpace(string(b))
	}
	if content == "done" {
		return nil
	}
	attempts, _ := strconv.Atoi(content)
	if attempts >= maxSyncAttempts {
		return nil // exhausted for this session; replug to retry
	}
	if err := os.WriteFile(marker, []byte(strconv.Itoa(attempts+1)), 0o644); err != nil {
		return err
	}
	if err := runSyncLocked(); err != nil {
		log.Printf("sync attempt %d/%d failed: %v", attempts+1, maxSyncAttempts, err)
		return nil // keep the agent healthy; next tick retries
	}
	return os.WriteFile(marker, []byte("done"), 0o644)
}

const plistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>agent-tick</string>
	</array>
	<key>StartInterval</key><integer>30</integer>
	<key>RunAtLoad</key><true/>
	<key>StandardOutPath</key><string>%s</string>
	<key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`

func cmdInstallAgent() error {
	if err := ensureDirs(); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	logFile := filepath.Join(logsDir(), "agent.log")
	plist := fmt.Sprintf(plistTemplate, agentLabel, exe, logFile, logFile)
	if err := os.MkdirAll(filepath.Dir(plistPath()), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(plistPath(), []byte(plist), 0o644); err != nil {
		return err
	}
	uid := os.Getuid()
	// Reload if already installed; bootout failure just means it wasn't loaded.
	exec.Command("/bin/launchctl", "bootout", fmt.Sprintf("gui/%d/%s", uid, agentLabel)).Run()
	out, err := exec.Command("/bin/launchctl", "bootstrap", fmt.Sprintf("gui/%d", uid), plistPath()).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl bootstrap: %v\n%s", err, out)
	}
	log.Printf("agent installed: %s", plistPath())
	log.Printf("it checks for the watch every 30s and syncs once per plug-in; log: %s", logFile)
	return nil
}

func cmdUninstallAgent() error {
	uid := os.Getuid()
	exec.Command("/bin/launchctl", "bootout", fmt.Sprintf("gui/%d/%s", uid, agentLabel)).Run()
	if err := os.Remove(plistPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	log.Printf("agent removed")
	return nil
}
