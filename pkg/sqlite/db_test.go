package sqlite

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IceWhaleTech/CasaOS-LocalStorage/service/model"
)

func TestRoundTrip(t *testing.T) {
	f := filepath.Join(t.TempDir(), "local-storage.db")

	db := GetDBByFile(f)
	src := "/DATA"
	if err := db.Create(&model.Merge{FSType: "fuse.mergerfs", MountPoint: "/mnt/merge_test", SourceBasePath: &src, SourceVolumes: []*model.Volume{{MountPoint: "/mnt/a"}}}).Error; err != nil {
		t.Fatal(err)
	}

	// reopen, as a service restart would
	var merges []model.Merge
	if err := GetDBByFile(f).Preload("SourceVolumes").Find(&merges).Error; err != nil {
		t.Fatal(err)
	}
	if len(merges) != 1 || merges[0].MountPoint != "/mnt/merge_test" || len(merges[0].SourceVolumes) != 1 {
		t.Fatalf("unexpected rows: %+v", merges)
	}
}

// LS_LEGACY_DB points at a local-storage.db written by an older binary; it is copied, never modified.
func TestOpenLegacyDB(t *testing.T) {
	legacy := os.Getenv("LS_LEGACY_DB")
	if legacy == "" {
		t.Skip("LS_LEGACY_DB not set")
	}

	b, err := os.ReadFile(legacy)
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "local-storage.db")
	if err := os.WriteFile(f, b, 0o600); err != nil {
		t.Fatal(err)
	}

	db := GetDBByFile(f)

	var n int64
	if err := db.Model(&model.Merge{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	t.Logf("legacy merges: %d", n)

	if err := db.Create(&model.Merge{MountPoint: "/mnt/merge_legacy_test"}).Error; err != nil {
		t.Fatal(err)
	}
	var integrity string
	if err := db.Raw("PRAGMA integrity_check").Scan(&integrity).Error; err != nil || integrity != "ok" {
		t.Fatalf("integrity_check = %q, err %v", integrity, err)
	}
}
