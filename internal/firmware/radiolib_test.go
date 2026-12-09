package firmware

import (
	"strings"
	"testing"
)

func TestRadioLibPin(t *testing.T) {
	for name, c := range map[string]struct{ ini, want string }{
		"registry version": {"lib_deps =\n  jgromes/RadioLib @ 7.8.1\n", "7.8.1"},
		"caret version":    {"lib_deps =\n  jgromes/RadioLib @ ^7.7.1\n", "7.7.1"},
		"git commit, the registry pin commented out": {
			"lib_deps =\n  ;jgromes/RadioLib @ ^7.7.1\n  https://github.com/jgromes/RadioLib.git#6d8934836678d8894e3d556550475b37dce3e2b6\n",
			"6d8934836678d8894e3d556550475b37dce3e2b6"},
		"nothing":       {"lib_deps =\n  rweather/Crypto @ ^0.4.0\n", ""},
		"only comments": {"; jgromes/RadioLib @ 7.8.1\n# jgromes/RadioLib @ 7.9.0\n", ""},
	} {
		if got := RadioLibPin(strings.NewReader(c.ini)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
