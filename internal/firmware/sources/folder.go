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
	out, _, err := ReadFolder(src)
	return out, err
}

// ReadFolder is Folder, and beside the builds the files that look like
// firmware and do not say what they are.
func ReadFolder(src Source) (out, unread []Build, err error) {
	err = filepath.WalkDir(src.Path, func(p string, d fs.DirEntry, err error) error {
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
			if b, ok = unreadInFolder(p, d.Name()); !ok {
				return nil
			}
		}
		if fi, err := d.Info(); err == nil {
			b.Bytes = fi.Size()
			if b.Version == "" || b.Version == "current" {
				b.Version = "local-" + fi.ModTime().Format("20060102-1504")
			}
			b.Released = fi.ModTime().Format("2006-01-02")
		}
		b.Source, b.Path = src.ID, p
		if !b.unread {
			judge(&b)
		}
		src.settle(&b)
		if b.Role == "" {
			unread = append(unread, b)
			return nil
		}
		out = append(out, b)
		return nil
	})
	if _, statErr := os.Stat(src.Path); statErr != nil {
		return nil, nil, statErr
	}
	return out, unread, err
}

// unreadInFolder is an unread file, one PlatformIO built by the environment it
// was built in.
func unreadInFolder(p, name string) (Build, bool) {
	if !NamedByEnvironment(name) {
		return unreadBuild(name, "")
	}
	b, ok := unreadBuild(filepath.Base(filepath.Dir(p))+filepath.Ext(name), "")
	b.File, b.Merged = name, strings.Contains(name, "merged") || partsBeside(p)
	return b, ok
}

// NameOf is what a build's path says it is: its own name, or for a file
// PlatformIO names the same whatever it built, the environment it was built in.
func NameOf(path string) (Build, bool) { return folderBuild(path, filepath.Base(path)) }

// folderBuild is one file as a build: by its own name, or by the PlatformIO
// environment it was built in.
func folderBuild(p, name string) (Build, bool) {
	if b, ok := ParseName(name); ok {
		return b, true
	}
	ext := strings.TrimPrefix(filepath.Ext(name), ".")
	if !NamedByEnvironment(name) || (ext != "bin" && ext != "uf2") {
		return Build{}, false
	}
	// An environment kept out of a project's own releases ends in an underscore.
	env := strings.TrimRight(filepath.Base(filepath.Dir(p)), "_")
	m := rolePattern.FindStringSubmatch(env + "-x")
	if m == nil {
		return Build{}, false
	}
	b := Build{Board: m[1], File: name, Format: ext, Merged: strings.Contains(name, "merged") || partsBeside(p)}
	b.Role, b.Variant = role(strings.ToLower(m[2]), strings.ToLower(strings.TrimPrefix(m[3], "_")))
	return b, true
}

// NamedByEnvironment is whether a file has the name PlatformIO gives every
// build: firmware for a board, program for a computer.
func NamedByEnvironment(name string) bool {
	return strings.HasPrefix(name, "firmware") ||
		strings.TrimSuffix(name, filepath.Ext(name)) == "program"
}

// partsBeside is whether an ESP32 build left its bootloader and partition table
// next to the application, which together are the whole flash.
func partsBeside(p string) bool {
	for _, part := range []string{"bootloader.bin", "partitions.bin"} {
		if _, err := os.Stat(filepath.Join(filepath.Dir(p), part)); err != nil {
			return false
		}
	}
	return true
}
