package domain

import "fmt"

// MaxDocumentBytes is NetYParéo's 5 MiB upload limit for cahier de textes documents.
const MaxDocumentBytes = 5 * 1024 * 1024

// CahierRef identifies a saved cahier de textes tied to a teaching session.
type CahierRef struct {
	SessionID int `json:"session_id"`
	CahierID  int `json:"cahier_id"`
}

// CahierTexte represents a saved cahier de textes attached to a teaching session.
type CahierTexte struct {
	CahierID    int    `json:"cahier_id"`
	SessionID   int    `json:"session_id"`
	Title       string `json:"title"`
	ContentHTML string `json:"content_html,omitempty"`
}

// CahierDocument represents one file attached to a cahier de textes.
type CahierDocument struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Owner       string `json:"owner"`
	ModifiedAt  string `json:"modified_at"`
	FileToken   string `json:"file_token"`
	DownloadURL string `json:"download_url"`
}

// SequenceDocument represents a selectable document from the sequence copy modal.
type SequenceDocument struct {
	FieldName string `json:"field_name"`
	Value     string `json:"value"`
	Label     string `json:"label"`
}

// UploadResult summarizes a successful file upload to a cahier de textes.
type UploadResult struct {
	FileResourceID int    `json:"file_resource_id"`
	Name           string `json:"name"`
	MimeType       string `json:"mime_type"`
	FileSystemPath string `json:"file_system_path"`
}

// ValidateCahierRef checks that both session and cahier IDs are positive.
func ValidateCahierRef(ref CahierRef) error {
	if ref.SessionID <= 0 || ref.CahierID <= 0 {
		return fmt.Errorf("session_id et cahier_id requis (recu session=%d cahier=%d)", ref.SessionID, ref.CahierID)
	}
	return nil
}

// ValidateUploadSize enforces NetYParéo's 5 MiB maximum file size.
func ValidateUploadSize(size int) error {
	if size <= 0 {
		return fmt.Errorf("fichier vide impossible a televerser")
	}
	if size > MaxDocumentBytes {
		return fmt.Errorf("fichier trop volumineux (%d octets, max %d octets)", size, MaxDocumentBytes)
	}
	return nil
}
