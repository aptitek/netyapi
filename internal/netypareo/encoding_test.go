package netypareo

import (
	"net/url"
	"testing"
)

func TestEncodeFormWindows1252HandlesFrenchAccents(t *testing.T) {
	vals := url.Values{
		"themeDevoir": {"Architecture Médaillon & Hadoop"},
		"note":        {"Très bien — 18€"},
	}
	encoded := EncodeFormWindows1252(vals)
	want := "note=Tr%E8s+bien+%97+18%80&themeDevoir=Architecture+M%E9daillon+%26+Hadoop"
	if encoded != want {
		t.Fatalf("unexpected Windows-1252 encoding:\n got: %s\nwant: %s", encoded, want)
	}
}
