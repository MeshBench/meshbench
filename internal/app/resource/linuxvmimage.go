package resource

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"

	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
)

// The Linux VM's image is assembled here rather than downloaded whole.
//
// Every part is somebody's published package, fetched from where they
// publish it and pinned by digest: Ubuntu 26.04's kernel and C runtime, from
// the release pocket, which never changes for the life of the release, and
// virtual-sx1262's preload library. Assembling it on the machine means nobody
// redistributes a kernel or a C library, and the image's C runtime is a
// recent one, which is what a program built for a Linux board needs: one at
// least as new as the one it was built against.

const ubuntuPool = "https://archive.ubuntu.com/ubuntu/pool/main/"

// vmPart is one package and the files the image takes from it, by where the
// package keeps each and where the image wants it.
type vmPart struct {
	Name   string
	URL    string
	SHA256 string
	Bytes  int64
	Files  map[string]string
}

const vmLib = "/opt/meshbench/lib/"

var linuxVMParts = []vmPart{{
	Name:   "linux-image-7.0.0-14-generic",
	URL:    ubuntuPool + "l/linux-signed/linux-image-7.0.0-14-generic_7.0.0-14.14_amd64.deb",
	SHA256: "e08c352cfca2fdef34f216cb67dae41712abfc8d76e983d8608f95486aa2ee6b",
	Bytes:  16998120,
	Files:  map[string]string{"/boot/vmlinuz-7.0.0-14-generic": "vmlinuz"},
}, {
	Name:   "libc6",
	URL:    ubuntuPool + "g/glibc/libc6_2.43-2ubuntu2_amd64.deb",
	SHA256: "c13775dc0c984403f3fcad229d14507a9f387763bd07ace1e5f93897ee6b8434",
	Bytes:  2103270,
	Files: map[string]string{
		"/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2": vmLib + "ld-linux-x86-64.so.2",
		"/usr/lib/x86_64-linux-gnu/libc.so.6":            vmLib + "libc.so.6",
		"/usr/lib/x86_64-linux-gnu/libm.so.6":            vmLib + "libm.so.6",
		// Empty since glibc 2.34 folded them into libc, and still linked by
		// every program built against an older one.
		"/usr/lib/x86_64-linux-gnu/libdl.so.2":      vmLib + "libdl.so.2",
		"/usr/lib/x86_64-linux-gnu/libpthread.so.0": vmLib + "libpthread.so.0",
		"/usr/lib/x86_64-linux-gnu/librt.so.1":      vmLib + "librt.so.1",
	},
}, {
	Name:   "libgcc-s1",
	URL:    ubuntuPool + "g/gcc-16/libgcc-s1_16-20260322-1ubuntu1_amd64.deb",
	SHA256: "2fb4d81c14fdf34251639ae82f5181f9f98480ea16125d535571ac1be9db3065",
	Bytes:  80312,
	Files:  map[string]string{"/usr/lib/x86_64-linux-gnu/libgcc_s.so.1": vmLib + "libgcc_s.so.1"},
}, {
	Name:   "libstdc++6",
	URL:    ubuntuPool + "g/gcc-16/libstdc++6_16-20260322-1ubuntu1_amd64.deb",
	SHA256: "a32b9ad585e39bdc7bd15d1eae6293461e6d466859a1dd2f7862d1e40f89b9d8",
	Bytes:  842676,
	Files:  map[string]string{"/usr/lib/x86_64-linux-gnu/libstdc++.so.6": vmLib + "libstdc++.so.6"},
}}

// linuxVMPreload is the chip model's Linux release, for the one file the
// image takes from it.
var linuxVMPreload = vmPart{
	Name:   "virtual-sx1262 v1.8.0",
	URL:    "https://github.com/MeshBench/virtual-sx1262/releases/download/v1.8.0/virtual-sx1262-linux-amd64.tar.gz",
	SHA256: "cf389469149ec719efa2be0dbd95c7754fafd61552d9e573da24d6c4c0cf182f",
	Bytes:  85582,
	Files: map[string]string{
		"virtual-sx1262-linux-amd64/lib/libmeshbench-preload.so": linuxvm.GuestPreload,
	},
}

