package sources

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Folder reads a folder of builds on this computer: files named the way a
// release names them, and a PlatformIO build folder, where each
// .pio/build/<env>/firmware file is named by its environment. Read each time,
// so a build made a minute ago is there.
func Folder(src Source) ([]Build, error) {
	var out []Build
	err := filepath.WalkDir(src.Path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // an unreadable corner is skipped, not the whole folder
		}
		if d.IsDir() {
			if rel, _ := filepath.Rel(src.Path, p); strings.Count(rel, string(filepath.Separator)) >= 5 {
				return filepath.SkipDir
			}
			return nil
		}
		b, ok := folderBuild(p, d.Name())
		if !ok {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			b.Bytes = fi.Size()
			if b.Version == "" {
				b.Version = "local-" + fi.ModTime().Format("20060102-1504")
			}
			b.Released = fi.ModTime().Format("2006-01-02")
		}
		b.Source, b.Path = src.ID, p
		judge(&b)
		out = append(out, b)
		return nil
	})
	if _, statErr := os.Stat(src.Path); statErr != nil {
		return nil, statErr
	}
	return out, err
}

// folderBuild is one file as a build: by its own name, or by the PlatformIO
// environment it was built in.
func folderBuild(p, name string) (Build, bool) {
	if b, ok := ParseName(name); ok {
		return b, true
	}
	ext := strings.TrimPrefix(filepath.Ext(name), ".")
	if !strings.HasPrefix(name, "firmware") || (ext != "bin" && ext != "uf2") {
		return Build{}, false
	}
	env := filepath.Base(filepath.Dir(p))
	m := rolePattern.FindStringSubmatch(env + "-x")
	if m == nil {
		return Build{}, false
	}
	b := Build{Board: m[1], File: name, Format: ext, Merged: strings.Contains(name, "merged")}
	b.Role, b.Variant = role(strings.ToLower(m[2]), strings.ToLower(strings.TrimPrefix(m[3], "_")))
	return b, true
}
