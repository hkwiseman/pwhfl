// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"encoding/json"
	"testing"
)

func TestFlexInt(t *testing.T) {
	cases := map[string]int{
		`20`: 20, `"20"`: 20, `"+1"`: 1, `"-2"`: -2, `""`: 0, `null`: 0, `" 7 "`: 7,
	}
	for in, want := range cases {
		var got flexInt
		if err := json.Unmarshal([]byte(in), &got); err != nil {
			t.Errorf("%s: %v", in, err)
			continue
		}
		if int(got) != want {
			t.Errorf("%s: got %d, want %d", in, got, want)
		}
	}
	var bad flexInt
	if err := json.Unmarshal([]byte(`"abc"`), &bad); err == nil {
		t.Error(`"abc": want error, got nil`)
	}
}

func TestFlexBool(t *testing.T) {
	cases := map[string]bool{`"1"`: true, `"0"`: false, `1`: true, `""`: false, `null`: false, `"2"`: true}
	for in, want := range cases {
		var got flexBool
		if err := json.Unmarshal([]byte(in), &got); err != nil {
			t.Errorf("%s: %v", in, err)
			continue
		}
		if bool(got) != want {
			t.Errorf("%s: got %v, want %v", in, got, want)
		}
	}
}

func TestFlexString(t *testing.T) {
	cases := map[string]string{`"MTL"`: "MTL", `12`: "12", `null`: ""}
	for in, want := range cases {
		var got flexString
		if err := json.Unmarshal([]byte(in), &got); err != nil {
			t.Errorf("%s: %v", in, err)
			continue
		}
		if string(got) != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}
