package domain

import "testing"

func TestValidateCahierRefAndUploadSize(t *testing.T) {
	if err := ValidateCahierRef(CahierRef{SessionID: 300001, CahierID: 500001}); err != nil {
		t.Fatalf("expected valid ref, got %v", err)
	}
	if err := ValidateCahierRef(CahierRef{SessionID: 300001, CahierID: 0}); err == nil {
		t.Fatal("expected error for missing cahier_id")
	}
	if err := ValidateUploadSize(1024); err != nil {
		t.Fatalf("expected valid size, got %v", err)
	}
	if err := ValidateUploadSize(0); err == nil {
		t.Fatal("expected error for empty file")
	}
	if err := ValidateUploadSize(MaxDocumentBytes + 1); err == nil {
		t.Fatal("expected error for oversized file")
	}
}
