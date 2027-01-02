package v2

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IceWhaleTech/CasaOS-Common/utils/logger"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/codegen"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command/commandtest"
	"github.com/moby/sys/mountinfo"
)

type noMounts struct{}

func (noMounts) GetMounts(mountinfo.FilterFunc) ([]*mountinfo.Info, error) { return nil, nil }

// passwords travel in the options (cifs) and in the source (sshfs, URLs); neither may be logged.
func TestMountLogsNoSecrets(t *testing.T) {
	empty, full := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "f"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	out := commandtest.Output(t, func() {
		logger.LogInitConsoleOnly()
		commandtest.Install(t).Reply = func(string, []string) ([]byte, error) { return nil, errors.New("mount failed") }
		s := &LocalStorageService{_mountinfo: noMounts{}}
		for _, dir := range []string{full, empty, filepath.Join(full, "f")} { // not empty, mount fails, not a directory
			source, fstype, options := "u:S3CR3T@host:/", "cifs", "password=S3CR3T"
			if _, err := s.Mount(codegen.Mount{MountPoint: dir, Source: &source, Fstype: &fstype, Options: &options}); err == nil {
				panic("expected an error")
			}
		}
	})
	if !strings.Contains(out, "mount failed") || strings.Contains(out, "S3CR3T") {
		t.Fatalf("log: %s", out)
	}
}
