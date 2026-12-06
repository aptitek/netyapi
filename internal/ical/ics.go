package ical

import (
	"fmt"
	"strings"
	"time"

	"github.com/aptitek/netyapi/internal/domain"
)

const defaultTZID = "Europe/Paris"

// GenerateICS renders a slice of NetYParéo sessions into an RFC 5545 iCalendar (.ics) document.
func GenerateICS(calName string, sessions []domain.Session, now time.Time) (string, error) {
	if strings.TrimSpace(calName) == "" {
		calName = "NetYPareo Planning"
	}
	stamp := now.UTC().Format("20060102T150405Z")

	var b strings.Builder
	writeLine(&b, "BEGIN:VCALENDAR")
	writeLine(&b, "VERSION:2.0")
	writeLine(&b, "PRODID:-//aptitek//netyapi//FR")
	writeLine(&b, "CALSCALE:GREGORIAN")
	writeLine(&b, "METHOD:PUBLISH")
	writeLine(&b, "X-WR-CALNAME:"+escapeText(calName))
	writeLine(&b, "X-WR-TIMEZONE:"+defaultTZID)

	for _, s := range sessions {
		if err := writeEvent(&b, s, stamp); err != nil {
			return "", err
		}
	}
	writeLine(&b, "END:VCALENDAR")
	return b.String(), nil
}

func writeEvent(b *strings.Builder, s domain.Session, stamp string) error {
	start, end, err := sessionBounds(s)
	if err != nil {
		return err
	}
	writeLine(b, "BEGIN:VEVENT")
	writeLine(b, fmt.Sprintf("UID:seance-%d@netyapi", s.Code))
	writeLine(b, "DTSTAMP:"+stamp)
	writeLine(b, fmt.Sprintf("DTSTART;TZID=%s:%s", defaultTZID, start.Format("20060102T150405")))
	writeLine(b, fmt.Sprintf("DTEND;TZID=%s:%s", defaultTZID, end.Format("20060102T150405")))
	writeLine(b, "SUMMARY:"+escapeText(s.Title))
	if s.GroupNames != "" {
		writeLine(b, "DESCRIPTION:"+escapeText("Groupes: "+s.GroupNames))
	}
	writeLine(b, "END:VEVENT")
	return nil
}

func sessionBounds(s domain.Session) (time.Time, time.Time, error) {
	day, err := time.Parse("02/01/2006", strings.TrimSpace(s.DateFR))
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("date seance #%d invalide (%q): %w", s.Code, s.DateFR, err)
	}
	start := day.Add(time.Duration(s.StartMinute) * time.Minute)
	dur := s.DurationMin
	if dur <= 0 {
		dur = 60
	}
	return start, start.Add(time.Duration(dur) * time.Minute), nil
}

func escapeText(raw string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		";", `\;`,
		",", `\,`,
		"\r\n", `\n`,
		"\n", `\n`,
	)
	return r.Replace(strings.TrimSpace(raw))
}

func writeLine(b *strings.Builder, line string) {
	b.WriteString(line)
	b.WriteString("\r\n")
}
