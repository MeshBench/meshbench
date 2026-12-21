package console

// The other half of a defmt record: its format strings.
//
// defmt keeps every format string out of the image's flash and on the host,
// as the names of symbols in the ELF's .defmt section, each symbol's address
// being the index a record sends. With that table a record reads as the line
// the firmware's author wrote; without it only the string arguments are on
// the wire, which is what binaryLog falls back to.

import (
	"debug/elf"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// DefmtTable is a firmware's defmt format strings by index, with the level
// each was logged at and the timestamp format, where it has one.
type DefmtTable struct {
	entries   map[uint16]defmtEntry
	timestamp string
}

type defmtEntry struct{ tag, format string }

// LoadDefmt reads the table out of a firmware's ELF. An ELF with no .defmt
// section is not an error a console should stop for; it answers nil.
func LoadDefmt(path string) (*DefmtTable, error) {
	f, err := elf.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	sec := f.Section(".defmt")
	if sec == nil {
		return nil, nil
	}
	syms, err := f.Symbols()
	if err != nil {
		return nil, err
	}
	t := &DefmtTable{entries: map[uint16]defmtEntry{}}
	for _, s := range syms {
		if int(s.Section) >= len(f.Sections) || f.Sections[s.Section] != sec {
			continue
		}
		var sym struct{ Tag, Data string }
		if json.Unmarshal([]byte(s.Name), &sym) != nil {
			continue
		}
		if sym.Tag == "defmt_timestamp" {
			t.timestamp = sym.Data
			continue
		}
		t.entries[uint16(s.Value)] = defmtEntry{sym.Tag, sym.Data}
	}
	return t, nil
}

// levels are the tags a log line is sent under, as the line shows them.
var levels = map[string]string{
	"defmt_trace": "TRACE", "defmt_debug": "DEBUG", "defmt_info": "INFO ",
	"defmt_warn": "WARN ", "defmt_error": "ERROR", "defmt_println": "",
}

// Line decodes one record into the line it stands for: the timestamp, the
// level and the message. ok is false for a record this table cannot read, so
// the caller can show what it can of it instead.
func (t *DefmtTable) Line(rec []byte) (line string, ok bool) {
	if t == nil {
		return "", false
	}
	d := &defmtReader{t: t, b: rec}
	idx, err := d.u16()
	if err != nil {
		return "", false
	}
	e, known := t.entries[idx]
	if !known {
		return "", false
	}
	var b strings.Builder
	if t.timestamp != "" {
		ts, err := d.format(t.timestamp)
		if err != nil {
			return "", false
		}
		b.WriteString(ts)
		b.WriteByte(' ')
	}
	msg, err := d.format(e.format)
	if err != nil {
		return "", false
	}
	if lvl := levels[e.tag]; lvl != "" {
		b.WriteString(lvl + " ")
	}
	b.WriteString(msg)
	return b.String(), true
}

// defmtReader walks a record's arguments.
type defmtReader struct {
	t     *DefmtTable
	b     []byte
	depth int
}

var errShort = errors.New("defmt: the record ends early")

func (d *defmtReader) take(n int) ([]byte, error) {
	if n < 0 || n > len(d.b) {
		return nil, errShort
	}
	out := d.b[:n]
	d.b = d.b[n:]
	return out, nil
}

func (d *defmtReader) u16() (uint16, error) {
	b, err := d.take(2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(b), nil
}

func (d *defmtReader) uint(n int) (uint64, error) {
	b, err := d.take(n)
	if err != nil {
		return 0, err
	}
	var v uint64
	for i := n - 1; i >= 0; i-- {
		v = v<<8 | uint64(b[i])
	}
	return v, nil
}

// defmtParam is one {..} of a format string.
type defmtParam struct {
	index      int
	ty, hint   string
	start, end int
}

// params reads a format string's parameters, numbering those without an
// explicit index in order, as defmt does.
func params(format string) ([]defmtParam, error) {
	var out []defmtParam
	next := 0
	for i := 0; i < len(format); i++ {
		switch {
		case strings.HasPrefix(format[i:], "{{"), strings.HasPrefix(format[i:], "}}"):
			i++
		case format[i] == '{':
			end := strings.IndexByte(format[i:], '}')
			if end < 0 {
				return nil, fmt.Errorf("defmt: unclosed parameter")
			}
			p := defmtParam{start: i, end: i + end + 1, ty: "?"}
			body := format[i+1 : i+end]
			if c := strings.IndexByte(body, ':'); c >= 0 {
				body, p.hint = body[:c], body[c+1:]
			}
			if eq := strings.IndexByte(body, '='); eq >= 0 {
				body, p.ty = body[:eq], body[eq+1:]
			}
			if body == "" {
				p.index = next
				next++
			} else if n, err := strconv.Atoi(body); err == nil {
				p.index = n
			} else {
				return nil, fmt.Errorf("defmt: parameter %q", body)
			}
			out = append(out, p)
			i += end
		}
	}
	return out, nil
}

// format decodes the arguments a format string takes off the record, in
// index order, and writes the string with them in place.
func (d *defmtReader) format(format string) (string, error) {
	if d.depth > 16 {
		return "", errors.New("defmt: nested too deep")
	}
	d.depth++
	defer func() { d.depth-- }()
	ps, err := params(format)
	if err != nil {
		return "", err
	}
	values := map[int]string{}
	for i := 0; i <= maxIndex(ps); i++ {
		p, ok := firstWith(ps, i)
		if !ok {
			continue
		}
		v, err := d.value(p.ty, p.hint)
		if err != nil {
			return "", err
		}
		values[i] = v
	}
	var b strings.Builder
	at := 0
	for _, p := range ps {
		b.WriteString(unescape(format[at:p.start]))
		b.WriteString(values[p.index])
		at = p.end
	}
	b.WriteString(unescape(format[at:]))
	return b.String(), nil
}

func maxIndex(ps []defmtParam) int {
	m := -1
	for _, p := range ps {
		m = max(m, p.index)
	}
	return m
}

func firstWith(ps []defmtParam, i int) (defmtParam, bool) {
	for _, p := range ps {
		if p.index == i {
			return p, true
		}
	}
	return defmtParam{}, false
}

func unescape(s string) string {
	return strings.NewReplacer("{{", "{", "}}", "}").Replace(s)
}
