package firmwarelib

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

var (
	// failedSource is one row of the build script's list: a source, then the
	// compiler's first complaint about it.
	failedSource = regexp.MustCompile(`^\s+(\S+\.cpp): (\S+?):(\d+):\d+: (?:fatal )?error: (.+)$`)
	unresolved   = regexp.MustCompile("undefined (?:reference to `|symbol: )([^'\n]+)")
)

// buildWhy is a failed build in one sentence: the compiler's error in the
// source that stopped it.
//
// The script leaves out every source that does not compile, because on any
// checkout several are board drivers that never could here, and finds out at
// the link which one mattered. So the list it prints names them all alike.
// The one that mattered is the one whose own class the link could not find.
func buildWhy(err error, lines []string) string {
	missing := strings.Builder{}
	for _, l := range lines {
		for _, m := range unresolved.FindAllStringSubmatch(l, -1) {
			missing.WriteString(" " + m[1])
		}
	}
	var own []string // the role's own main.cpp, which nothing can do without
	for _, l := range lines {
		m := failedSource.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if strings.HasPrefix(m[1], "examples/") && path.Base(m[1]) == "main.cpp" {
			own = m
		}
		class := strings.TrimSuffix(path.Base(m[1]), ".cpp")
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(class) + `::`).MatchString(missing.String()) {
			return doesNotCompile(m)
		}
	}
	if own != nil {
		return doesNotCompile(own)
	}
	return fmt.Sprintf("the build stopped (%v). The compiler's last lines say where.", err)
}

func doesNotCompile(m []string) string {
	return fmt.Sprintf("%s, line %s, does not compile: %s. Put that right on the branch and build it again.", m[2], m[3], m[4])
}
