package netypareo

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/aptitek/netyapi/internal/domain"
	"golang.org/x/net/html"
)

var (
	reCurrentFSParams = regexp.MustCompile(`var\s+(?:currentFsParams|fsParams)\s*=\s*'([^']+)'`)
	reDirectoryPath   = regexp.MustCompile(`var\s+directoryPath\s*=\s*"([^"]+)"`)
)

// ParseCahierFSContext extracts the signed fsParams and optional directoryPath from HTML.
func ParseCahierFSContext(pageHTML string) (string, string) {
	fsParams := ""
	if m := reCurrentFSParams.FindStringSubmatch(pageHTML); len(m) >= 2 {
		fsParams = m[1]
	}
	dirPath := ""
	if m := reDirectoryPath.FindStringSubmatch(pageHTML); len(m) >= 2 {
		dirPath = m[1]
	}
	return fsParams, dirPath
}

// ParseCahierDocumentsTable parses the HTML table returned by POST /document/liste/1/.
func ParseCahierDocumentsTable(listHTML string) ([]domain.CahierDocument, error) {
	doc, err := html.Parse(strings.NewReader(listHTML))
	if err != nil {
		return nil, err
	}
	var docs []domain.CahierDocument
	walkNodes(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			if item, ok := parseDocumentRow(n); ok {
				docs = append(docs, item)
			}
		}
	})
	return docs, nil
}

func parseDocumentRow(tr *html.Node) (domain.CahierDocument, bool) {
	var cells []string
	var item domain.CahierDocument
	for td := tr.FirstChild; td != nil; td = td.NextSibling {
		if td.Type != html.ElementNode || td.Data != "td" {
			continue
		}
		cells = append(cells, strings.Join(strings.Fields(textContent(td)), " "))
		extractDownloadLink(td, &item)
	}
	if item.DownloadURL == "" {
		return domain.CahierDocument{}, false
	}
	if len(cells) >= 6 {
		item.Type = cells[2]
		item.Owner = cells[4]
		item.ModifiedAt = cells[5]
	}
	return item, true
}

func extractDownloadLink(cell *html.Node, item *domain.CahierDocument) {
	walkNodes(cell, func(n *html.Node) {
		if n.Type != html.ElementNode || n.Data != "a" {
			return
		}
		href := attr(n, "href")
		if !strings.Contains(href, "/document/telecharger/") {
			return
		}
		item.DownloadURL = href
		item.Name = strings.TrimSpace(attr(n, "title"))
		if item.Name == "" {
			item.Name = strings.Join(strings.Fields(textContent(n)), " ")
		}
		if parsed, err := url.Parse(href); err == nil {
			item.FileToken = parsed.Query().Get("file")
		}
	})
}

// ParseUploadResponse decodes the JSON returned by POST /document/televerser/.
func ParseUploadResponse(rawJSON string) (domain.UploadResult, error) {
	var resp struct {
		Status        string   `json:"status"`
		Errors        []string `json:"errors"`
		FilesMetadata []struct {
			FileResourceID int    `json:"fileResourceId"`
			Name           string `json:"name"`
			MimeType       string `json:"mimeType"`
			Context        struct {
				FileSystemPath string `json:"fileSystemPath"`
			} `json:"contextualInformations"`
		} `json:"filesMetadata"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &resp); err != nil {
		return domain.UploadResult{}, fmt.Errorf("decodage reponse upload: %w", err)
	}
	if resp.Status != "success" || len(resp.FilesMetadata) == 0 {
		return domain.UploadResult{}, fmt.Errorf("echec upload document (status=%q errors=%v)", resp.Status, resp.Errors)
	}
	meta := resp.FilesMetadata[0]
	return domain.UploadResult{
		FileResourceID: meta.FileResourceID,
		Name:           meta.Name,
		MimeType:       meta.MimeType,
		FileSystemPath: meta.Context.FileSystemPath,
	}, nil
}

// ParseSequenceDocsModal extracts the copy form action and selectable sequence documents.
func ParseSequenceDocsModal(modalHTML string) (string, []domain.SequenceDocument, error) {
	doc, err := html.Parse(strings.NewReader(modalHTML))
	if err != nil {
		return "", nil, err
	}
	formAction := ""
	var docs []domain.SequenceDocument
	walkNodes(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "form" && formAction == "" {
			formAction = attr(n, "action")
		}
		if n.Data == "input" && hasClass(n, "js-chkbx-docs") {
			docs = append(docs, domain.SequenceDocument{
				FieldName: attr(n, "name"),
				Value:     attr(n, "value"),
				Label:     strings.TrimSpace(attr(n, "title")),
			})
		}
	})
	return formAction, docs, nil
}
