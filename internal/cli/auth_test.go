package cli

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestAuthWhoami_NoWorkspacesPrintsEmptyArray(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	cmd := newAuthWhoamiCmd()
	runErr := cmd.RunE(cmd, nil)
	os.Stdout = stdout
	w.Close()
	out, _ := io.ReadAll(r)
	if runErr != nil {
		t.Fatal(runErr)
	}
	if !strings.Contains(string(out), `"workspaces": []`) {
		t.Errorf("got %s, want an empty workspaces array", out)
	}
}
