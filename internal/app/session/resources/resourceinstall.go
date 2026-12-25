package resources

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/resource"
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/session/updates"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// registerInstall is the one resource that is installed rather than read: a
// driver, whose own installer is opened for the person to agree to.
func registerInstall(st *state.Store, s *session.Sim) {
	st.Handle("resource.install", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "name")
		prov, row, ok := providerFor(s, string(resource.DriverKind), name, "")
		if !ok {
			return nil, fmt.Errorf("nothing called %s is installed on this computer: only Windows needs a USB driver", name)
		}
		if row.State == resource.InUse {
			return nil, fmt.Errorf("%s is installed already", name)
		}
		driver, ok := prov.(*resource.USBDriver)
		if !ok {
			return nil, fmt.Errorf("%s has no installer to open", name)
		}
		installer, fetched := driver.Installer()
		if !fetched {
			return nil, fmt.Errorf("%s is not downloaded yet: download it first", name)
		}
		if why := updates.OpenExternal(installer); why != "" {
			return nil, fmt.Errorf("the installer would not open: %s", why)
		}
		w.Say("the USB driver's installer is open: Windows asks for permission first")
		return map[string]any{"opened": name}, nil
	})
}
