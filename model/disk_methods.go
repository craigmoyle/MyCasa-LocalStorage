package model

import (
	"path/filepath"

	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/file"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/validate"
)

const defaultMountPath = "/mnt"

func (m *LSBLKModel) GetMountPoint(name string) string {
	// label and model come from the disk itself: keep only characters that validate.MountPoint accepts
	name = validate.SanitizeName(name)
	if name == "" {
		name = "Storage_" + m.Name
	}

	if m.Label != "" {
		name += "_" + validate.SanitizeName(m.Label)
	}

	if m.Model != "" {
		name += "_" + validate.SanitizeName(m.Model)
	}
	mountPoint := filepath.Join(defaultMountPath, name)
	if file.CheckNotExist(mountPoint) {
		return mountPoint
	}
	return mountPoint + "_" + m.Name
}
