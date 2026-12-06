package netypareo

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/domain"
)

type stubTransport struct {
	handler func(req cdp.Request) (cdp.Response, error)
	calls   []cdp.Request
}

func (s *stubTransport) Fetch(_ context.Context, req cdp.Request) (cdp.Response, error) {
	s.calls = append(s.calls, req)
	return s.handler(req)
}

func TestClientSaveCahierAndCreateDevoir(t *testing.T) {
	tr := &stubTransport{
		handler: func(req cdp.Request) (cdp.Response, error) {
			switch {
			case strings.Contains(req.Path, "/cahier-de-textes/ajouter/"):
				return cdp.Response{Status: 200, Body: `{"code_net_cahier":500001}`}, nil
			case strings.Contains(req.Path, "/devoir/editer/"):
				return cdp.Response{Status: 200, Body: `<input name="antiCSRFToken" value="csrf99"/>`}, nil
			case strings.Contains(req.Path, "/devoir/modifier/"):
				vals, err := url.ParseQuery(req.Body)
				if err != nil || vals.Get("antiCSRFToken") != "csrf99" || vals.Get("codeGroupe") != "200001" {
					t.Errorf("unexpected form body: %s (err=%v)", req.Body, err)
				}
				return cdp.Response{Status: 200, FinalURL: "https://ecole-ipssi.ymag.cloud/index.php/evaluation/devoir/notes/editer/400001/"}, nil
			default:
				return cdp.Response{Status: 404}, nil
			}
		},
	}

	client := NewClient(tr)
	cdtID, err := client.SaveCahierTexte(context.Background(), domain.CahierTexteInput{
		SessionID: 300001,
		Title:     "Docker",
		Content:   "Intro",
	})
	if err != nil || cdtID != 500001 {
		t.Fatalf("expected cdtID=500001, got %d (err=%v)", cdtID, err)
	}

	devID, err := client.CreateDevoir(context.Background(), domain.DevoirInput{
		GroupID:   200001,
		PeriodID:  25,
		SubjectID: 4687,
		DateFR:    "06/12/2026",
		Theme:     "TP",
	})
	if err != nil || devID != 400001 {
		t.Fatalf("expected devID=400001, got %d (err=%v)", devID, err)
	}
}
