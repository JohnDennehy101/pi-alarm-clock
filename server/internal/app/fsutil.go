package app

import "os"

// writeFileAtomic writes data to path via a temp file and rename, so
// readers never observe a partial file. The temp file is removed on
// failure.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
