package rpc

import (
	"strings"
	"testing"
)

func TestDialRejectsEmptyURL(t *testing.T) {
	for _, raw := range []string{"", "   ", "\t\n"} {
		client, err := Dial(raw)
		if err == nil {
			client.Close()
			t.Fatalf("Dial(%q) succeeded, want error", raw)
		}
		if !strings.Contains(err.Error(), "not configured") {
			t.Errorf("Dial(%q) error = %q, want 'not configured'", raw, err.Error())
		}
	}
}

func TestDialRejectsInvalidScheme(t *testing.T) {
	client, err := Dial("://not-a-valid-url")
	if err == nil {
		client.Close()
		t.Fatal("Dial(invalid URL) succeeded, want error")
	}
}
