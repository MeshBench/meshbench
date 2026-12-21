package console

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// intSizes are defmt's integer types by width in bytes; usize and isize are
// the target's, and every board here is 32-bit.
var intSizes = map[string]int{
	"u8": 1, "u16": 2, "u32": 4, "u64": 8, "usize": 4,
	"i8": 1, "i16": 2, "i32": 4, "i64": 8, "isize": 4,
}

// value decodes one argument of a type, shown with its display hint.
func (d *defmtReader) value(ty, hint string) (string, error) {
	if n, ok := intSizes[ty]; ok {
		v, err := d.uint(n)
		if err != nil {
			return "", err
		}
		if ty[0] == 'i' {
			shift := 64 - 8*uint(n)
			return intHint(int64(v<<shift)>>shift, hint), nil
		}
		return uintHint(v, hint), nil
	}
	switch {
	case ty == "bool":
		v, err := d.uint(1)
		return strconv.FormatBool(v != 0), err
	case ty == "f32":
		v, err := d.uint(4)
		return strconv.FormatFloat(float64(math.Float32frombits(uint32(v))), 'g', -1, 32), err
	case ty == "f64":
		v, err := d.uint(8)
		return strconv.FormatFloat(math.Float64frombits(v), 'g', -1, 64), err
	case ty == "char":
		v, err := d.uint(4)
		return string(rune(v)), err
	case ty == "str":
		n, err := d.uint(4)
		if err != nil {
			return "", err
		}
		b, err := d.take(int(n))
		return string(b), err
	case ty == "istr":
		i, err := d.u16()
		if err != nil {
			return "", err
		}
		return d.t.entries[i].format, nil
	case ty == "[u8]":
		n, err := d.uint(4)
		if err != nil {
			return "", err
		}
		b, err := d.take(int(n))
		return bytesHint(b, hint), err
	case strings.HasPrefix(ty, "[u8;"):
		n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(ty[4:], "]")))
		if err != nil {
			return "", err
		}
		b, err := d.take(n)
		return bytesHint(b, hint), err
	case ty == "?":
		return d.formatted()
	case ty == "[?]":
		n, err := d.uint(4)
		if err != nil {
			return "", err
		}
		return d.list(int(n))
	case strings.HasPrefix(ty, "[?;"):
		n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(ty[3:], "]")))
		if err != nil {
			return "", err
		}
		return d.list(n)
	case ty == "__internal_FormatSequence":
		return d.sequence()
	case ty == "__internal_Debug" || ty == "__internal_Display":
		end := bytes.IndexByte(d.b, 0xFF)
		if end < 0 {
			return "", errShort
		}
		s := string(d.b[:end])
		d.b = d.b[end+1:]
		return s, nil
	}
	return "", fmt.Errorf("defmt: type %q", ty)
}

// formatted is a value of a type with its own Format: the index of its
// format string, an enum's discriminant where it is one, then its fields.
func (d *defmtReader) formatted() (string, error) {
	i, err := d.u16()
	if err != nil {
		return "", err
	}
	e, ok := d.t.entries[i]
	if !ok {
		return "", fmt.Errorf("defmt: no format %d", i)
	}
	return d.variant(e.format)
}

func (d *defmtReader) variant(format string) (string, error) {
	if !strings.Contains(format, "|") {
		return d.format(format)
	}
	variants := strings.Split(format, "|")
	size := 1
	switch n := len(variants) - 1; {
	case n > math.MaxUint16:
		size = 4
	case n > math.MaxUint8:
		size = 2
	}
	k, err := d.uint(size)
	if err != nil {
		return "", err
	}
	if int(k) >= len(variants) {
		return "", fmt.Errorf("defmt: variant %d of %d", k, len(variants))
	}
	return d.format(variants[k])
}

// list is a slice or array of Format values, which share one format string
// sent once before them.
func (d *defmtReader) list(n int) (string, error) {
	i, err := d.u16()
	if err != nil {
		return "", err
	}
	format := d.t.entries[i].format
	parts := make([]string, 0, n)
	for k := 0; k < n; k++ {
		s, err := d.variant(format)
		if err != nil {
			return "", err
		}
		parts = append(parts, s)
	}
	return "[" + strings.Join(parts, ", ") + "]", nil
}

// sequence is write! called several times into one value: each piece's index
// and arguments, ended by index zero.
func (d *defmtReader) sequence() (string, error) {
	var b strings.Builder
	for {
		i, err := d.u16()
		if err != nil {
			return "", err
		}
		if i == 0 {
			return b.String(), nil
		}
		s, err := d.format(d.t.entries[i].format)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
}

// uintHint shows an unsigned number as its display hint asks: x, X, #x, b,
// o, a width such as 03 or 02x, us and ms for a time, or decimal.
func uintHint(v uint64, hint string) string {
	switch hint {
	case "us":
		return fmt.Sprintf("%d.%06d", v/1_000_000, v%1_000_000)
	case "ms":
		return fmt.Sprintf("%d.%03d", v/1000, v%1000)
	case "", "?":
		return strconv.FormatUint(v, 10)
	}
	alt := strings.HasPrefix(hint, "#")
	h := strings.TrimPrefix(hint, "#")
	verb := h[len(h)-1:]
	width := h
	if strings.ContainsAny(verb, "xXbo") {
		width = h[:len(h)-1]
	} else {
		verb = "d"
	}
	if alt && verb != "d" {
		// defmt counts the 0x in an alternate width, as Rust does.
		if w, err := strconv.Atoi(width); err == nil && w >= 2 {
			width = "0" + strconv.Itoa(w-2)
		}
		return "0" + map[string]string{"x": "x", "X": "x", "b": "b", "o": "o"}[verb] + fmt.Sprintf("%"+width+verb, v)
	}
	return fmt.Sprintf("%"+width+verb, v)
}

func intHint(v int64, hint string) string {
	if v < 0 && (hint == "" || hint == "?") {
		return strconv.FormatInt(v, 10)
	}
	if v < 0 {
		return "-" + uintHint(uint64(-v), hint)
	}
	return uintHint(uint64(v), hint)
}

// bytesHint shows bytes as a list, each with the hint, as defmt does.
func bytesHint(b []byte, hint string) string {
	parts := make([]string, len(b))
	for i, c := range b {
		parts[i] = uintHint(uint64(c), hint)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
