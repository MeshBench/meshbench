package session

import (
	"context"
	"os"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// pinLatestBuilds gives every imported node the newest native build installed
// for the role its kind runs.
//
// An import carries no firmware version - a deployment's feed says what a node
// is and where it stands, not which MeshCore it should be simulated with - and
// nothing filled the gap. So a committed import left every node with an empty
// version, started them anyway through the override path where the version is
// never consulted, counted all of them as running, and produced no traffic at
// all: 562 nodes, two simulated minutes, zero events.
//
// The newest meshcore-native release rather than a fixed tag, whether or not
// it is on this disk yet: the start gate offers the download, as it does for
// any node whose build is missing. Offline, or before the release list has
// ever been read, it falls back to the newest build that is on disk. A node
// that already names a version keeps it, so an "add" onto a scenario somebody
// has pinned by hand is untouched.
//
// Silent where the cache is empty. The start gate is the place that says "no
// firmware for N of M nodes", it names them, and it is a better sentence than
// anything this could say from here.
func pinLatestBuilds(nodes []scenario.Node) int {
	latest := latestNativeByRole()
	for role, v := range newestPublishedNative() {
		latest[role] = v
	}
	return pinFrom(nodes, latest)
}

// nativeReleases is one catalogue for the session's lifetime, so its list is
// read once every few minutes rather than once an import.
var nativeReleases = &firmware.NativeCatalogue{CacheDir: firmware.DefaultCacheDir()}

// newestPublishedNative is the newest meshcore-native release of each role,
// or nothing when the list cannot be read within two seconds.
func newestPublishedNative() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	imgs, err := nativeReleases.List(ctx)
	if err != nil {
		return nil
	}
	return firmware.NewestOfficial(imgs)
}

// pinFrom is the decision on its own, so it can be tested without a cache.
func pinFrom(nodes []scenario.Node, latest map[string]string) int {
	if len(latest) == 0 {
		return 0
	}
	pinned := 0
	for i := range nodes {
		if !nodes[i].Kind.RunsFirmware() || nodes[i].Firmware.Version != "" {
			continue
		}
		role := nodes[i].Firmware.Role
		if role == "" {
			role = nodes[i].Kind.Application()
		}
		v, ok := latest[string(role)]
		if !ok {
			continue
		}
		nodes[i].Firmware.Role = role
		nodes[i].Firmware.Version = v
		pinned++
	}
	return pinned
}

// latestNativeByRole is the newest installed host build per role.
//
// Newest by the binary's own modification time, which is literally "the
// newest build on this machine". Version order will not do: ListInstalled
// sorts by the version string, and repeater-v1.17.1 sorts before
// repeater-v1.9.0, so with both installed a string order pinned v1.9 and
// called it the latest - and a local build, which sorts before every tag,
// could never be the newest even when it was built this morning. Board images
// are skipped: an imported node has no hardware named for it, and a board
// image only means anything alongside the board it was built for.
func latestNativeByRole() map[string]string {
	installed := firmware.ListInstalled(firmware.DefaultCacheDir())
	return newestByRole(installed, func(b firmware.Installed) time.Time {
		fi, err := os.Stat(b.Path)
		if err != nil {
			return time.Time{}
		}
		return fi.ModTime()
	})
}

// newestByRole is the decision on its own, with the clock injected, so it can
// be tested without a firmware cache on disk.
func newestByRole(installed []firmware.Installed,
	builtAt func(firmware.Installed) time.Time) map[string]string {
	out := map[string]string{}
	when := map[string]time.Time{}
	for _, b := range installed {
		if !b.Native || b.Role == "" || b.Version == "" {
			continue
		}
		at := builtAt(b)
		if seen, ok := when[b.Role]; ok && !at.After(seen) {
			continue
		}
		when[b.Role] = at
		out[b.Role] = b.Version
	}
	return out
}
