package netypareo

import (
	"strconv"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	"golang.org/x/net/html"
)

func parsePolymorphRows[T any](pageHTML string, parseRow func(*html.Node) (T, bool)) (string, []T, error) {
	doc, err := html.Parse(strings.NewReader(pageHTML))
	if err != nil {
		return "", nil, err
	}
	csrf := findInputValue(doc, "antiCSRFToken")
	var rows []T
	walkNodes(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && hasClass(n, "table-polymorph-row-inner") {
			if row, ok := parseRow(n); ok {
				rows = append(rows, row)
			}
		}
	})
	return csrf, rows, nil
}

func parseStudentRow(rowNode *html.Node) (domain.StudentGrade, bool) {
	var row domain.StudentGrade
	walkNodes(rowNode, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		switch n.Data {
		case "a":
			if codeStr := attr(n, "data-code-apprenant"); codeStr != "" {
				if id, err := strconv.Atoi(codeStr); err == nil {
					row.StudentID = id
				}
				row.StudentName = strings.Join(strings.Fields(textContent(n)), " ")
			}
		case "input":
			if m := reNoteNameID.FindStringSubmatch(attr(n, "name")); len(m) >= 2 {
				if id, err := strconv.Atoi(m[1]); err == nil {
					row.NoteID = id
				}
				row.Value = strings.TrimSpace(attr(n, "value"))
			}
		case "select":
			if reAbsenceNameID.MatchString(attr(n, "name")) {
				row.AbsenceCode = selectedOptionValue(n)
			}
		}
	})
	return row, row.NoteID > 0
}

func findInputValue(root *html.Node, inputName string) string {
	val := ""
	walkNodes(root, func(n *html.Node) {
		if val == "" && n.Type == html.ElementNode && n.Data == "input" && attr(n, "name") == inputName {
			val = attr(n, "value")
		}
	})
	return val
}

func parseSelectOptions(root *html.Node, selectName string) []domain.EvalType {
	var opts []domain.EvalType
	walkNodes(root, func(n *html.Node) {
		if n.Type != html.ElementNode || n.Data != "select" || attr(n, "name") != selectName {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && c.Data == "option" {
				code, err := strconv.Atoi(strings.TrimSpace(attr(c, "value")))
				if err == nil && code > 0 {
					opts = append(opts, domain.EvalType{Code: code, Name: strings.TrimSpace(textContent(c))})
				}
			}
		}
	})
	return opts
}

func selectedOptionValue(selectNode *html.Node) string {
	for c := selectNode.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "option" && hasAttr(c, "selected") {
			return strings.TrimSpace(attr(c, "value"))
		}
	}
	return ""
}

func walkNodes(n *html.Node, fn func(*html.Node)) {
	fn(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkNodes(c, fn)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func hasClass(n *html.Node, class string) bool {
	for _, part := range strings.Fields(attr(n, "class")) {
		if part == class {
			return true
		}
	}
	return false
}

func textContent(n *html.Node) string {
	var b strings.Builder
	walkNodes(n, func(cur *html.Node) {
		if cur.Type == html.TextNode {
			b.WriteString(cur.Data)
			b.WriteByte(' ')
		}
	})
	return b.String()
}
