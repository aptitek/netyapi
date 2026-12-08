package mcp

import (
	"context"

	"github.com/aptitek/netyapi/internal/domain"
	"github.com/aptitek/netyapi/internal/netypareo"
)

type cahierDocParams struct {
	SessionID int      `json:"session_id"`
	CahierID  int      `json:"cahier_id"`
	FilePath  string   `json:"file_path"`
	FileToken string   `json:"file_token"`
	DocValues []string `json:"doc_values"`
}

func registerDocumentTools(srv *Server, client *netypareo.Client) {
	srv.Register(defListCahierDocs(), handleListCahierDocs(client))
	srv.Register(defUploadCahierDoc(), handleUploadCahierDoc(client))
	srv.Register(defDeleteCahierDoc(), handleDeleteCahierDoc(client))
	srv.Register(defSequenceDocs(), handleSequenceDocs(client))
}

func defListCahierDocs() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_list_cahier_documents",
		Description: "List documents attached to a saved cahier de textes (session_id + cahier_id).",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("NetYPareo code_net_cahier"),
		}, []string{"session_id", "cahier_id"}),
	}
}

func defUploadCahierDoc() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_upload_cahier_document",
		Description: "Upload a local file (<= 5 MiB) to a saved cahier de textes.",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("NetYPareo code_net_cahier"),
			"file_path":  strProp("Absolute or relative path to the local file"),
		}, []string{"session_id", "cahier_id", "file_path"}),
	}
}

func defDeleteCahierDoc() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_delete_cahier_document",
		Description: "Delete an attached document from a cahier de textes using its file_token.",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("NetYPareo code_net_cahier"),
			"file_token": strProp("Opaque file token returned by netypareo_list_cahier_documents"),
		}, []string{"session_id", "cahier_id", "file_token"}),
	}
}

func defSequenceDocs() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_sequence_documents",
		Description: "List or copy pedagogical sequence documents (documents de sequence) into a cahier de textes.",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("NetYPareo code_net_cahier"),
			"doc_values": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional sequence document checkbox values to copy (omit to list)"},
		}, []string{"session_id", "cahier_id"}),
	}
}

func handleListCahierDocs(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		docs, err := netypareo.ListCahierDocuments(ctx, client, domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID})
		return map[string]any{"cahier_id": p.CahierID, "documents": docs}, err
	})
}

func handleUploadCahierDoc(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		res, err := netypareo.UploadCahierDocument(ctx, client, domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID}, p.FilePath)
		return map[string]any{"cahier_id": p.CahierID, "uploaded": res}, err
	})
}

func handleDeleteCahierDoc(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		err := netypareo.DeleteCahierDocument(ctx, client, domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID}, p.FileToken)
		return map[string]any{"cahier_id": p.CahierID, "deleted": true}, err
	})
}

func handleSequenceDocs(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		ref := domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID}
		if len(p.DocValues) > 0 {
			copied, err := netypareo.CopySequenceDocuments(ctx, client, ref, p.DocValues)
			return map[string]any{"cahier_id": p.CahierID, "copied": copied}, err
		}
		docs, err := netypareo.ListSequenceDocuments(ctx, client, ref)
		return map[string]any{"cahier_id": p.CahierID, "sequence_documents": docs}, err
	})
}
