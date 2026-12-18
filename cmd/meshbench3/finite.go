package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"
)

// finite zeroes every number in v that JSON cannot carry - an infinity or
// NaN - and names where it was, once per place. One such number anywhere in
// a view failed the whole view's encoding: the window's load got an empty
// answer and sat on "Loading MeshBench…" for good, and every update after it
// was dropped. Zero is not a reading, so the place is said on stderr for the
// session to be fixed; the guard only keeps the window alive meanwhile.
func finite(v any) {
	finiteAt(reflect.ValueOf(v), "")
}

var saidInf sync.Map

func finiteAt(v reflect.Value, path string) {
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); math.IsInf(f, 0) || math.IsNaN(f) {
			if v.CanSet() {
				v.SetFloat(0)
			}
			if _, seen := saidInf.LoadOrStore(path, true); !seen {
				fmt.Fprintf(os.Stderr, "view: %s was %v, sent as 0\n", path, f)
			}
		}
	case reflect.Ptr:
		if !v.IsNil() {
			finiteAt(v.Elem(), path)
		}
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		if f, ok := v.Interface().(float64); ok {
			if (math.IsInf(f, 0) || math.IsNaN(f)) && v.CanSet() {
				v.Set(reflect.ValueOf(0.0))
				if _, seen := saidInf.LoadOrStore(path, true); !seen {
					fmt.Fprintf(os.Stderr, "view: %s was %v, sent as 0\n", path, f)
				}
			}
			return
		}
		finiteIface(v, path)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				finiteAt(v.Field(i), path+"."+v.Type().Field(i).Name)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			finiteAt(v.Index(i), path+"[]")
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			e := v.MapIndex(k)
			p := fmt.Sprintf("%s[%v]", path, k)
			if f, ok := e.Interface().(float64); ok && (math.IsInf(f, 0) || math.IsNaN(f)) {
				v.SetMapIndex(k, reflect.ValueOf(0.0))
				if _, seen := saidInf.LoadOrStore(p, true); !seen {
					fmt.Fprintf(os.Stderr, "view: %s was %v, sent as 0\n", p, f)
				}
				continue
			}
			finiteIface(e, p)
		}
	}
}

// finiteIface reaches through an interface to what it holds; maps and
// slices are references, so their contents can be put right in place.
func finiteIface(v reflect.Value, path string) {
	e := v
	if e.Kind() == reflect.Interface {
		e = e.Elem()
	}
	switch e.Kind() {
	case reflect.Map, reflect.Slice, reflect.Ptr:
		finiteAt(e, path)
	}
}

// recode copies a session value into the view's shape through JSON. JSON has
// no infinity, and a receiver that heard no signal at all has an RSSI of
// minus infinity, so a packet with one failed to encode, the error was
// dropped, and the Packet tab said to click a transmission that had been
// clicked. Such a number goes as null - no reading - rather than as one
// made up, and anything else that still fails is said.
func recode(src, dst any) {
	j, err := json.Marshal(src)
	var bad *json.UnsupportedValueError
	if errors.As(err, &bad) {
		j, err = json.Marshal(plain(reflect.ValueOf(src)))
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "view: %T does not encode: %v\n", src, err)
		return
	}
	_ = json.Unmarshal(j, dst)
}

// plain is v as maps, slices and values, named as encoding/json names them,
// with every number JSON cannot carry made nil.
func plain(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	if m, ok := v.Interface().(json.Marshaler); ok && v.Kind() != reflect.Ptr {
		return m
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); math.IsInf(f, 0) || math.IsNaN(f) {
			return nil
		}
		return v.Interface()
	case reflect.Ptr, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return plain(v.Elem())
	case reflect.Struct:
		out := map[string]any{}
		plainFields(v, out)
		return out
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = plain(v.Index(i))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		out := map[string]any{}
		for _, k := range v.MapKeys() {
			out[fmt.Sprint(k.Interface())] = plain(v.MapIndex(k))
		}
		return out
	}
	return v.Interface()
}

func plainFields(v reflect.Value, out map[string]any) {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" && f.Type.Kind() == reflect.Struct {
			plainFields(v.Field(i), out)
			continue
		}
		if name == "" {
			name = f.Name
		}
		out[name] = plain(v.Field(i))
	}
}
