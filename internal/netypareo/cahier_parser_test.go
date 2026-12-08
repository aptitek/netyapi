package netypareo

import (
	"strings"
	"testing"
)

func TestParseSessionCahiersExtractsCards(t *testing.T) {
	fragment := `
<div id="liste-cahier-texte-seance-909528">
  <div class="js-net-cahier margin-bottom-2lh">
    <div class="category-header">
      <div class="category-header-title ellipsis">  Architecture Lakehouse &amp; Bronze  </div>
      <a class="btn-small btn" href="/index.php/pedagogie/cahier-de-textes/saisir/909528/24022/">Modifier</a>
      <li class="js-delete-cdt" data-net-cahier="24022"></li>
    </div>
    <div class="formated-text"><p>Introduction <strong>Big Data</strong></p></div>
  </div>
</div>`
	got, err := ParseSessionCahiers(fragment, 909528)
	if err != nil {
		t.Fatalf("ParseSessionCahiers failed: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 cahier, got %d", len(got))
	}
	if got[0].CahierID != 24022 || got[0].SessionID != 909528 {
		t.Fatalf("unexpected IDs: %+v", got[0])
	}
	if got[0].Title != "Architecture Lakehouse & Bronze" {
		t.Fatalf("unexpected title: %q", got[0].Title)
	}
	if !strings.Contains(got[0].ContentHTML, "<strong>Big Data</strong>") {
		t.Fatalf("unexpected content HTML: %q", got[0].ContentHTML)
	}
}

func TestParseSessionCahiersEmptySession(t *testing.T) {
	fragment := `<div id="nouveau-cahier-texte-836255"><a href="/index.php/pedagogie/cahier-de-textes/saisir/836255/">Nouveau</a></div>`
	got, err := ParseSessionCahiers(fragment, 836255)
	if err != nil {
		t.Fatalf("ParseSessionCahiers failed: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected 0 cahiers, got %d", len(got))
	}
}
