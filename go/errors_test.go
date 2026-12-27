package main

import (
	"errors"
	"os"
	"testing"
)

func TestProcessFileMissing(t *testing.T) {
	err := processFile("definitely_no_such_file_xyz.txt")
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected wrapped ErrNotExist, got %v", err)
	}
}

func TestProcessFileOk(t *testing.T) {
	f, err := os.CreateTemp("", "lab6-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	name := f.Name()
	defer os.Remove(name)
	_, _ = f.WriteString("data")
	_ = f.Close()
	if err := processFile(name); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestProcessFileEmpty(t *testing.T) {
	f, _ := os.CreateTemp("", "lab6-empty-*.txt")
	name := f.Name()
	_ = f.Close()
	defer os.Remove(name)
	if err := processFile(name); err == nil {
		t.Error("expected error for empty file")
	}
}

func TestSafeCall(t *testing.T) {
	tests := []struct {
		name    string
		in      int
		wantRes int
		wantErr bool
	}{
		{"positive", 7, 7, false},
		{"zero", 0, 0, true},
		{"negative", -3, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := safeCall(tt.in)
			if res != tt.wantRes || (err != nil) != tt.wantErr {
				t.Errorf("safeCall(%d) = (%d, %v), want (%d, err=%v)",
					tt.in, res, err, tt.wantRes, tt.wantErr)
			}
		})
	}
}
