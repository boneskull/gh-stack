// internal/state/state_test.go
package state_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boneskull/gh-stack/internal/state"
)

func TestRestackState(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	os.Mkdir(gitDir, 0755)

	s := &state.RestackState{
		Current:      "feature-b",
		Pending:      []string{"feature-c", "feature-d"},
		OriginalHead: "abc123",
	}

	err := state.Save(gitDir, s)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := state.Load(gitDir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Current != s.Current {
		t.Errorf("Current mismatch: %q != %q", loaded.Current, s.Current)
	}
	if len(loaded.Pending) != len(s.Pending) {
		t.Errorf("Pending length mismatch")
	}
}

func TestRestackStateNotExists(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	os.Mkdir(gitDir, 0755)

	_, err := state.Load(gitDir)
	if err == nil {
		t.Error("expected error when state doesn't exist")
	}
}

func TestSubmitState(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatal(err)
	}

	s := &state.RestackState{
		Current:      "feature-b",
		Pending:      []string{"feature-c"},
		OriginalHead: "abc123",
		Operation:    state.OperationSubmit,
		UpdateOnly:   true,
		Branches:     []string{"feature-a", "feature-b", "feature-c"},
	}

	if err := state.Save(gitDir, s); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := state.Load(gitDir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Operation != state.OperationSubmit {
		t.Errorf("expected operation %q, got %q", state.OperationSubmit, loaded.Operation)
	}
	if !loaded.UpdateOnly {
		t.Error("expected UpdateOnly to be true")
	}
	if len(loaded.Branches) != 3 {
		t.Errorf("expected 3 branches, got %d", len(loaded.Branches))
	}
	if loaded.Branches[0] != "feature-a" {
		t.Errorf("expected first branch %q, got %q", "feature-a", loaded.Branches[0])
	}
}

func TestSubmitStatePushOnly(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatal(err)
	}

	s := &state.RestackState{
		Current:      "feature-b",
		Pending:      []string{"feature-c"},
		OriginalHead: "abc123",
		Operation:    state.OperationSubmit,
		PushOnly:     true,
		Branches:     []string{"feature-a", "feature-b", "feature-c"},
	}

	if err := state.Save(gitDir, s); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := state.Load(gitDir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Operation != state.OperationSubmit {
		t.Errorf("expected operation %q, got %q", state.OperationSubmit, loaded.Operation)
	}
	if !loaded.PushOnly {
		t.Error("expected PushOnly to be true")
	}
	if loaded.UpdateOnly {
		t.Error("expected UpdateOnly to be false")
	}
}

func TestSubmitStateYes(t *testing.T) {
	tests := []struct {
		name           string
		st             *state.RestackState
		legacyJSON     string
		wantYes        bool
		wantUpdateOnly bool
		wantYesKey     bool
	}{
		{
			name: "saved_true",
			st: &state.RestackState{
				Current:      "feature-b",
				Pending:      []string{"feature-c"},
				OriginalHead: "abc123",
				Operation:    state.OperationSubmit,
				UpdateOnly:   true,
				Yes:          true,
				Branches:     []string{"feature-a", "feature-b", "feature-c"},
			},
			wantYes:        true,
			wantUpdateOnly: true,
			wantYesKey:     true,
		},
		{
			name: "saved_false_omitted",
			st: &state.RestackState{
				Current:      "feature-b",
				Pending:      []string{"feature-c"},
				OriginalHead: "abc123",
				Operation:    state.OperationSubmit,
				Branches:     []string{"feature-a", "feature-b", "feature-c"},
			},
			wantYes:    false,
			wantYesKey: false,
		},
		{
			name: "legacy_missing_yes_defaults_false",
			legacyJSON: `{
  "current": "feature-b",
  "pending": ["feature-c"],
  "original_head": "abc123",
  "operation": "submit",
  "update_only": true,
  "branches": ["feature-a", "feature-b", "feature-c"]
}`,
			wantYes:        false,
			wantUpdateOnly: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gitDir := filepath.Join(t.TempDir(), ".git")
			if err := os.MkdirAll(gitDir, 0755); err != nil {
				t.Fatal(err)
			}
			statePath := filepath.Join(gitDir, "STACK_CASCADE_STATE")
			if tt.legacyJSON != "" {
				if err := os.WriteFile(statePath, []byte(tt.legacyJSON), 0644); err != nil {
					t.Fatalf("WriteFile failed: %v", err)
				}
			} else {
				if err := state.Save(gitDir, tt.st); err != nil {
					t.Fatalf("Save failed: %v", err)
				}
				raw, err := os.ReadFile(statePath)
				if err != nil {
					t.Fatalf("ReadFile failed: %v", err)
				}
				if got := strings.Contains(string(raw), `"yes"`); got != tt.wantYesKey {
					t.Errorf("JSON contains yes = %v, want %v:\n%s", got, tt.wantYesKey, raw)
				}
			}

			loaded, err := state.Load(gitDir)
			if err != nil {
				t.Fatalf("Load failed: %v", err)
			}
			if loaded.Operation != state.OperationSubmit {
				t.Errorf("Operation = %q, want %q", loaded.Operation, state.OperationSubmit)
			}
			if loaded.Yes != tt.wantYes {
				t.Errorf("Yes = %v, want %v", loaded.Yes, tt.wantYes)
			}
			if loaded.UpdateOnly != tt.wantUpdateOnly {
				t.Errorf("UpdateOnly = %v, want %v", loaded.UpdateOnly, tt.wantUpdateOnly)
			}
		})
	}
}
