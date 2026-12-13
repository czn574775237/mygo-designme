//go:build !js || !wasm

package main

// ensureCanvasBackingStore is a host-side stub; the browser implementation
// lives in canvas_js.go.
func ensureCanvasBackingStore() {}
