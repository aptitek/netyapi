package netypareo

import (
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/domain"
)

func loadCahierFSContext(ctx context.Context, client *Client, ref domain.CahierRef) (string, string, string, error) {
	resolved, err := ResolveCahierRef(ctx, client, ref)
	if err != nil {
		return "", "", "", err
	}
	pagePath := fmt.Sprintf("/index.php/pedagogie/cahier-de-textes/saisir/%d/%d/", resolved.SessionID, resolved.CahierID)
	pageResp, err := client.get(ctx, pagePath, false)
	if err != nil {
		return "", "", "", err
	}
	fsParams, defaultDir := ParseCahierFSContext(pageResp.Body)
	if fsParams == "" {
		return "", "", "", fmt.Errorf("fsParams introuvable sur le cahier #%d", resolved.CahierID)
	}
	form := url.Values{
		"explorerId":   {fmt.Sprintf("cdt-document-%d", resolved.CahierID)},
		"fsParams":     {fsParams},
		"path":         {""},
		"showFileMenu": {"1"},
	}
	listResp, err := postFormAJAX(ctx, client, "/index.php/document/liste/1/", form)
	if err != nil {
		return "", "", "", err
	}
	freshFS, dirPath := ParseCahierFSContext(listResp.Body)
	if freshFS == "" {
		freshFS = fsParams
	}
	if dirPath == "" {
		dirPath = defaultDir
	}
	if dirPath == "" {
		dirPath = "88330"
	}
	return freshFS, dirPath, listResp.Body, nil
}

// ListCahierDocuments returns all documents attached to a cahier de textes.
func ListCahierDocuments(ctx context.Context, client *Client, ref domain.CahierRef) ([]domain.CahierDocument, error) {
	_, _, listHTML, err := loadCahierFSContext(ctx, client, ref)
	if err != nil {
		return nil, err
	}
	return ParseCahierDocumentsTable(listHTML)
}

// UploadCahierDocument uploads a local file (<= 5 MiB) to a cahier de textes.
func UploadCahierDocument(ctx context.Context, client *Client, ref domain.CahierRef, filePath string) (domain.UploadResult, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return domain.UploadResult{}, err
	}
	if err := domain.ValidateUploadSize(len(raw)); err != nil {
		return domain.UploadResult{}, err
	}
	fsParams, dirPath, _, err := loadCahierFSContext(ctx, client, ref)
	if err != nil {
		return domain.UploadResult{}, err
	}
	mimeType := mime.TypeByExtension(filepath.Ext(filePath))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	resp, err := client.transport.Fetch(ctx, cdp.Request{
		Method: http.MethodPost,
		Path:   "/index.php/document/televerser/",
		AJAX:   true,
		File: &cdp.FileUpload{
			FieldName:  "file",
			FileName:   filepath.Base(filePath),
			MimeType:   mimeType,
			Base64Data: base64.StdEncoding.EncodeToString(raw),
			FormFields: map[string]string{"fsParams": fsParams, "path": dirPath},
		},
	})
	if err != nil {
		return domain.UploadResult{}, err
	}
	if resp.Status >= 400 {
		return domain.UploadResult{}, fmt.Errorf("POST /index.php/document/televerser/: HTTP %d", resp.Status)
	}
	return ParseUploadResponse(resp.Body)
}

// DeleteCahierDocument removes an attached document by file name (or fresh file_token).
func DeleteCahierDocument(ctx context.Context, client *Client, ref domain.CahierRef, fileNameOrToken string) error {
	target := strings.TrimSpace(fileNameOrToken)
	if target == "" {
		return fmt.Errorf("nom de fichier ou file_token requis pour supprimer un document")
	}
	fsParams, _, listHTML, err := loadCahierFSContext(ctx, client, ref)
	if err != nil {
		return err
	}
	docs, err := ParseCahierDocumentsTable(listHTML)
	if err != nil {
		return err
	}
	token := resolveFreshFileToken(docs, target)
	path := fmt.Sprintf("/index.php/document/supprimer/?fsParams=%s&file=%s",
		url.QueryEscape(fsParams), url.QueryEscape(token))
	_, err = client.get(ctx, path, true)
	return err
}

func resolveFreshFileToken(docs []domain.CahierDocument, target string) string {
	for _, d := range docs {
		if strings.EqualFold(d.Name, target) || d.FileToken == target {
			return d.FileToken
		}
	}
	return target
}

// ListSequenceDocuments lists documents from linked pedagogical sequences available to copy into a cahier.
func ListSequenceDocuments(ctx context.Context, client *Client, ref domain.CahierRef) ([]domain.SequenceDocument, error) {
	_, docs, err := loadSequenceDocsModal(ctx, client, ref)
	return docs, err
}

// CopySequenceDocuments copies selected sequence documents into the cahier de textes.
func CopySequenceDocuments(ctx context.Context, client *Client, ref domain.CahierRef, docValues []string) (int, error) {
	action, docs, err := loadSequenceDocsModal(ctx, client, ref)
	if err != nil {
		return 0, err
	}
	if action == "" {
		return 0, fmt.Errorf("aucune sequence abordee ou formulaire de recopie indisponible")
	}
	form := buildSequenceCopyForm(docs, docValues)
	if len(form) == 0 {
		return 0, fmt.Errorf("aucun document de sequence selectionne")
	}
	if _, err := postFormAJAX(ctx, client, action, form); err != nil {
		return 0, err
	}
	return len(form), nil
}

func loadSequenceDocsModal(ctx context.Context, client *Client, ref domain.CahierRef) (string, []domain.SequenceDocument, error) {
	resolved, err := ResolveCahierRef(ctx, client, ref)
	if err != nil {
		return "", nil, err
	}
	fsParams, _, _, err := loadCahierFSContext(ctx, client, resolved)
	if err != nil {
		return "", nil, err
	}
	path := fmt.Sprintf("/index.php/pedagogie/cahier-de-textes/modale-docs-sequence/%d/?fsParams=%s",
		resolved.CahierID, url.QueryEscape(fsParams))
	resp, err := client.get(ctx, path, true)
	if err != nil {
		return "", nil, err
	}
	return ParseSequenceDocsModal(resp.Body)
}

func buildSequenceCopyForm(docs []domain.SequenceDocument, wanted []string) url.Values {
	allow := make(map[string]bool, len(wanted))
	for _, w := range wanted {
		allow[strings.TrimSpace(w)] = true
	}
	form := url.Values{}
	for _, d := range docs {
		if len(allow) == 0 || allow[d.Value] {
			form.Add(d.FieldName, d.Value)
		}
	}
	return form
}
