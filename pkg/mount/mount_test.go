package mount_test

import (
	"strings"
	"testing"

	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/mount"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command/commandtest"
)

func TestMountPrintsNoPassword(t *testing.T) {
	out := commandtest.Output(t, func() {
		r := commandtest.Install(t)
		r.Reply = func(string, []string) ([]byte, error) { return []byte("options: password=S3CR3T"), nil }
		fstype, options := "cifs", "username=u,password=S3CR3T"
		if err := mount.Mount("//host/share", "/mnt/x", &fstype, &options); err != nil {
			panic(err)
		}
	})
	if strings.Contains(out, "S3CR3T") {
		t.Fatalf("password printed: %s", out)
	}
}
