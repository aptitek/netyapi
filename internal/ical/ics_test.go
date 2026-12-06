package ical

import (
	"strings"
	"testing"
	"time"

	"github.com/aptitek/netyapi/internal/domain"
)

func TestGenerateICSProducesValidVCalendar(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	sessions := []domain.Session{
		{
			Code:        300001,
			DateFR:      "04/01/2027",
			Title:       "DOCKER ET KUBERNETES",
			StartMinute: 540,
			DurationMin: 240,
			GroupNames:  "[LYN] MIA4 28.1, [BDX] MIA4 28.1",
		},
	}

	ics, err := GenerateICS("IPSSI", sessions, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{
		"BEGIN:VCALENDAR\r\n",
		"UID:seance-300001@netyapi\r\n",
		"DTSTART;TZID=Europe/Paris:20270104T090000\r\n",
		"DTEND;TZID=Europe/Paris:20270104T130000\r\n",
		"SUMMARY:DOCKER ET KUBERNETES\r\n",
		`DESCRIPTION:Groupes: [LYN] MIA4 28.1\, [BDX] MIA4 28.1`,
		"END:VCALENDAR\r\n",
	}
	for _, want := range expected {
		if !strings.Contains(ics, want) {
			t.Fatalf("missing %q in generated ICS:\n%s", want, ics)
		}
	}
}

func TestGenerateICSRejectsInvalidDate(t *testing.T) {
	_, err := GenerateICS("", []domain.Session{{Code: 1, DateFR: "bad-date"}}, time.Now())
	if err == nil {
		t.Fatal("expected error for invalid session date")
	}
}
