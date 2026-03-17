package main

import (
	"testing"
	"time"
)

func TestBuildMeta(t *testing.T) {
	files := []FileInfo{
		{Path: "main.pb", Type: FileTypeSource, SizeBytes: 100, ModTime: "2026-01-01T00:00:00Z", SHA256: "abc123"},
		{Path: "types.pbi", Type: FileTypeInclude, SizeBytes: 200, ModTime: "2026-01-01T00:00:00Z", SHA256: "def456"},
	}

	meta := BuildMeta(files, time.Now())

	if meta.Version != Version {
		t.Errorf("expected version %s, got %s", Version, meta.Version)
	}
	if meta.FileCount != 2 {
		t.Errorf("expected 2 files, got %d", meta.FileCount)
	}
	if meta.ProjectHash == "" {
		t.Error("expected non-empty project hash")
	}
	if len(meta.Files) != 2 {
		t.Errorf("expected 2 file entries, got %d", len(meta.Files))
	}
}

func TestComputeProjectHash(t *testing.T) {
	files := []FileInfo{
		{Path: "a.pb", SHA256: "hash1", SizeBytes: 100},
		{Path: "b.pb", SHA256: "hash2", SizeBytes: 200},
	}

	hash1 := computeProjectHash(files)
	hash2 := computeProjectHash(files)

	if hash1 != hash2 {
		t.Error("expected deterministic hash")
	}
	if hash1 == "" {
		t.Error("expected non-empty hash")
	}
}

func TestComputeProjectHashOrder(t *testing.T) {
	files1 := []FileInfo{
		{Path: "a.pb", SHA256: "hash1", SizeBytes: 100},
		{Path: "b.pb", SHA256: "hash2", SizeBytes: 200},
	}
	files2 := []FileInfo{
		{Path: "b.pb", SHA256: "hash2", SizeBytes: 200},
		{Path: "a.pb", SHA256: "hash1", SizeBytes: 100},
	}

	hash1 := computeProjectHash(files1)
	hash2 := computeProjectHash(files2)

	if hash1 != hash2 {
		t.Error("hash should be order-independent")
	}
}

func TestMetaDuration(t *testing.T) {
	start := time.Now().Add(-100 * time.Millisecond)
	files := []FileInfo{{Path: "a.pb"}}

	meta := BuildMeta(files, start)
	if meta.Duration == "" {
		t.Error("expected non-empty duration")
	}
}
