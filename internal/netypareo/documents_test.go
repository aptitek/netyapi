package netypareo

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aptitek/netyapi/internal/cdp"
	"github.com/aptitek/netyapi/internal/domain"
)

func newDocumentsStubClient(t *testing.T) *Client {
	t.Helper()
	return NewClient(&stubTransport{
		handler: func(req cdp.Request) (cdp.Response, error) {
			switch {
			case strings.Contains(req.Path, "/personnel/accueil"):
				return cdp.Response{Status: 200, Body: `var codeRessource = 689986;`}, nil
			case strings.Contains(req.Path, "/planning/seance/cahier-de-textes/"):
				return cdp.Response{Status: 200, Body: `<div class="js-net-cahier"><div class="category-header-title">Cours</div><a href="/index.php/pedagogie/cahier-de-textes/saisir/300001/500001/">Modifier</a></div>`}, nil
			case strings.Contains(req.Path, "/cahier-de-textes/saisir/"):
				return cdp.Response{Status: 200, Body: `var currentFsParams = 'fs123';`}, nil
			case strings.Contains(req.Path, "/document/liste/1/"):
				return cdp.Response{Status: 200, Body: `var fsParams = 'fs456'; var directoryPath = "88330"; <table><tr><td></td><td><a href="/index.php/document/telecharger/?file=tok99" title="sample.txt">sample.txt</a></td><td>Texte</td><td>-</td><td>Prof</td><td>08/12/2026</td></tr></table>`}, nil
			case strings.Contains(req.Path, "/document/televerser/"):
				if req.File == nil || req.File.FileName != "sample.txt" {
					t.Errorf("expected multipart file sample.txt, got %+v", req.File)
				}
				return cdp.Response{Status: 200, Body: `{"status":"success","errors":[],"filesMetadata":[{"fileResourceId":77,"name":"sample.txt","mimeType":"text/plain","contextualInformations":{"fileSystemPath":"p1"}}]}`}, nil
			case strings.Contains(req.Path, "/document/supprimer/"), strings.Contains(req.Path, "/recopier-docs/"):
				return cdp.Response{Status: 200}, nil
			case strings.Contains(req.Path, "/modale-docs-sequence/"):
				return cdp.Response{Status: 200, Body: `<form action="/index.php/pedagogie/cahier-de-textes/recopier-docs/"><input class="js-chkbx-docs" name="docs[]" value="42" title="slides.pdf"/></form>`}, nil
			default:
				return cdp.Response{Status: 404}, nil
			}
		},
	})
}

func TestUploadListAndDeleteCahierDocumentFlow(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(tmp, []byte("hello"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	client := newDocumentsStubClient(t)
	ref := domain.CahierRef{SessionID: 300001, CahierID: 500001}

	res, err := UploadCahierDocument(context.Background(), client, ref, tmp)
	if err != nil || res.FileResourceID != 77 || res.Name != "sample.txt" {
		t.Fatalf("unexpected upload result: %+v (err=%v)", res, err)
	}
	docs, err := ListCahierDocuments(context.Background(), client, ref)
	if err != nil || len(docs) != 1 || docs[0].FileToken != "tok99" {
		t.Fatalf("unexpected docs list: %+v (err=%v)", docs, err)
	}
	if err := DeleteCahierDocument(context.Background(), client, ref, "tok99"); err != nil {
		t.Fatalf("DeleteCahierDocument failed: %v", err)
	}
}

func TestListAndCopySequenceDocumentsFlow(t *testing.T) {
	client := newDocumentsStubClient(t)
	ref := domain.CahierRef{SessionID: 300001, CahierID: 500001}

	seqDocs, err := ListSequenceDocuments(context.Background(), client, ref)
	if err != nil || len(seqDocs) != 1 || seqDocs[0].Value != "42" {
		t.Fatalf("unexpected sequence docs: %+v (err=%v)", seqDocs, err)
	}
	copied, err := CopySequenceDocuments(context.Background(), client, ref, []string{"42"})
	if err != nil || copied != 1 {
		t.Fatalf("expected 1 copied sequence doc, got %d (err=%v)", copied, err)
	}
	autoDocs, err := ListCahierDocuments(context.Background(), client, domain.CahierRef{SessionID: 300001})
	if err != nil || len(autoDocs) != 1 || autoDocs[0].FileToken != "tok99" {
		t.Fatalf("expected auto-resolved docs list, got %+v (err=%v)", autoDocs, err)
	}
}
