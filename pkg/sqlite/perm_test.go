package sqlite

import (
	"os"
	"testing"
)

func TestGetGlobalDBIsPrivate(t *testing.T) {
	_gdb = nil
	dir := t.TempDir() + "/db"
	os.Mkdir(dir, 0o700)
	os.Chmod(dir, 0o777)
	os.WriteFile(dir+"/local-storage.db", nil, 0o600)
	os.Chmod(dir+"/local-storage.db", 0o644)

	GetGlobalDB(dir)

	for path, want := range map[string]os.FileMode{dir: 0o700, dir + "/local-storage.db": 0o600} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v, want %o (%v)", path, info.Mode(), want, err)
		}
	}
}
