//go:build !js || !wasm

package main

// initialComponent is empty on the desktop; the gallery opens on its first
// component.
func initialComponent() string { return "" }
