package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
)

type cdtDocFlags struct {
	ref        domain.CahierRef
	uploadPath string
	deleteTok  string
	seqList    bool
	seqCopy    string
	asJSON     bool
}

func runCDTDocs(args []string) error {
	fs := flag.NewFlagSet("cdt-docs", flag.ContinueOnError)
	cdpURL := fs.String("cdp", envOrDefault("NETYAPI_CDP_URL", defaultCDPURL), "URL Chrome CDP")
	seance := fs.Int("seance", 0, "codeSeance")
	cahier := fs.Int("cahier", 0, "code_net_cahier")
	uploadPath := fs.String("upload", "", "Fichier local a televerser (<= 5 MiB)")
	deleteTok := fs.String("delete", "", "file_token du document a supprimer")
	seqList := fs.Bool("seq-list", false, "Lister les documents de sequence disponibles")
	seqCopy := fs.String("seq-copy", "", "Valeurs CSV des documents de sequence a recopier")
	asJSON := fs.Bool("json", false, "Sortie JSON structuree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	opts := cdtDocFlags{
		ref:        domain.CahierRef{SessionID: *seance, CahierID: *cahier},
		uploadPath: *uploadPath,
		deleteTok:  *deleteTok,
		seqList:    *seqList,
		seqCopy:    *seqCopy,
		asJSON:     *asJSON,
	}
	return runWithClient(*cdpURL, 30*time.Second, func(ctx context.Context, client *netypareo.Client) error {
		return executeCDTDocs(ctx, client, opts)
	})
}

func executeCDTDocs(ctx context.Context, client *netypareo.Client, opts cdtDocFlags) error {
	if opts.uploadPath != "" {
		res, err := netypareo.UploadCahierDocument(ctx, client, opts.ref, opts.uploadPath)
		if err != nil {
			return err
		}
		return emitResult(opts.asJSON, res, fmt.Sprintf("Document televerse: %s (id=%d)", res.Name, res.FileResourceID))
	}
	if opts.deleteTok != "" {
		if err := netypareo.DeleteCahierDocument(ctx, client, opts.ref, opts.deleteTok); err != nil {
			return err
		}
		return emitResult(opts.asJSON, map[string]any{"deleted": true}, "Document supprime")
	}
	if opts.seqList || opts.seqCopy != "" {
		return executeSequenceDocs(ctx, client, opts)
	}
	return printCahierDocuments(ctx, client, opts)
}

func executeSequenceDocs(ctx context.Context, client *netypareo.Client, opts cdtDocFlags) error {
	if opts.seqCopy != "" {
		values := splitCSVStrings(opts.seqCopy)
		n, err := netypareo.CopySequenceDocuments(ctx, client, opts.ref, values)
		if err != nil {
			return err
		}
		return emitResult(opts.asJSON, map[string]int{"copied": n}, fmt.Sprintf("%d document(s) de sequence recopie(s)", n))
	}
	docs, err := netypareo.ListSequenceDocuments(ctx, client, opts.ref)
	if err != nil {
		return err
	}
	if opts.asJSON {
		return writeJSON(os.Stdout, map[string]any{"sequence_documents": docs})
	}
	for _, d := range docs {
		fmt.Printf("[%s] %s\n", d.Value, d.Label)
	}
	return nil
}

func printCahierDocuments(ctx context.Context, client *netypareo.Client, opts cdtDocFlags) error {
	docs, err := netypareo.ListCahierDocuments(ctx, client, opts.ref)
	if err != nil {
		return err
	}
	if opts.asJSON {
		return writeJSON(os.Stdout, map[string]any{"cahier_id": opts.ref.CahierID, "documents": docs})
	}
	for _, d := range docs {
		fmt.Printf("%s  (%s, %s)  token=%s\n", d.Name, d.Type, d.ModifiedAt, d.FileToken)
	}
	return nil
}

func splitCSVStrings(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}
