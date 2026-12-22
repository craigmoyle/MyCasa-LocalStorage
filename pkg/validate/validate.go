// Package validate checks device paths and mount points that come from outside the process
// (HTTP bodies, the database, device labels) before they reach mount, mkfs and friends.
package validate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrInvalid wraps every validation failure so callers can map it to HTTP 400.
var ErrInvalid = errors.New("invalid argument")

// AllowedMountRoots are the directories a disk may be mounted under. Tests override it.
var AllowedMountRoots = []string{"/DATA", "/mnt", "/media"}

// Lstat is replaceable in tests (they cannot create nodes in /dev).
var Lstat = os.Lstat

const maxPathLen = 255

var deviceRe = regexp.MustCompile(`^/dev/[A-Za-z0-9._/-]+$`)

func invalid(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, a...))
}

// DevicePath checks the shape of a block device path such as /dev/sdb1. It does not touch the filesystem.
func DevicePath(p string) error {
	switch {
	case len(p) > maxPathLen:
		return invalid("device path too long")
	case !deviceRe.MatchString(p):
		return invalid("device path must match %s", deviceRe)
	case filepath.Clean(p) != p:
		return invalid("device path is not clean")
	case hasDotDot(p):
		return invalid("device path must not contain ..")
	}
	return nil
}

// BlockDevice checks the shape of the path and that it exists as a block device (not a symlink or character device).
func BlockDevice(p string) error {
	if err := DevicePath(p); err != nil {
		return err
	}
	fi, err := Lstat(p)
	if err != nil {
		return invalid("device %s: %v", p, err)
	}
	if fi.Mode()&os.ModeDevice == 0 || fi.Mode()&os.ModeCharDevice != 0 {
		return invalid("%s is not a block device", p)
	}
	return nil
}

// MountPointSyntax checks that p is a clean absolute path strictly below one of AllowedMountRoots,
// without "..", control characters or shell metacharacters. Spaces and Unicode letters are allowed:
// disk labels and models contain them and no shell ever sees the value.
func MountPointSyntax(p string) error {
	if p == "" || len(p) > maxPathLen || !utf8.ValidString(p) {
		return invalid("mount point is empty, too long or not UTF-8")
	}
	if !filepath.IsAbs(p) || filepath.Clean(p) != p || hasDotDot(p) {
		return invalid("mount point must be a clean absolute path without ..")
	}
	if !UnderRoots(p) {
		return invalid("mount point must be below one of %v", AllowedMountRoots)
	}
	for _, comp := range strings.Split(p[1:], "/") {
		if comp != strings.TrimSpace(comp) {
			return invalid("mount point component has leading or trailing space")
		}
		for _, r := range comp {
			if !okRune(r) {
				return invalid("mount point contains character %q", r)
			}
		}
	}
	return nil
}

// UnderRoots reports whether p is lexically below one of AllowedMountRoots. Used on mount points that lsblk
// reports, where only "is this a system mount?" matters.
func UnderRoots(p string) bool {
	if filepath.Clean(p) != p || hasDotDot(p) {
		return false
	}
	for _, root := range AllowedMountRoots {
		if strings.HasPrefix(p, root+"/") {
			return true
		}
	}
	return false
}

// MountPoint is MountPointSyntax plus a check that no existing part of the path is a symlink leading outside the allowed roots.
func MountPoint(p string) error {
	if err := MountPointSyntax(p); err != nil {
		return err
	}
	// Resolve the deepest ancestor that exists (the mount point itself may not exist yet).
	existing := p
	for {
		if _, err := os.Lstat(existing); err == nil {
			break
		}
		next := filepath.Dir(existing)
		if next == existing {
			return nil
		}
		existing = next
	}
	resolved, err := filepath.EvalSymlinks(existing)
	if err != nil {
		return invalid("mount point: %v", err)
	}
	for _, root := range AllowedMountRoots {
		r, err := filepath.EvalSymlinks(root)
		if err != nil {
			// The root does not exist yet, so the part of p below it cannot contain a symlink.
			if strings.HasPrefix(p, root+"/") {
				return nil
			}
			continue
		}
		if resolved == r || strings.HasPrefix(resolved, r+"/") {
			return nil
		}
	}
	return invalid("mount point resolves outside %v", AllowedMountRoots)
}

// SanitizeName turns an arbitrary string (disk label, model, user supplied name) into something
// MountPointSyntax accepts as part of a path: other characters become "_", ".." becomes "_",
// and spaces around "/" are dropped.
func SanitizeName(s string) string {
	s = strings.ReplaceAll(s, "..", "_")
	s = strings.Map(func(r rune) rune {
		if okRune(r) || r == '/' {
			return r
		}
		return '_'
	}, s)
	parts := strings.Split(s, "/")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}
	return strings.Join(parts, "/")
}

func okRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || strings.ContainsRune(" ._-+,@=:()", r)
}

func hasDotDot(p string) bool {
	for _, c := range strings.Split(p, "/") {
		if c == ".." {
			return true
		}
	}
	return false
}
