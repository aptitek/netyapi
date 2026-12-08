package netypareo

import (
	"context"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/domain"
)

func newCahierStubClient(fragment string) *Client {
	return NewClient(&stubTransport{
		handler: func(req cdp.Request) (cdp.Response, error) {
			switch {
			case strings.Contains(req.Path, "/personnel/accueil"):
				return cdp.Response{Status: 200, Body: `var codeRessource = 689986;`}, nil
			case strings.Contains(req.Path, "/planning/seance/cahier-de-textes/"):
				return cdp.Response{Status: 200, Body: fragment}, nil
			default:
				return cdp.Response{Status: 404}, nil
			}
		},
	})
}

func TestListSessionCahiersAndResolveSingle(t *testing.T) {
	fragment := `<div class="js-net-cahier"><div class="category-header-title">Cours Spark</div><a href="/index.php/pedagogie/cahier-de-textes/saisir/909528/24022/">Modifier</a></div>`
	client := newCahierStubClient(fragment)

	cahiers, err := ListSessionCahiers(context.Background(), client, 909528)
	if err != nil || len(cahiers) != 1 || cahiers[0].CahierID != 24022 {
		t.Fatalf("unexpected cahiers: %+v (err=%v)", cahiers, err)
	}
	resolved, err := ResolveCahierRef(context.Background(), client, domain.CahierRef{SessionID: 909528})
	if err != nil || resolved.CahierID != 24022 {
		t.Fatalf("unexpected resolved ref: %+v (err=%v)", resolved, err)
	}
}

func TestResolveCahierRefAmbiguousAndMissing(t *testing.T) {
	emptyClient := newCahierStubClient(`<div id="nouveau-cahier-texte-836255"></div>`)
	if _, err := ResolveCahierRef(context.Background(), emptyClient, domain.CahierRef{SessionID: 836255}); err == nil {
		t.Fatal("expected error when no cahier exists")
	}

	multiFrag := `<div class="js-net-cahier" data-net-cahier="101"></div><div class="js-net-cahier" data-net-cahier="102"></div>`
	multiClient := newCahierStubClient(multiFrag)
	_, err := ResolveCahierRef(context.Background(), multiClient, domain.CahierRef{SessionID: 909528})
	if err == nil || !strings.Contains(err.Error(), "#101") || !strings.Contains(err.Error(), "#102") {
		t.Fatalf("expected ambiguous cahier error listing #101 and #102, got %v", err)
	}
}
