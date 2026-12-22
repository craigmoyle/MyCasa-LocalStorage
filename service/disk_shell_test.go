package service

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IceWhaleTech/CasaOS-Common/utils/logger"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/model"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/config"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command/commandtest"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/validate"
)

func init() { logger.LogInitConsoleOnly() }

// fakeBlockDevice is what os.Lstat returns for a node in /dev.
type fakeBlockDevice struct{ fs.FileInfo }

func (fakeBlockDevice) Mode() fs.FileMode { return fs.ModeDevice | 0o660 }

// lsblkFixture: sda (system: sda1 /boot/efi, sda2 /), sdb (data: sdb1 mounted under /mnt), sdc (spare: sdc1 unmounted), loop9.
func lsblkFixture(mntRoot string) []byte {
	return commandtest.Lsblk(
		model.LSBLKModel{Name: "sda", Path: "/dev/sda", Type: "disk", Children: []model.LSBLKModel{
			{Name: "sda1", Path: "/dev/sda1", Type: "part", MountPoint: "/boot/efi"},
			{Name: "sda2", Path: "/dev/sda2", Type: "part", MountPoint: "/"},
		}},
		model.LSBLKModel{Name: "sdb", Path: "/dev/sdb", Type: "disk", Children: []model.LSBLKModel{
			{Name: "sdb1", Path: "/dev/sdb1", Type: "part", MountPoint: mntRoot + "/Storage_sdb1"},
		}},
		model.LSBLKModel{Name: "sdc", Path: "/dev/sdc", Type: "disk", Children: []model.LSBLKModel{
			{Name: "sdc1", Path: "/dev/sdc1", Type: "part"},
		}},
		model.LSBLKModel{Name: "loop9", Path: "/dev/loop9", Type: "loop"},
	)
}

// setup installs the fake executor, a fake /dev and temporary mount roots.
func setup(t *testing.T) (*commandtest.Recorder, string) {
	t.Helper()
	r := commandtest.Install(t)

	oldLstat, oldRoots, oldShell := validate.Lstat, validate.AllowedMountRoots, config.AppInfo.ShellPath
	root := t.TempDir()
	if err := os.Mkdir(root+"/mnt", 0o755); err != nil {
		t.Fatal(err)
	}
	r.Reply = func(name string, args []string) ([]byte, error) {
		if name == "lsblk" {
			return lsblkFixture(root + "/mnt"), nil
		}
		return nil, nil
	}
	validate.AllowedMountRoots = []string{root + "/mnt"}
	validate.Lstat = func(p string) (fs.FileInfo, error) {
		if strings.HasPrefix(p, "/dev/") {
			return fakeBlockDevice{}, nil
		}
		return os.Lstat(p)
	}
	config.AppInfo.ShellPath = "/usr/share/casaos/shell"
	t.Cleanup(func() {
		validate.Lstat, validate.AllowedMountRoots, config.AppInfo.ShellPath = oldLstat, oldRoots, oldShell
	})

	return r, root + "/mnt"
}

var hostileDevices = []string{
	"/dev/loop9; touch /tmp/pwned", "/dev/sdc1;reboot", "/dev/sdc1$(id)", "/dev/sdc1`id`", "/dev/sdc1\nreboot", "/dev/sdc1 && id",
	"/dev/sdc1 | tee /x", "/dev/../etc/passwd", "--option=x", "-rf", "/dev/sdc1 -rf", "/dev/sdc1'", "", "/dev/" + strings.Repeat("a", 300),
}

func hostileMountPoints(root string) []string {
	return []string{
		root + "/x$(touch /tmp/pwned2)", root + "/x;reboot", root + "/x`id`", root + "/x\nid", root + "/x && id", root + "/x | tee y",
		root + "/../../etc", root + "/--option=x;", "-rf", "", "/etc", "/", root, root + "/x'y", root + "/é；reboot",
	}
}

// Replaces the old test that failed on main: the injected command used to reach "bash -c".
func TestMountDiskNeverExecutesHostileInput(t *testing.T) {
	r, root := setup(t)
	d := &diskService{}

	cases := [][2]string{}
	for _, dev := range hostileDevices {
		cases = append(cases, [2]string{dev, root + "/ok"})
	}
	for _, mp := range hostileMountPoints(root) {
		cases = append(cases, [2]string{"/dev/sdc1", mp})
	}

	for _, c := range cases {
		if _, err := d.MountDisk(c[0], c[1]); !errors.Is(err, validate.ErrInvalid) {
			t.Errorf("MountDisk(%q, %q) = %v, want ErrInvalid", c[0], c[1], err)
		}
	}
	if m := r.Mutating(); len(m) != 0 {
		t.Fatalf("hostile input started programs: %q", m)
	}
	for _, needle := range []string{"touch", "reboot", "tee", "id"} {
		for _, c := range r.Calls() {
			for _, a := range c {
				if a == needle {
					t.Fatalf("payload %q reached the executor: %q", needle, c)
				}
			}
		}
	}
}

func TestMountDiskUsesArgumentVector(t *testing.T) {
	r, root := setup(t)
	d := &diskService{}

	// a mount point with a space and an unusual-but-legal name stays ONE argument and is never parsed
	mp := root + "/Storage_sdc1_Samsung SSD 860 (x)"
	if _, err := d.MountDisk("/dev/sdc1", mp); err != nil {
		t.Fatal(err)
	}

	calls := r.Find("/bin/bash")
	if len(calls) != 1 {
		t.Fatalf("want exactly one bash call, got %q", r.Calls())
	}
	want := []string{"/bin/bash", "-c", mountScript, "bash", "/usr/share/casaos/shell/local-storage-helper.sh", "/dev/sdc1", mp}
	if strings.Join(calls[0], "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("argv = %q, want %q", calls[0], want)
	}
	if strings.Contains(mountScript, "$(") || strings.Contains(mountScript, "dev") {
		t.Fatalf("script text must be constant and contain no values: %s", mountScript)
	}
	if _, err := os.Stat(mp); err != nil {
		t.Fatalf("mount point not created: %v", err)
	}
}

