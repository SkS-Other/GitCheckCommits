package windowstate

import (
	"path/filepath"
	"testing"
)

func TestSaveLoadWindowState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "window-state.json")
	if _, ok := Load(path); ok {
		t.Fatal("missing file should not load")
	}
	want := State{Width: 1400, Height: 900, X: 120, Y: 80}
	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, ok := Load(path)
	if !ok || got != want {
		t.Fatalf("Load = %+v, %v; want %+v", got, ok, want)
	}
	if err := Save(path, State{}); err != nil {
		t.Fatalf("Save invalid: %v", err)
	}
	if got, _ := Load(path); got != want {
		t.Fatalf("invalid state overwrote file: %+v", got)
	}
}
