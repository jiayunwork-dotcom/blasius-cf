package params

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLocalReadsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "in.json")
	body := `{"U":10,"nu":1.5e-5,"x":1}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	in, err := LoadLocal(path)
	if err != nil {
		t.Fatalf("LoadLocal: %v", err)
	}
	if in.U != 10 || in.Nu != 1.5e-5 || in.X != 1 {
		t.Errorf("loaded %+v", in)
	}
}

func TestLoadPlateReadsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.json")
	body := `{"U":10,"nu":1.5e-5,"L":0.5}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	in, err := LoadPlate(path)
	if err != nil {
		t.Fatalf("LoadPlate: %v", err)
	}
	if in.L != 0.5 {
		t.Errorf("loaded L = %g", in.L)
	}
}
