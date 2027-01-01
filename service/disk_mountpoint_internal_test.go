package service

import (
	"os"
	"path/filepath"
	"testing"
)

// After unmounting, anything left in the folder is on another disk or a mount underneath: removing it must not delete that.
func TestRemoveMountPointKeepsWhatIsInIt(t *testing.T) {
	empty, full := filepath.Join(t.TempDir(), "empty"), t.TempDir()
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(full, "keep")
	if err := os.WriteFile(keep, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, dir := range []string{empty, full, filepath.Join(full, "not-there")} {
		if err := removeMountPoint(dir); err != nil {
			t.Errorf("%s: %v", dir, err)
		}
	}
	if _, err := os.Stat(empty); !os.IsNotExist(err) {
		t.Error("empty mount point was not removed")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Error("a file in the mount point was deleted")
	}
}
