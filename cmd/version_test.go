package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	appversion "github.com/raihankhan/kubeflare/pkg/version"
)

func TestVersionCommand(t *testing.T) {
	oldVersion := appversion.Version
	appversion.Version = "test-version-1.2.3"
	t.Cleanup(func() { appversion.Version = oldVersion })

	// versionCmd writes via fmt.Printf, which goes to os.Stdout. Redirect
	// stdout for the duration of the test.
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = origStdout })

	versionCmd.Run(versionCmd, nil)
	w.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("read: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "test-version-1.2.3") {
		t.Errorf("version output = %q, want contains test-version-1.2.3", got)
	}
}