func TestMountDiskRejectsDeviceOutsideEnumeration(t *testing.T) {
	r, root := setup(t)
	d := &diskService{}

	// valid shape and exists as a block device, but lsblk does not list it
	if _, err := d.MountDisk("/dev/sdz1", root+"/ok"); !errors.Is(err, validate.ErrInvalid) {
		t.Fatalf("want ErrInvalid, got %v", err)
	}
	if len(r.Mutating()) != 0 {
		t.Fatalf("started programs: %q", r.Mutating())
	}
}

func TestMountDiskRejectsSymlinkEscape(t *testing.T) {
	r, root := setup(t)
	d := &diskService{}

	if err := os.Symlink(t.TempDir(), filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.MountDisk("/dev/sdc1", filepath.Join(root, "escape", "x")); !errors.Is(err, validate.ErrInvalid) {
		t.Fatalf("want ErrInvalid, got %v", err)
	}
	if len(r.Mutating()) != 0 {
		t.Fatalf("started programs: %q", r.Mutating())
	}
}

func TestUmountUSB(t *testing.T) {
	r, root := setup(t)
	d := &diskService{}

	for _, mp := range hostileMountPoints(root) {
		if err := d.UmountUSB(mp); !errors.Is(err, validate.ErrInvalid) {
			t.Errorf("UmountUSB(%q) = %v, want ErrInvalid", mp, err)
		}
	}
	if len(r.Calls()) != 0 {
		t.Fatalf("hostile input started programs: %q", r.Calls())
	}

	if err := d.UmountUSB(root + "/sdb1"); err != nil {
		t.Fatal(err)
	}
	want := []string{"udevil", "umount", "-f", root + "/sdb1"}
	if got := r.Calls(); len(got) != 1 || strings.Join(got[0], "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("calls = %q, want %q", got, want)
	}
}

func TestFormatDiskGuards(t *testing.T) {
	r, _ := setup(t)
	d := &diskService{}

	// system disk, its partitions (root, /boot/efi) and hostile paths are refused and nothing is formatted
	for _, dev := range append([]string{"/dev/sda", "/dev/sda1", "/dev/sda2", "/dev/sdz1"}, hostileDevices...) {
		if err := d.FormatDisk(dev); !errors.Is(err, validate.ErrInvalid) {
			t.Errorf("FormatDisk(%q) = %v, want ErrInvalid", dev, err)
		}
		if err := d.AddPartition(dev); !errors.Is(err, validate.ErrInvalid) {
			t.Errorf("AddPartition(%q) = %v, want ErrInvalid", dev, err)
		}
		if err := d.DeletePartition(dev); !errors.Is(err, validate.ErrInvalid) {
			t.Errorf("DeletePartition(%q) = %v, want ErrInvalid", dev, err)
		}
	}
	if m := r.Mutating(); len(m) != 0 {
		t.Fatalf("refused devices were touched: %q", m)
	}

	// a data partition (mounted under an allowed root) and a spare one can be formatted
	for _, dev := range []string{"/dev/sdb1", "/dev/sdc1"} {
		if err := d.FormatDisk(dev); err != nil {
			t.Fatalf("FormatDisk(%q) = %v", dev, err)
		}
	}
	if got := r.Find("mkfs.ext4"); len(got) != 2 || got[0][len(got[0])-1] != "/dev/sdb1" {
		t.Fatalf("mkfs calls = %q", got)
	}
}

func TestUmountPointAndRemoveDirRefusesSystemMounts(t *testing.T) {
	r, _ := setup(t)
	d := &diskService{}

	for _, mp := range []string{"/", "/boot", "/boot/efi", "/usr", "[SWAP]"} {
		if err := d.UmountPointAndRemoveDir(model.LSBLKModel{Path: "/dev/sda2", MountPoint: mp}); !errors.Is(err, validate.ErrInvalid) {
			t.Errorf("mount point %q: got %v, want ErrInvalid", mp, err)
		}
		child := model.LSBLKModel{Path: "/dev/sda", Children: []model.LSBLKModel{{MountPoint: mp}}}
		if err := d.UmountPointAndRemoveDir(child); !errors.Is(err, validate.ErrInvalid) {
			t.Errorf("child mount point %q: got %v, want ErrInvalid", mp, err)
		}
	}
	if len(r.Calls()) != 0 {
		t.Fatalf("started programs: %q", r.Calls())
	}
}

func TestExecutorsNeverGetShellStrings(t *testing.T) {
	r, root := setup(t)
	d := &diskService{}

	_, _ = d.MountDisk("/dev/sdc1", root+"/a")
	_ = d.FormatDisk("/dev/sdc1")
	_ = d.UmountUSB(root + "/a")

	for _, c := range r.Calls() {
		if c[0] == "/bin/bash" {
			if c[1] != "-c" || c[2] != mountScript {
				t.Fatalf("bash may only run the constant mount script, got %q", c)
			}
			continue
		}
		if c[0] == "bash" || c[0] == "sh" || c[0] == "/bin/sh" {
			t.Fatalf("shell started: %q", c)
		}
		if strings.ContainsAny(c[0], " ;&|$`") {
			t.Fatalf("program name looks like a command line: %q", c[0])
		}
	}
}
