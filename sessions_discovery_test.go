package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadSessionsIgnoresNonDesktopFiles(t *testing.T) {
	dataDir := t.TempDir()
	sessionDir := filepath.Join(dataDir, "xsessions")
	if err := os.Mkdir(sessionDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("XDG_DATA_DIRS", t.TempDir())
	entries := []struct{ filename, name string }{
		{"valid.desktop", "Valid"},
		{"backup.desktop.bak", "Backup"},
		{"notes.txt", "Notes"},
		{"extensionless", "Extensionless"},
	}
	for _, entry := range entries {
		content := "[Desktop Entry]\nName=" + entry.name + "\nExec=session-command\n"
		if err := os.WriteFile(filepath.Join(sessionDir, entry.filename), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(sessionDir, "directory.desktop"), 0755); err != nil {
		t.Fatal(err)
	}
	// A symlink to a desktop entry remains a valid session file.
	if err := os.Symlink("valid.desktop", filepath.Join(sessionDir, "linked.desktop")); err != nil {
		t.Fatal(err)
	}
	want := []xsession{xinitrc, {Name: "Valid", Exec: "session-command"}, {Name: "Valid", Exec: "session-command"}}
	if got := loadSessions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("loadSessions() = %+v, want %+v", got, want)
	}
}
