package file

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestHelpersKeepModes(t *testing.T) {
	defer syscall.Umask(syscall.Umask(0o022))
	dir := filepath.Join(t.TempDir(), "a", "b")
	mode := func(p string) os.FileMode {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		return info.Mode().Perm()
	}

	if err := IsNotExistMkDir(dir); err != nil || mode(dir) != 0o777 || mode(filepath.Dir(dir)) != 0o755 {
		t.Fatalf("mkdir: %v", err)
	}
	if empty, err := IsDirEmpty(dir); err != nil || !empty {
		t.Fatalf("empty %v, err %v", empty, err)
	}
	p := filepath.Join(dir, "f")
	if err := WriteToPath([]byte("long content"), dir, "f"); err != nil || mode(p) != 0o644 {
		t.Fatalf("write: %v", err)
	}
	if err := os.Chmod(p, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteToPath([]byte("x"), dir+"/", "f"); err != nil || mode(p) != 0o600 || string(ReadFullFile(p)) != "x" {
		t.Fatalf("rewrite: %v", err)
	}
	if empty, err := IsDirEmpty(dir); err != nil || empty {
		t.Fatalf("empty %v, err %v", empty, err)
	}
	if err := RMDir(dir); err != nil || Exists(dir) || !CheckNotExist(p) || len(ReadFullFile(p)) != 0 {
		t.Fatalf("rmdir: %v", err)
	}
}
