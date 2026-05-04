package server

import (
	"os"
	"path/filepath" 
	"testing"
)

func setupTemplates(t *testing.T) {
	wd, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(wd, "ui/templates")); err == nil {
			err := os.Chdir(wd)
			if err != nil {
				t.Fatalf("failed to chdir: %v", err)
			}
			return
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatal("could not find ui/templates directory")
		}
		wd = parent
	}
}
