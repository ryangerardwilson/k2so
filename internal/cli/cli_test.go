package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionPrintsTheRelease(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"k2so", "version"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d %s", code, errb.String())
	}
	if strings.TrimSpace(out.String()) != "2.2.0" {
		t.Fatalf("version %q", out.String())
	}
}

func TestHelpNamesTheHarnessAndLeavesToolsOnC3po(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"k2so", "help"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d %s", code, errb.String())
	}
	text := out.String()
	if !strings.Contains(text, "k2so grok") && !strings.Contains(text, "k2so claude|codex|grok") {
		t.Fatalf("help %q", text)
	}
	if !strings.Contains(text, "c3po") {
		t.Fatalf("help does not leave tools on c3po: %q", text)
	}
}
