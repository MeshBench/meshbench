package linuxvm

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// withAgent is the initramfs to boot from the image in dir: the image's own,
// with this build's agent laid over it.
//
// The image is assembled once and kept, so the agent inside it is that of
// whichever MeshBench fetched it, and an update to the agent would otherwise
// never reach a computer that already had one. The kernel unpacks archives
// laid end to end in turn, the last word on a file winning. The result is
// kept beside the image under the agent's digest.
func withAgent(dir string) (string, error) {
	kept := filepath.Join(dir, "initramfs.gz")
	agent, err := Agent()
	if err != nil {
		return kept, nil //nolint:nilerr // a build with no agent of its own boots the image's
	}
	return overlaid(dir, kept, agent)
}

func overlaid(dir, kept string, agent []byte) (string, error) {
	image, err := os.ReadFile(kept) //nolint:gosec // the image the resource manager assembled
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, _ = h.Write(image)
	_, _ = h.Write(agent)
	out := filepath.Join(dir, fmt.Sprintf("booted-%x.gz", h.Sum(nil)[:6]))
	if _, err := os.Stat(out); err == nil {
		return out, nil
	}
	b := bytes.NewBuffer(image)
	b.WriteString(pad4(len(image)))
	g := gzip.NewWriter(b)
	if err := WriteCPIO(g, map[string]CPIOEntry{"/init": {Data: agent, Mode: 0o755}}); err != nil {
		return "", err
	}
	if err := g.Close(); err != nil {
		return "", err
	}
	if old, err := filepath.Glob(filepath.Join(dir, "booted-*")); err == nil {
		for _, f := range old {
			_ = os.Remove(f)
		}
	}
	tmp := out + ".part"
	if err := os.WriteFile(tmp, b.Bytes(), 0o644); err != nil { //nolint:gosec // read by QEMU, not secret
		return "", err
	}
	return out, os.Rename(tmp, out)
}
