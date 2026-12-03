package storage_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookinghub/pkg/storage"
)

func TestWriteAndAppend(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "day.md")
	if err := storage.WriteText(p, "# Расписание\n"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "# Расписание\n" {
		t.Fatal("write/read mismatch:", string(b), err)
	}
	log := filepath.Join(dir, "app.log")
	if err := storage.AppendLog(log, "first"); err != nil {
		t.Fatal(err)
	}
	if err := storage.AppendLog(log, "second"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(log)
	if !strings.Contains(string(b), "first\nsecond\n") {
		t.Fatal("append mismatch:", string(b))
	}
}
