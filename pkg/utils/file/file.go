// Package file replaces CasaOS-Common/utils/file, which links the archived mholt/archiver into the binary.
package file

import (
	"io"
	"os"
	"strings"
)

// CheckNotExist reports whether src does not exist.
func CheckNotExist(src string) bool {
	_, err := os.Stat(src)
	return os.IsNotExist(err)
}

// Exists reports whether path can be stat'ed.
func Exists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		return os.IsExist(err)
	}
	return true
}

// MkDir creates src and its parents, and makes src world writable whatever the umask says.
func MkDir(src string) error {
	if err := os.MkdirAll(src, os.ModePerm); err != nil {
		return err
	}
	return os.Chmod(src, 0o777)
}

// IsNotExistMkDir is MkDir for a directory that does not exist yet.
func IsNotExistMkDir(src string) error {
	if CheckNotExist(src) {
		return MkDir(src)
	}
	return nil
}

// RMDir removes src and everything below it.
func RMDir(src string) error {
	return os.RemoveAll(src)
}

// IsDirEmpty reports whether the directory has no entries.
func IsDirEmpty(name string) (bool, error) {
	f, err := os.Open(name)
	if err != nil {
		return false, err
	}
	defer f.Close()

	_, err = f.Readdir(1)
	if err == io.EOF {
		return true, nil
	}
	return false, err
}

// ReadFullFile returns the content of path, empty if it cannot be read.
func ReadFullFile(path string) []byte {
	content, err := os.ReadFile(path)
	if err != nil {
		return []byte("")
	}
	return content
}

// WriteToPath replaces the content of the file name in path; an existing file keeps its mode.
func WriteToPath(data []byte, path, name string) error {
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return os.WriteFile(path+name, data, 0o666)
}
