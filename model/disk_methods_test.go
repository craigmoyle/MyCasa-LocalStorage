package model

import (
	"testing"

	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/validate"
)

// The mount point is derived from the disk's own label and model: hostile characters must not survive.
func TestGetMountPointSanitizesLabelAndModel(t *testing.T) {
	m := LSBLKModel{Name: "sdb1", Label: "x$(touch /tmp/pwned2);`id`", Model: "Tom's SSD\nrm"}

	mp := m.GetMountPoint("")

	if err := validate.MountPointSyntax(mp); err != nil {
		t.Fatalf("%q: %v", mp, err)
	}
}
