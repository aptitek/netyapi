package mcp

import (
	"context"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
)

type attendanceFakeTransport struct{}

func (attendanceFakeTransport) Fetch(_ context.Context, req cdp.Request) (cdp.Response, error) {
	switch {
	case strings.Contains(req.Path, "/personnel/accueil"):
		return cdp.Response{Status: 200, Body: `var codeRessource = 100001;`}, nil
	case strings.Contains(req.Path, "/datepicker/infos/"):
		return cdp.Response{Status: 200, Body: `{"jours":["04/01/2027"]}`}, nil
	case strings.Contains(req.Path, "/planning/jour/ajax/"):
		return cdp.Response{Status: 200, Body: `{"semaines":[{"ressources":[{"seances":[{"code":300001,"libelle":"DOCKER","minuteDebut":540,"duree":240}]}]}]}`}, nil
	default:
		return cdp.Response{Status: 200, Body: `{}`}, nil
	}
}

func TestAttendanceAndICSMCPTools(t *testing.T) {
	count, out, err := invokeMCPTool(
		attendanceFakeTransport{},
		`{"name":"netypareo_export_planning_ics","arguments":{"from":"01-09-2026","to":"30-06-2027"}}`,
	)
	if err != nil || count != 14 || !strings.Contains(out, "BEGIN:VCALENDAR") {
		t.Fatalf("expected VCALENDAR with 14 tools, got count=%d out=%s err=%v", count, out, err)
	}
}
