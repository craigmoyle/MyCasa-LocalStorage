package mount

import (
	"strings"
	"time"

	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command"
)

func Mount(source string, mountpoint string, fstype *string, options *string) error {
	args := []string{"--verbose"}

	if fstype != nil && *fstype != "" {
		args = append(args, "-t", *fstype)
	}

	if options != nil && *options != "" {
		args = append(args, "-o", *options)
	}

	args = append(args, "--", source, mountpoint)

	if _, err := executeCommand("mount", args...); err != nil {
		return err
	}

	return nil
}

func UmountByMountPoint(mountpoint string) error {
	if _, err := executeCommand("umount", "--force", "--verbose", "--quiet", "--", mountpoint); err != nil {
		return err
	}

	return nil
}

func UmountByDevice(device string) error {
	if _, err := executeCommand("umount", "--force", "--verbose", "--quiet", "--recursive", "--", device); err != nil {
		return err
	}

	return nil
}

func executeCommand(name string, arg ...string) ([]byte, error) {
	timeout := 2 * time.Minute
	if strings.HasPrefix(name, "mkfs") {
		timeout = 30 * time.Minute
	}
	out, err := command.Run(timeout, name, arg...)
	println(string(out))
	return out, err
}
