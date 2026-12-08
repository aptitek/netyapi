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
	srv.Register(defGetCahier(), handleGetCahier(client))
	srv.Register(defListCahierDocs(), handleListCahierDocs(client))
	srv.Register(defUploadCahierDoc(), handleUploadCahierDoc(client))
	srv.Register(defDeleteCahierDoc(), handleDeleteCahierDoc(client))
	srv.Register(defSequenceDocs(), handleSequenceDocs(client))
}

func defGetCahier() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_get_cahier",
		Description: "Read existing cahier de textes entries (code_net_cahier, title, content_html) for a teaching session.",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
		}, []string{"session_id"}),
	}
}

func defListCahierDocs() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_list_cahier_documents",
		Description: "List documents attached to a saved cahier de textes (cahier_id is auto-resolved from session_id if omitted).",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("Optional NetYPareo code_net_cahier (auto-resolved if omitted)"),
		}, []string{"session_id"}),
	}
}

func defUploadCahierDoc() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_upload_cahier_document",
		Description: "Upload a local file (<= 5 MiB) to a saved cahier de textes (cahier_id is auto-resolved from session_id if omitted).",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("Optional NetYPareo code_net_cahier (auto-resolved if omitted)"),
			"file_path":  strProp("Absolute or relative path to the local file"),
		}, []string{"session_id", "file_path"}),
	}
}

func defDeleteCahierDoc() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_delete_cahier_document",
		Description: "Delete an attached document from a cahier de textes using its file_token (cahier_id is auto-resolved if omitted).",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("Optional NetYPareo code_net_cahier (auto-resolved if omitted)"),
			"file_token": strProp("Opaque file token or filename returned by netypareo_list_cahier_documents"),
		}, []string{"session_id", "file_token"}),
	}
}

func defSequenceDocs() ToolDefinition {
	return ToolDefinition{
		Name:        "netypareo_sequence_documents",
		Description: "List or copy pedagogical sequence documents into a cahier de textes (cahier_id is auto-resolved if omitted).",
		InputSchema: objSchema(map[string]any{
			"session_id": intProp("NetYPareo codeSeance"),
			"cahier_id":  intProp("Optional NetYPareo code_net_cahier (auto-resolved if omitted)"),
			"doc_values": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Optional sequence document checkbox values to copy (omit to list)"},
		}, []string{"session_id"}),
	}
}

func handleGetCahier(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		cahiers, err := netypareo.ListSessionCahiers(ctx, client, p.SessionID)
		return map[string]any{"session_id": p.SessionID, "cahiers": cahiers}, err
	})
}

func handleListCahierDocs(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		ref, err := netypareo.ResolveCahierRef(ctx, client, domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID})
		if err != nil {
			return nil, err
		}
		docs, err := netypareo.ListCahierDocuments(ctx, client, ref)
		return map[string]any{"cahier_id": ref.CahierID, "documents": docs}, err
	})
}

func handleUploadCahierDoc(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		ref, err := netypareo.ResolveCahierRef(ctx, client, domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID})
		if err != nil {
			return nil, err
		}
		res, err := netypareo.UploadCahierDocument(ctx, client, ref, p.FilePath)
		return map[string]any{"cahier_id": ref.CahierID, "uploaded": res}, err
	})
}

func handleDeleteCahierDoc(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		ref, err := netypareo.ResolveCahierRef(ctx, client, domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID})
		if err != nil {
			return nil, err
		}
		err = netypareo.DeleteCahierDocument(ctx, client, ref, p.FileToken)
		return map[string]any{"cahier_id": ref.CahierID, "deleted": true}, err
	})
}

func handleSequenceDocs(client *netypareo.Client) ToolHandler {
	return jsonToolHandler(func(ctx context.Context, p cahierDocParams) (any, error) {
		ref, err := netypareo.ResolveCahierRef(ctx, client, domain.CahierRef{SessionID: p.SessionID, CahierID: p.CahierID})
		if err != nil {
			return nil, err
		}
		if len(p.DocValues) > 0 {
			copied, err := netypareo.CopySequenceDocuments(ctx, client, ref, p.DocValues)
			return map[string]any{"cahier_id": ref.CahierID, "copied": copied}, err
		}
		docs, err := netypareo.ListSequenceDocuments(ctx, client, ref)
		return map[string]any{"cahier_id": ref.CahierID, "sequence_documents": docs}, err
	})
}