func linuxVMBytes() int64 {
	n := linuxVMPreload.Bytes
	for _, p := range linuxVMParts {
		n += p.Bytes
	}
	return n
}

// assembleLinuxVM fetches the parts, takes what the image needs from each,
// and writes the kernel and initramfs into the tools directory, replacing a
// previous image whole only once the new one is complete.
func (t *Toolchain) assembleLinuxVM(ctx context.Context, rel toolRelease,
	progress func(done, total int64)) error {

	agent, err := linuxvm.Agent()
	if err != nil {
		return err
	}
	image := map[string]linuxvm.CPIOEntry{
		"/init":                       {Data: agent, Mode: 0o755},
		"/lib64/ld-linux-x86-64.so.2": {Link: vmLib + "ld-linux-x86-64.so.2", Mode: 0o777},
	}
	var kernel []byte
	total, done := linuxVMBytes(), int64(0)
	for _, p := range append(linuxVMParts, linuxVMPreload) {
		files, err := t.vmPart(ctx, p, func(d, _ int64) {
			if progress != nil {
				progress(done+d, total)
			}
		})
		if err != nil {
			return err
		}
		done += p.Bytes
		for from, to := range p.Files {
			if to == "vmlinuz" {
				kernel = files[from]
				continue
			}
			image[to] = linuxvm.CPIOEntry{Data: files[from], Mode: 0o755}
		}
	}
	addParents(image)
	return t.writeLinuxVM(rel, kernel, image)
}

// vmPart downloads one part, verified, and returns the files it is wanted for.
func (t *Toolchain) vmPart(ctx context.Context, p vmPart, progress func(done, total int64)) (map[string][]byte, error) {
	tmp, err := Verified{URL: p.URL, SHA256: p.SHA256, Bytes: p.Bytes,
		Name: p.Name, Dir: t.Dir, HTTP: t.HTTP}.To(ctx, progress)
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(tmp) }()
	want := make([]string, 0, len(p.Files))
	for from := range p.Files {
		want = append(want, from)
	}
	if path.Ext(p.URL) == ".deb" {
		return debFiles(tmp, want)
	}
	return tarGzFiles(tmp, want)
}

func tarGzFiles(file string, want []string) (map[string][]byte, error) {
	f, err := os.Open(file) //nolint:gosec // a download this fetch just verified
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	g, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	tr := tar.NewReader(g)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		for _, w := range want {
			if path.Clean(h.Name) == w {
				if out[w], err = io.ReadAll(io.LimitReader(tr, 64<<20)); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, w := range want {
		if out[w] == nil {
			return nil, fmt.Errorf("resource: the archive has no %s", w)
		}
	}
	return out, nil
}

// addParents adds every directory the files sit in, and the ones the agent
// mounts onto.
func addParents(image map[string]linuxvm.CPIOEntry) {
	for _, d := range []string{"/proc", "/sys", "/dev", "/tmp", "/n"} {
		image[d] = linuxvm.CPIOEntry{Dir: true, Mode: 0o755}
	}
	for name := range image {
		for d := path.Dir(name); d != "/"; d = path.Dir(d) {
			image[d] = linuxvm.CPIOEntry{Dir: true, Mode: 0o755}
		}
	}
}

func (t *Toolchain) writeLinuxVM(rel toolRelease, kernel []byte, image map[string]linuxvm.CPIOEntry) error {
	if kernel == nil {
		return fmt.Errorf("resource: the kernel package had no kernel in it")
	}
	final := t.installedAt(rel)
	tmp := final + ".partial"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, "vmlinuz"), kernel, 0o644); err != nil { //nolint:gosec // read by QEMU, not secret
		return err
	}
	f, err := os.Create(filepath.Join(tmp, "initramfs.gz"))
	if err != nil {
		return err
	}
	g := gzip.NewWriter(f)
	err = linuxvm.WriteCPIO(g, image)
	if cerr := g.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.RemoveAll(final); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}
