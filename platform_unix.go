//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func downloadsDir() string { d, _ := os.UserHomeDir(); return filepath.Join(d, "Downloads") }
func openLocal(target string) error {
	program := "xdg-open"
	if runtime.GOOS == "darwin" {
		program = "open"
	}
	return exec.Command(program, target).Start()
}
func showURL(target string) { fmt.Println(target) }
func markInternet(p string) {}
func moveNew(old, new string) error {
	if e := os.Link(old, new); e != nil {
		return e
	}
	return os.Remove(old)
}
