package netypareo

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	"golang.org/x/net/html"
)

var reCahierSaisirURL = regexp.MustCompile(`/cahier-de-textes/saisir/\d+/(\d+)/`)

// ParseSessionCahiers extracts saved cahier de textes entries from POST /planning/seance/cahier-de-textes/.
func ParseSessionCahiers(fragmentHTML string, sessionID int) ([]domain.CahierTexte, error) {
	doc, err := html.Parse(strings.NewReader(fragmentHTML))
	if err != nil {
		return nil, err
	}
	var cahiers []domain.CahierTexte
	walkNodes(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "div" && hasClass(n, "js-net-cahier") {
			if item, ok := parseCahierCard(n, sessionID); ok {
				cahiers = append(cahiers, item)
			}
		}
	})
	return cahiers, nil
}

func parseCahierCard(card *html.Node, sessionID int) (domain.CahierTexte, bool) {
	item := domain.CahierTexte{SessionID: sessionID}
	walkNodes(card, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		extractCahierCardField(n, &item)
	})
	if item.CahierID <= 0 {
		return domain.CahierTexte{}, false
	}
	return item, true
}

func extractCahierCardField(n *html.Node, item *domain.CahierTexte) {
	if item.CahierID == 0 {
		item.CahierID = extractCahierIDFromNode(n)
	}
	if item.Title == "" && hasClass(n, "category-header-title") {
		item.Title = strings.Join(strings.Fields(textContent(n)), " ")
	}
	if item.ContentHTML == "" && hasClass(n, "formated-text") {
		item.ContentHTML = renderInnerHTML(n)
	}
}

func extractCahierIDFromNode(n *html.Node) int {
	if id := parsePositiveInt(attr(n, "data-net-cahier")); id > 0 {
		return id
	}
	if n.Data != "a" {
		return 0
	}
	m := reCahierSaisirURL.FindStringSubmatch(attr(n, "href"))
	if len(m) < 2 {
		return 0
	}
	return parsePositiveInt(m[1])
}

func parsePositiveInt(raw string) int {
	id, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func renderInnerHTML(n *html.Node) string {
	var buf bytes.Buffer
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if err := html.Render(&buf, c); err != nil {
			return ""
		}
	}
	return strings.TrimSpace(buf.String())
}
