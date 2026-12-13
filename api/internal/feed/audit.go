// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"sync"
)

// The feed is undocumented, so we want to hear about it when it changes. The
// auditor walks a response's JSON side by side with the raw Go struct it is
// decoded into and logs two kinds of surprise:
//
//   - unknown field: a key the struct neither reads nor lists in
//     feedIgnored(). The feed added something, so we may be missing data.
//   - missing field: a key the struct reads that isn't in the response
//     (unless its field is tagged `feed:"optional"`). The feed dropped or
//     renamed something, and we would otherwise silently read zero.
//
// Each distinct surprise is logged once per Client, so polling the same
// endpoint doesn't flood the logs.

// ignorer is implemented by raw structs that skip some of the feed's keys on
// purpose. Listing them keeps those keys out of the unknown-field log.
type ignorer interface {
	feedIgnored() []string
}

// wrapper is implemented by decoding helpers such as objOrEmpty, so the
// auditor checks the type they wrap.
type wrapper interface {
	auditInner() reflect.Type
}

var (
	wrapperType   = reflect.TypeFor[wrapper]()
	ignorerType   = reflect.TypeFor[ignorer]()
	unmarshalType = reflect.TypeFor[json.Unmarshaler]()
)

type auditor struct {
	logger *slog.Logger
	seen   sync.Map // "kind endpoint path" -> struct{}
}

// check decodes raw generically and compares it with type t. endpoint names
// the feed view for the log line (for example "gamesummary").
func (a *auditor) check(endpoint string, raw []byte, t reflect.Type) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return // the real decode reports the error
	}
	a.walk(endpoint, v, t, "")
}

func (a *auditor) walk(endpoint string, v any, t reflect.Type, path string) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Implements(wrapperType) {
		a.walk(endpoint, v, reflect.Zero(t).Interface().(wrapper).auditInner(), path)
		return
	}
	switch t.Kind() {
	case reflect.Struct:
		obj, ok := v.(map[string]any)
		if !ok {
			return // shape mismatches (e.g. [] for an empty object) are handled by the type's decoder
		}
		a.walkStruct(endpoint, obj, t, path)
	case reflect.Slice:
		if isLeaf(t) {
			return
		}
		arr, ok := v.([]any)
		if !ok {
			return
		}
		for _, el := range arr {
			a.walk(endpoint, el, t.Elem(), path+"[]")
		}
	case reflect.Map:
		obj, ok := v.(map[string]any)
		if !ok {
			return
		}
		for _, el := range obj {
			a.walk(endpoint, el, t.Elem(), path+".*")
		}
	}
}

func (a *auditor) walkStruct(endpoint string, obj map[string]any, t reflect.Type, path string) {
	known := map[string]bool{}
	if reflect.PointerTo(t).Implements(ignorerType) || t.Implements(ignorerType) {
		for _, k := range reflect.New(t).Interface().(ignorer).feedIgnored() {
			known[k] = true
		}
	}
	for _, f := range jsonFields(t) {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		known[name] = true
		child := path + "." + name
		val, present := obj[name]
		if !present {
			if f.Tag.Get("feed") != "optional" {
				a.report("missing", endpoint, child)
			}
			continue
		}
		if val == nil && isPlainStruct(f.Type) && f.Tag.Get("feed") != "optional" {
			// null where we need an object decodes to all zeros, so say so.
			a.report("null", endpoint, child)
			continue
		}
		if !isLeaf(f.Type) {
			a.walk(endpoint, val, f.Type, child)
		}
	}
	var unknown []string
	for k := range obj {
		if !known[k] {
			unknown = append(unknown, k)
		}
	}
	sort.Strings(unknown)
	for _, k := range unknown {
		a.report("unknown", endpoint, path+"."+k)
	}
}

// jsonFields lists t's fields the way encoding/json sees them: the fields
// of an embedded struct without a json tag count as fields of t itself.
func jsonFields(t reflect.Type) []reflect.StructField {
	var out []reflect.StructField
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Anonymous && f.Tag.Get("json") == "" && f.Type.Kind() == reflect.Struct {
			out = append(out, jsonFields(f.Type)...)
			continue
		}
		out = append(out, f)
	}
	return out
}

// isPlainStruct reports whether t is a struct that isn't a wrapper like
// objOrEmpty (which accepts null on purpose).
func isPlainStruct(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Struct && !t.Implements(wrapperType)
}

// isLeaf reports whether t is decoded as a single value: a basic type, a
// json.RawMessage, or a non-struct type with its own UnmarshalJSON.
func isLeaf(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == reflect.TypeFor[json.RawMessage]() {
		return true
	}
	switch t.Kind() {
	case reflect.Struct:
		return false
	case reflect.Slice, reflect.Map:
		return reflect.PointerTo(t).Implements(unmarshalType)
	default:
		return true
	}
}

// warn logs msg with args once per distinct message and args.
func (a *auditor) warn(msg string, args ...any) {
	if _, dup := a.seen.LoadOrStore(fmt.Sprint(msg, args), struct{}{}); dup {
		return
	}
	a.logger.Warn(msg, args...)
}

func (a *auditor) report(kind, endpoint, path string) {
	if _, dup := a.seen.LoadOrStore(kind+" "+endpoint+" "+path, struct{}{}); dup {
		return
	}
	a.logger.Warn("feed: "+kind+" field", "endpoint", endpoint, "path", strings.TrimPrefix(path, "."))
}
