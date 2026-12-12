//go:build js && wasm

package main

import (
	"net/url"
	"strings"
	"syscall/js"
)

// pageParams reads component/style/theme from the iframe URL. Query strings
// are primary; a #/component=...&style=... fragment also works so a preview
// can be linked on its own.
func pageParams() Params {
	loc := js.Global().Get("location")
	raw := loc.Get("search").String()
	if raw == "" {
		if hash := loc.Get("hash").String(); strings.HasPrefix(hash, "#") {
			raw = strings.TrimPrefix(hash, "#/")
			if i := strings.IndexByte(raw, '?'); i >= 0 {
				raw = raw[i+1:]
			}
			if !strings.HasPrefix(raw, "?") {
				raw = "?" + raw
			}
		}
	}
	q, err := url.ParseQuery(strings.TrimPrefix(raw, "?"))
	if err != nil {
		return Params{}.valid()
	}
	return Params{
		Component: q.Get("component"),
		Style:     q.Get("style"),
		Theme:     q.Get("theme"),
	}.valid()
}
