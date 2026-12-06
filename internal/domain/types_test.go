package domain

import "testing"

func TestFormatTimeRange(t *testing.T) {
	got := FormatTimeRange(540, 240)
	if got != "09h00 - 13h00" {
		t.Fatalf("expected 09h00 - 13h00, got %s", got)
	}
}

func TestValidateDateFR(t *testing.T) {
	if err := ValidateDateFR("06/12/2026"); err != nil {
		t.Fatalf("expected valid date, got error: %v", err)
	}
	if err := ValidateDateFR("2026-12-06"); err == nil {
		t.Fatal("expected error for ISO date format")
	}
	if err := ValidateDateFR("31/02/2026"); err == nil {
		t.Fatal("expected error for invalid calendar date")
	}
}

func TestParseGrade(t *testing.T) {
	cases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"", "", false},
		{"18", "18.00", false},
		{"16,5", "16.50", false},
		{"0", "0.00", false},
		{"20.0", "20.00", false},
		{"20.5", "", true},
		{"-1", "", true},
		{"abc", "", true},
	}

	for _, tc := range cases {
		got, err := ParseGrade(tc.raw)
		if tc.wantErr && err == nil {
			t.Errorf("ParseGrade(%q): expected error", tc.raw)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("ParseGrade(%q): unexpected error: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Errorf("ParseGrade(%q): got %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	got := NormalizeName("  ÉLÈVE   Léa-Marie  ")
	if got != "eleve lea-marie" {
		t.Fatalf("expected 'eleve lea-marie', got %q", got)
	}
}
