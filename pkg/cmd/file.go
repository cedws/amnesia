package cmd

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// writeFile replaces the contents of a file such that a failure part way through
// leaves the previous contents intact. New files are only readable by the owner.
func writeFile(path string, data []byte) error {
	mode := fs.FileMode(0600)

	// Replace the target of a symlink rather than the link itself
	target, err := filepath.EvalSymlinks(path)
	switch {
	case err == nil:
		info, err := os.Stat(target)
		if err != nil {
			return err
		}
		// Devices and pipes can't be replaced, only written to
		if !info.Mode().IsRegular() {
			return os.WriteFile(path, data, mode)
		}
		mode = info.Mode().Perm()
	case errors.Is(err, fs.ErrNotExist):
		// Either a new file or something without a real path, such as a pipe
		// at /dev/stdout
		if _, err := os.Lstat(path); err == nil {
			return os.WriteFile(path, data, mode)
		}
		target = path
	default:
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(target), ".amnesia-*")
	if err != nil {
		return err
	}
	// Has no effect once the file has been renamed
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), target)
}

// createFile writes a new file, failing if it already exists.
func createFile(path string, data []byte) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()

	_, err = f.Write(data)

	return err
}
