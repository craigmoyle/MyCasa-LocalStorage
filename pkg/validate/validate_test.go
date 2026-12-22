package validate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var hostile = []string{
	"", ";reboot", "$(id)", "`id`", "a\nb", "a\rb", "a && b", "a || b", "a | tee x", "a > b", "a < b",
	"../../etc/passwd", "--option=x", "-rf", "a b", "a'b", `a"b`, `a\b`, "a*b", "a?b", "a!b", "a#b", "a~b",
	"a{b}", "a[b]", "a%b", "a^b", "a\x00b", "a\tb", "é；reboot", "a\u202eb", "a\u200bb", strings.Repeat("a", 300),
}

func TestDevicePath(t *testing.T) {
	good := []string{"/dev/sda", "/dev/sdb1", "/dev/nvme0n1p2", "/dev/mapper/vg--0-lv_data", "/dev/md0", "/dev/loop9", "/dev/disk/by-id/ata-WDC_WD10.1"}
	for _, p := range good {
		if err := DevicePath(p); err != nil {
			t.Errorf("DevicePath(%q) = %v, want nil", p, err)
		}
	}

	bad := []string{
		"sda", "/dev", "/dev/", "/dev/sda/", "/dev//sda", "/dev/./sda", "/dev/../etc/passwd", "/dev/sda/..", "/etc/passwd", "/DEV/sda",
		"/dev/sda1; touch /tmp/pwned", "/dev/loop9;reboot", "/dev/sda$(id)", "/dev/sda`id`", "/dev/sda\nreboot", "/dev/sda && id",
		"/dev/sda | tee /x", "/dev/sda --option=x", "/dev/sda -rf", "/dev/sda'", `/dev/sda"`, "/dev/sdé", "/dev/sda；reboot",
		"-rf", "--option=x", "/dev/" + strings.Repeat("a", 300),
	}
	for _, p := range append(bad, hostile...) {
		err := DevicePath(p)
		if err == nil {
			t.Errorf("DevicePath(%q) = nil, want error", p)
		} else if !errors.Is(err, ErrInvalid) {
			t.Errorf("DevicePath(%q) error does not wrap ErrInvalid: %v", p, err)
		}
	}
}

func TestMountPointSyntax(t *testing.T) {
	good := []string{
		"/mnt/Storage_sda1", "/mnt/Storage_sda1_Samsung SSD 860", "/media/sdb1", "/DATA/Backup (1)", "/mnt/Généric-Disk",
		"/mnt/Storage_sda_Generic- SD/MMC", "/mnt/a.b+c,d@e=f:g",
	}
	for _, p := range good {
		if err := MountPointSyntax(p); err != nil {
			t.Errorf("MountPointSyntax(%q) = %v, want nil", p, err)
		}
	}

	bad := []string{
		"/mnt", "/mnt/", "/DATA", "/media", "/", "/etc", "/boot", "/mntx/a", "/dev/sda", "mnt/a", "./mnt/a",
		"/mnt/x;reboot", "/mnt/x$(touch /tmp/pwned2)", "/mnt/x`id`", "/mnt/x\nid", "/mnt/x && id", "/mnt/x | tee y",
		"/mnt/../etc", "/mnt/a/../../etc", "/mnt/..", "/mnt/a/.", "/mnt//a", "/mnt/a/", "/mnt/ a", "/mnt/a /b",
		"/mnt/--option=x;", "/mnt/x'y", `/mnt/x"y`, `/mnt/x\y`, "/mnt/x*", "/mnt/x?", "/mnt/x>y", "/mnt/x\x00", "/mnt/x；reboot",
		"/mnt/x\u202eexe.txt", "/mnt/" + strings.Repeat("a", 300), "/mnt/\xff\xfe",
	}
	for _, p := range append(bad, hostile...) {
		err := MountPointSyntax(p)
		if err == nil {
			t.Errorf("MountPointSyntax(%q) = nil, want error", p)
		} else if !errors.Is(err, ErrInvalid) {
			t.Errorf("MountPointSyntax(%q) error does not wrap ErrInvalid: %v", p, err)
		}
	}
}

func TestMountPointSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	old := AllowedMountRoots
	AllowedMountRoots = []string{filepath.Join(root, "mnt")}
	t.Cleanup(func() { AllowedMountRoots = old })

	if err := os.Mkdir(filepath.Join(root, "mnt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "mnt", "escape")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "mnt", "real"), 0o755); err != nil {
		t.Fatal(err)
	}

	for _, p := range []string{"escape", "escape/new", "escape/a/b"} {
		if err := MountPoint(filepath.Join(root, "mnt", p)); !errors.Is(err, ErrInvalid) {
			t.Errorf("MountPoint(%q) = %v, want ErrInvalid", p, err)
		}
	}
	for _, p := range []string{"real", "real/new", "brand-new"} {
		if err := MountPoint(filepath.Join(root, "mnt", p)); err != nil {
			t.Errorf("MountPoint(%q) = %v, want nil", p, err)
		}
	}
}

func TestSanitizeName(t *testing.T) {
	for in, want := range map[string]string{
		"Samsung SSD 860": "Samsung SSD 860", "Tom's disk": "Tom_s disk", "a;b$(c)": "a_b_(c)", "é": "é", "SD/MMC": "SD/MMC", "a\nb": "a_b", "../x": "_/x", " a / b ": "a/b", "a ": "a",
	} {
		if got := SanitizeName(in); got != want {
			t.Errorf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBlockDeviceRejectsRegularFile(t *testing.T) {
	if err := BlockDevice("/dev/definitely-not-here"); !errors.Is(err, ErrInvalid) {
		t.Errorf("want ErrInvalid, got %v", err)
	}
}
