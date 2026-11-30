package pam

import (
	"strings"
	"testing"
)

func TestHomedirRejectsNULUsername(t *testing.T) {
	for _, username := range []string{"root\x00unknown", "\x00root", "root\x00"} {
		t.Run(username, func(t *testing.T) {
			home, err := Homedir(username)
			if err == nil || home != "" {
				t.Fatalf("Homedir(%q) = %q, %v; want empty home and error", username, home, err)
			}
		})
	}
}

func TestHomedirRoot(t *testing.T) {
	home, err := Homedir("root")
	if err != nil || home == "" {
		t.Fatalf("Homedir(root) = %q, %v; want a home directory", home, err)
	}
}

func TestLoginRejectsNULArguments(t *testing.T) {
	for _, test := range []struct {
		name, username, password, command string
	}{
		{"username", "root\x00unknown", "secret", "true"},
		{"password", "root", "secret\x00suffix", "true"},
		{"session command", "root", "secret", "true\x00suffix"},
	} {
		t.Run(test.name, func(t *testing.T) {
			pid, err := Login(test.username, test.password, test.command)
			if pid != 0 || err == nil || err.Error() != test.name+" cannot contain NUL bytes" {
				t.Fatalf("Login returned pid %d, error %v; want NUL validation error", pid, err)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatal("validation error includes password")
			}
		})
	}
}
