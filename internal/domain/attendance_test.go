package domain

import "testing"

func TestValidateEmargementAction(t *testing.T) {
	if err := ValidateEmargementAction(EmargementAction{SessionID: 300001, Action: "cancel"}); err != nil {
		t.Fatalf("expected valid cancel action, got %v", err)
	}
	if err := ValidateEmargementAction(EmargementAction{SessionID: 300001, StudentID: 600001, Action: "absent"}); err != nil {
		t.Fatalf("expected valid absent action, got %v", err)
	}
	if err := ValidateEmargementAction(EmargementAction{SessionID: 300001, Action: "absent"}); err == nil {
		t.Fatal("expected error when student_id is missing for absent")
	}
	if err := ValidateEmargementAction(EmargementAction{SessionID: 0, Action: "sign"}); err == nil {
		t.Fatal("expected error when session_id is 0")
	}
	if err := ValidateEmargementAction(EmargementAction{SessionID: 300001, Action: "bogus"}); err == nil {
		t.Fatal("expected error for unknown action")
	}
}
