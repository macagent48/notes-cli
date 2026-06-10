package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDispatchAddAndShow(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := dispatch([]string{"add", "Hello", "--body", "hi"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("add: %v", err)
	}
	out.Reset()
	if err := dispatch([]string{"show", "hello"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("show: %v", err)
	}
	if !strings.Contains(out.String(), "Hello") {
		t.Errorf("show output = %q", out.String())
	}
}

func TestDispatchUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	if err := dispatch([]string{"bogus"}, strings.NewReader(""), &out); err == nil {
		t.Fatal("want error for unknown command")
	}
}

func TestDispatchHelpListsAllCommands(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}, {"help"}} {
		var out bytes.Buffer
		dispatch(args, strings.NewReader(""), &out)
		for _, cmd := range []string{"add", "list", "search", "show", "edit", "rm", "dashboard", "version"} {
			if !strings.Contains(out.String(), "\n  "+cmd) {
				t.Errorf("dispatch(%v) help missing %q:\n%s", args, cmd, out.String())
			}
		}
	}
}

func TestDispatchVersion(t *testing.T) {
	var out bytes.Buffer
	if err := dispatch([]string{"version"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("version: %v", err)
	}
	if !strings.Contains(out.String(), version) {
		t.Errorf("version output = %q", out.String())
	}
}
