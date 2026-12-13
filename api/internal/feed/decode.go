// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package feed

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"
)

// decode unmarshals a response into the raw type T and audits it for
// unknown and missing fields.
func decode[T any](a *auditor, endpoint string, data []byte) (T, error) {
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("feed %s: decoding: %w", endpoint, err)
	}
	a.check(endpoint, data, reflect.TypeFor[T]())
	return v, nil
}

// siteKitIgnored are the keys every modulekit envelope carries besides its
// payload: an echo of our request and the league's copyright notice.
var siteKitIgnored = []string{"Parameters", "Copyright"}

// parseDate reads a feed date like "2026-12-04". Empty means unknown.
func parseDate(s flexString) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.DateOnly, string(s))
}
