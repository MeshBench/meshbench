package console

import (
	"encoding/binary"
	"testing"
)

func defmtRecord(parts ...any) []byte {
	var b []byte
	for _, p := range parts {
		switch v := p.(type) {
		case uint16:
			b = binary.LittleEndian.AppendUint16(b, v)
		case uint32:
			b = binary.LittleEndian.AppendUint32(b, v)
		case uint64:
			b = binary.LittleEndian.AppendUint64(b, v)
		case byte:
			b = append(b, v)
		case string:
			b = binary.LittleEndian.AppendUint32(b, uint32(len(v)))
			b = append(b, v...)
		}
	}
	return b
}

func testTable() *DefmtTable {
	return &DefmtTable{timestamp: "{=u64:us}", entries: map[uint16]defmtEntry{
		1:  {"defmt_info", "advert sent to {=str} after {=u32} ms"},
		2:  {"defmt_warn", "rssi {=i16} snr {=i8} hops {=u8:#04x}"},
		3:  {"defmt_error", "radio: {}"},
		4:  {"defmt_derived", "Timeout|Busy({=u8})|Crc"},
		5:  {"defmt_info", "key {=[u8]:02x}, ok {=bool}, {{literal}}"},
		6:  {"defmt_str", "interned"},
		7:  {"defmt_info", "said {=istr}"},
		8:  {"defmt_info", "{=__internal_FormatSequence}"},
		9:  {"defmt_write", "a{=u8}"},
		10: {"defmt_write", "b"},
	}}
}

func TestDefmtLinesReadAsWritten(t *testing.T) {
	tab := testTable()
	cases := []struct {
		rec  []byte
		want string
	}{
		{defmtRecord(uint16(1), uint64(12_345_678), "Hill", uint32(250)), "12.345678 INFO  advert sent to Hill after 250 ms"},
		{defmtRecord(uint16(2), uint64(1), uint16(0xFF9C), byte(0xF6), byte(3)), "0.000001 WARN  rssi -100 snr -10 hops 0x03"},
		{defmtRecord(uint16(3), uint64(0), uint16(4), byte(1), byte(7)), "0.000000 ERROR radio: Busy(7)"},
		{defmtRecord(uint16(5), uint64(0), uint32(2), byte(0xAB), byte(1), byte(1)), "0.000000 INFO  key [ab, 01], ok true, {literal}"},
		{defmtRecord(uint16(7), uint64(0), uint16(6)), "0.000000 INFO  said interned"},
		{defmtRecord(uint16(8), uint64(0), uint16(9), byte(5), uint16(10), uint16(0)), "0.000000 INFO  a5b"},
	}
	for _, c := range cases {
		got, ok := tab.Line(c.rec)
		if !ok || got != c.want {
			t.Errorf("got %q (%v), want %q", got, ok, c.want)
		}
	}
}

// A record the table cannot read, or a record cut short, is not guessed at:
// the console falls back to the text it carries.
func TestDefmtRefusesWhatItCannotRead(t *testing.T) {
	tab := testTable()
	for _, rec := range [][]byte{
		defmtRecord(uint16(99), uint64(0)),
		defmtRecord(uint16(1), uint64(0), uint32(50)),
		{1},
	} {
		if got, ok := tab.Line(rec); ok {
			t.Errorf("read %x as %q", rec, got)
		}
	}
	var none *DefmtTable
	if _, ok := none.Line(defmtRecord(uint16(1))); ok {
		t.Error("no table read a record")
	}
}
