package models

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExportForReview writes every model as .glb into the directory
// SHECHU_MODELS_DIR names, for looking at in a viewer or a contact sheet;
// without it, it does nothing.
func TestExportForReview(t *testing.T) {
	dir := os.Getenv("SHECHU_MODELS_DIR")
	if dir == "" {
		t.Skip("SHECHU_MODELS_DIR not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, b := range buildAll(t) {
		if err := os.WriteFile(filepath.Join(dir, b.spec.Name()+".glb"), b.model.GLB, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
