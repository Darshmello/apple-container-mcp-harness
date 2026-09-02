package exec

import "testing"

func TestValidateContainerID_Empty(t *testing.T) {
	if err := ValidateContainerID(""); err == nil {
		t.Fatal("expected error for empty container id, got nil")
	}
}

func TestValidateContainerID_LeadingDash(t *testing.T) {
	if err := ValidateContainerID("--rm"); err == nil {
		t.Fatal("expected error for container id starting with -, got nil")
	}
}

func TestValidateContainerID_Valid(t *testing.T) {
	for _, id := range []string{"my-container", "web_1", "abc123", "c.1"} {
		if err := ValidateContainerID(id); err != nil {
			t.Fatalf("expected %q to be valid, got error: %v", id, err)
		}
	}
}

func TestRequireApproval_DeniedByDefault(t *testing.T) {
	ex := NewExecutor(false)
	if err := ex.RequireApproval("exec_into"); err == nil {
		t.Fatal("expected RequireApproval to fail without --auto-approve, got nil")
	}
}

func TestRequireApproval_AllowedWithAutoApprove(t *testing.T) {
	ex := NewExecutor(true)
	if err := ex.RequireApproval("exec_into"); err != nil {
		t.Fatalf("expected RequireApproval to pass with auto-approve set, got: %v", err)
	}
}
