//go:build !js || !wasm

package main

// pageParams is a host-side stub so go vet/test/build cover this package
// without a browser. The real reader lives in params_js.go.
func pageParams() Params {
	return Params{Component: "status-pill", Style: "blueprint", Theme: "light"}.valid()
}
