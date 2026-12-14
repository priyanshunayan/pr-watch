package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const agent = "com.github.priyanshunayan.pr-watch"

var dir, plist, domain string

func notify(title, subtitle, body string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	helper := filepath.Join(home, "Applications", "PR Watch.app", "Contents", "MacOS", "PRWatch")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, helper, title, subtitle, body)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func loaded() bool { return exec.Command("launchctl", "print", domain+"/"+agent).Run() == nil }
func stop() error {
	if loaded() {
		if err := exec.Command("launchctl", "bootout", domain+"/"+agent).Run(); err != nil {
			return err
		}
	}
	if err := os.Remove(plist); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
func escape(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}
func setup() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	gh, err := exec.LookPath("gh")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(plist), 0755); err != nil {
		return err
	}
	if err = scan(true); err != nil {
		return err
	}
	if err = stop(); err != nil {
		return err
	}
	config := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>poll</string></array>
<key>EnvironmentVariables</key><dict>
<key>PATH</key><string>%s:/usr/bin:/bin:/usr/sbin:/sbin</string>
<key>GH_PROMPT_DISABLED</key><string>1</string>
</dict>
<key>StartInterval</key><integer>60</integer>
<key>RunAtLoad</key><true/>
<key>StandardErrorPath</key><string>%s/errors.log</string>
</dict></plist>`, agent, escape(exe), escape(filepath.Dir(gh)), escape(dir))
	if err = os.WriteFile(plist, []byte(config), 0600); err != nil {
		return err
	}
	cmd := exec.Command("launchctl", "bootstrap", domain, plist)
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		return err
	}
	fmt.Println("Monitoring every minute. Allow PR Watch notifications in System Settings.")
	return notify("PR Watch", "Monitoring enabled", "You'll hear when checks finish.")
}
func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(home, "Library", "Application Support", "pr-watch")
	plist = filepath.Join(home, "Library", "LaunchAgents", agent+".plist")
	domain = fmt.Sprintf("gui/%d", os.Getuid())
	action := "status"
	if len(os.Args) > 1 {
		action = os.Args[1]
	}
	switch action {
	case "setup", "start":
		return setup()
	case "stop":
		return stop()
	case "poll":
		return scan(true)
	case "status":
		fmt.Println("Monitoring:", loaded())
		return scan(false)
	case "test":
		return notify("PR Watch", "Test notification", "Notifications are working.")
	case "help", "--help", "-h":
		fmt.Println("gh pr-watch [setup|status|test|stop|start]")
		return nil
	default:
		return fmt.Errorf("unknown command %q. See gh pr-watch help", action)
	}
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
