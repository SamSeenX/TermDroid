package bridge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureCapturesDirAtCreatesAndRecreates(t *testing.T) {
	base := t.TempDir()

	dir, err := EnsureCapturesDirAt(base)
	if err != nil {
		t.Fatalf("unexpected error creating captures dir: %v", err)
	}

	expected := filepath.Join(base, "Downloads", "TermDroid")
	if dir != expected {
		t.Fatalf("expected %s, got %s", expected, dir)
	}

	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf("expected directory to exist at %s: %v", dir, err)
	}

	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("failed to delete directory: %v", err)
	}

	recreated, err := EnsureCapturesDirAt(base)
	if err != nil {
		t.Fatalf("unexpected error recreating captures dir: %v", err)
	}

	info, err = os.Stat(recreated)
	if err != nil || !info.IsDir() {
		t.Fatalf("expected directory to be recreated at %s: %v", recreated, err)
	}
}

func TestResolveCapturePathDefaultAndCustom(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	shotPath, err := ResolveCapturePath("", "termdroid-", ".png")
	if err != nil {
		t.Fatalf("ResolveCapturePath default failed: %v", err)
	}

	expectedDir := filepath.Join(tmpHome, "Downloads", "TermDroid")
	if filepath.Dir(shotPath) != expectedDir {
		t.Fatalf("expected parent %s, got %s", expectedDir, filepath.Dir(shotPath))
	}
	if !strings.HasPrefix(filepath.Base(shotPath), "termdroid-") || !strings.HasSuffix(shotPath, ".png") {
		t.Fatalf("unexpected screenshot filename: %s", shotPath)
	}

	if err := os.RemoveAll(expectedDir); err != nil {
		t.Fatalf("failed to remove captures dir: %v", err)
	}

	recPath, err := ResolveCapturePath("", "termdroid-recording-", ".mp4")
	if err != nil {
		t.Fatalf("ResolveCapturePath after delete failed: %v", err)
	}
	if _, err := os.Stat(expectedDir); err != nil {
		t.Fatalf("expected captures dir to be recreated before recording: %v", err)
	}
	if !strings.HasPrefix(filepath.Base(recPath), "termdroid-recording-") || !strings.HasSuffix(recPath, ".mp4") {
		t.Fatalf("unexpected recording filename: %s", recPath)
	}

	customPath := filepath.Join(tmpHome, "CustomCaptures", "nested", "clip.mp4")
	resolvedCustom, err := ResolveCapturePath(customPath, "termdroid-recording-", ".mp4")
	if err != nil {
		t.Fatalf("ResolveCapturePath custom failed: %v", err)
	}
	if resolvedCustom != customPath {
		t.Fatalf("expected %s, got %s", customPath, resolvedCustom)
	}
	if _, err := os.Stat(filepath.Dir(customPath)); err != nil {
		t.Fatalf("expected custom parent dir to exist: %v", err)
	}
}
