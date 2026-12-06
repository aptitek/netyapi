package main

import (
	"context"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/netypareo"
)

type readStubTransport struct{}

func (readStubTransport) Fetch(_ context.Context, req cdp.Request) (cdp.Response, error) {
	switch {
	case strings.Contains(req.Path, "/personnel/accueil"):
		return cdp.Response{Status: 200, Body: `var codeRessource = 100001;`}, nil
	case strings.Contains(req.Path, "/datepicker/infos/"):
		return cdp.Response{Status: 200, Body: `{"jours":["04/01/2027"]}`}, nil
	case strings.Contains(req.Path, "/planning/jour/ajax/"):
		return cdp.Response{Status: 200, Body: `{"semaines":[{"ressources":[{"seances":[{"code":300001,"libelle":"DOCKER","minuteDebut":540,"duree":240}]}]}]}`}, nil
	default:
		return cdp.Response{Status: 404}, nil
	}
}

func TestLoadTeacherSessions(t *testing.T) {
	client := netypareo.NewClient(readStubTransport{})
	tid, days, sessions, err := loadTeacherSessions(context.Background(), client, sessionQuery{
		from:  "01-09-2026",
		to:    "30-06-2027",
		limit: 2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tid != 100001 || len(days) != 1 || len(sessions) != 1 {
		t.Fatalf("unexpected result: tid=%d days=%v sessions=%+v", tid, days, sessions)
	}
}
