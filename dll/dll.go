//go:build windows

// Package dll loads the WinSparkle DLL.
package dll

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
)

const version = "0.9.4"

func init() {
	dir, err := install(filepath.Join(os.TempDir(), "WinSparkle-"+version+"-"+runtime.GOARCH))
	if err != nil {
		panic(err)
	}

	if err := os.Setenv("PATH", dir+";"+os.Getenv("PATH")); err != nil {
		panic(err)
	}
}

// install writes the embedded DLL to dir, replacing any copy that doesn't match it byte for byte.
func install(dir string) (string, error) {
	file := filepath.Join(dir, "WinSparkle.dll")
	if b, err := os.ReadFile(file); err == nil && bytes.Equal(b, dll) {
		return dir, nil
	}

	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return "", err
	}

	// Rename into place so a crash or concurrent start never leaves a partial DLL.
	tmp, err := os.CreateTemp(dir, "WinSparkle-*.dll")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(dll); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		return "", err
	}

	return dir, nil
}
