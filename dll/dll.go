//go:build windows

// Package dll loads the WinSparkle DLL.
package dll

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

const version = "0.9.4"

func init() {
	dir := filepath.Join(os.TempDir(), "WinSparkle-"+version+"-"+runtime.GOARCH)
	if _, err := load(dir); err != nil {
		panic(err)
	}

	if err := os.Setenv("PATH", dir+";"+os.Getenv("PATH")); err != nil {
		panic(err)
	}
}

// load loads the DLL from dir, writing it first if it's missing or fails to load.
// Once loaded, winsparkle's lookup by name resolves to this module.
func load(dir string) (*syscall.DLL, error) {
	file := filepath.Join(dir, "WinSparkle.dll")
	if d, err := syscall.LoadDLL(file); err == nil {
		return d, nil
	}
	if err := write(dir, file); err != nil {
		return nil, err
	}
	return syscall.LoadDLL(file)
}

// write renames the DLL into place so a crash or concurrent start never leaves a partial file.
func write(dir, file string) error {
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "WinSparkle-*.dll")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(dll); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), file)
}
