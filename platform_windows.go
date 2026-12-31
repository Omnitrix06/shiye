package main

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

func downloadsDir() string {
	d, e := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	if e != nil {
		d = filepath.Join(os.Getenv("USERPROFILE"), "Downloads")
	}
	return d
}
func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func openLocal(target string) error {
	return windows.ShellExecute(0, wide("open"), wide(target), nil, nil, windows.SW_SHOWNORMAL)
}
func showURL(target string) {
	windows.MessageBox(0, wide("请在浏览器中打开 "+target), wide("拾页"), 0)
}
func markInternet(p string) {
	_ = os.WriteFile(p+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0600)
}
func moveNew(old, new string) error { return windows.MoveFile(wide(old), wide(new)) }
