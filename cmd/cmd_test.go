package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommandUsage(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
	})

	if err := rootCmd.Usage(); err != nil {
		t.Fatalf("usage: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"kubeflare", "version", "ctx", "ns"} {
		if !strings.Contains(out, want) {
			t.Errorf("usage missing %q", want)
		}
	}
}

func TestRootCommandFlags(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("kubeconfig")
	if flag == nil {
		t.Fatal("missing --kubeconfig flag")
	}
	if flag.Shorthand != "" {
		t.Errorf("kubeconfig has unexpected shorthand %q", flag.Shorthand)
	}
	for _, f := range []string{"context", "namespace"} {
		if rootCmd.PersistentFlags().Lookup(f) == nil {
			t.Errorf("missing --%s flag", f)
		}
	}
}

func TestSubcommandsRegistered(t *testing.T) {
	want := map[string]bool{"version": false, "ctx": false, "ns": false}
	for _, sub := range rootCmd.Commands() {
		if _, ok := want[sub.Name()]; ok {
			want[sub.Name()] = true
		}
	}
	for name, registered := range want {
		if !registered {
			t.Errorf("subcommand %q not registered", name)
		}
	}
}

func TestCtxCommandBounds(t *testing.T) {
	// MaxNArgs(1) means 2 args is an error.
	if err := ctxCmd.Args(ctxCmd, []string{"a", "b"}); err == nil {
		t.Error("expected error for 2 args")
	}
	if err := ctxCmd.Args(ctxCmd, []string{"a"}); err != nil {
		t.Errorf("expected no error for 1 arg: %v", err)
	}
	if err := ctxCmd.Args(ctxCmd, nil); err != nil {
		t.Errorf("expected no error for 0 args: %v", err)
	}
}

func TestNsCommandBounds(t *testing.T) {
	if err := nsCmd.Args(nsCmd, []string{"a", "b"}); err == nil {
		t.Error("expected error for 2 args")
	}
	if err := nsCmd.Args(nsCmd, []string{"a"}); err != nil {
		t.Errorf("expected no error for 1 arg: %v", err)
	}
}
