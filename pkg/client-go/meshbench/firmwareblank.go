package meshbench

import "context"

// BlankBoards is the boards that can be powered up blank for a flasher.
func (f Firmware) BlankBoards(ctx context.Context) ([]string, error) {
	var out struct {
		Boards []string `json:"boards"`
	}
	return out.Boards, f.w.CallInto(ctx, "usb.blank.boards", nil, &out)
}

// Blank powers a board up empty, in its bootloader, as a USB device a
// flasher can write. It returns the device's name, which Node(name).Plug
// plugs in.
func (f Firmware) Blank(ctx context.Context, board string) (string, error) {
	var out struct {
		Name string `json:"name"`
	}
	return out.Name, f.w.CallInto(ctx, "usb.blank", map[string]any{"board": board}, &out)
}

// BlankState says whether a blank board is powered up, and which.
func (f Firmware) BlankState(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	return out, f.w.CallInto(ctx, "usb.blank.state", nil, &out)
}

// KeepBlank powers the blank board off and puts what was flashed onto it in
// the library. Empty role and version are read from the image and dated.
func (f Firmware) KeepBlank(ctx context.Context, role, version string) (map[string]any, error) {
	var out map[string]any
	p := map[string]any{"role": role, "version": version}
	return out, f.w.CallInto(ctx, "usb.blank.finish", p, &out)
}
