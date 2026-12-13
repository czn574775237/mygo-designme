//go:build js && wasm

package main

import (
	"net/url"
	"strings"
	"syscall/js"
)

// initialComponent reads ?component=<slug> from the page so a web build can
// deep-link one component. A bad slug falls back to the gallery home.
func initialComponent() string {
	loc := js.Global().Get("location")
	q, err := url.ParseQuery(strings.TrimPrefix(loc.Get("search").String(), "?"))
	if err != nil {
		return ""
	}
	return q.Get("component")
}
