package main

import (
    "os/exec"
    "path/filepath"
    "strings"
)

// Native arguments are passed directly to the official launcher, not to a shell.
// Lunar handles the selected account, updates, and single-instance forwarding.
func lunarLaunchArgs(profile, server string, showWindow bool) []string {
    args := []string{}
    if p := strings.TrimSpace(profile); p != "" {
        args = append(args, "--launch="+p)
    }
    if s := strings.TrimSpace(server); s != "" {
        args = append(args, "--server="+s)
    }
    if len(args) == 0 {
        link := "lunarclient://launch"
        if showWindow { link += "?showWindow=true" }
        return []string{link}
    }
    if showWindow { args = append(args, "--show-window") }
    return args
}

func launchLunar(base, profile, server string, showWindow bool) error {
    exe, _, err := getPaths(base)
    if err != nil { return err }
    exe, err = filepath.Abs(exe)
    if err != nil { return err }
    cmd := exec.Command(exe, lunarLaunchArgs(profile, server, showWindow)...)
    cmd.Dir = filepath.Dir(exe)
    if err = cmd.Start(); err != nil { return err }
    return cmd.Process.Release()
}
