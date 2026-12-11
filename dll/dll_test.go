//go:build windows

package dll

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		existing []byte
	}{
		{name: "missing"},
		{name: "corrupted", existing: []byte("not a dll")},
		{name: "truncated", existing: dll[:len(dll)/2]},
		{name: "valid", existing: dll},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "WinSparkle.dll")
			if test.existing != nil {
				if err := os.WriteFile(file, test.existing, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			d, err := load(dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.Release(); err != nil {
				t.Fatal(err)
			}

			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(b, dll) {
				t.Error("DLL on disk does not match the embedded one")
			}

			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 {
				t.Errorf("expected only WinSparkle.dll in %s, found %d entries", dir, len(entries))
			}
		})
	}
}
