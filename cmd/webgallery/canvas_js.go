//go:build js && wasm

package main

import (
	"math"
	"syscall/js"
)

var (
	canvasResizeFn js.Func
	canvasWindowFn js.Func
	canvasAddedFn  js.Func
	canvasObserver js.Value
)

// ensureCanvasBackingStore sizes the native canvas in device pixels as soon
// as MyGo inserts it, and keeps it there on resize. CSS alone only stretches
// the default 300x150 backing store, which makes the component blurry. MyGo
// also sizes frames; doing it here covers the window between insertion and
// the first frame, and the two compute the same ceil(float32) result.
func ensureCanvasBackingStore() {
	doc := js.Global().Get("document")
	canvasResizeFn = js.FuncOf(func(js.Value, []js.Value) any { sizeCanvas(); return nil })
	canvasWindowFn = js.FuncOf(func(js.Value, []js.Value) any { sizeCanvas(); return nil })
	canvasAddedFn = js.FuncOf(func(js.Value, []js.Value) any { watchCanvas(); return nil })
	js.Global().Call("addEventListener", "resize", canvasWindowFn)

	watchCanvas()
	// The window is created in App.WhenReady, after this function runs.
	if mo := js.Global().Get("MutationObserver"); !mo.IsUndefined() {
		observer := mo.New(canvasAddedFn)
		observer.Call("observe", doc.Get("body"), map[string]any{"childList": true, "subtree": true})
	}
}

func watchCanvas() {
	c := js.Global().Get("document").Call("querySelector", ".mygo-window canvas")
	if c.IsNull() || c.IsUndefined() || !canvasObserver.IsUndefined() {
		return
	}
	if ro := js.Global().Get("ResizeObserver"); !ro.IsUndefined() {
		canvasObserver = ro.New(canvasResizeFn)
		canvasObserver.Call("observe", c)
	}
	sizeCanvas()
}

func sizeCanvas() {
	c := js.Global().Get("document").Call("querySelector", ".mygo-window canvas")
	if c.IsNull() || c.IsUndefined() {
		return
	}
	scale := float32(1)
	if dpr := js.Global().Get("devicePixelRatio"); dpr.Type() == js.TypeNumber && dpr.Float() > 0 {
		scale = float32(dpr.Float())
	}
	w := int(math.Ceil(float64(float32(c.Get("clientWidth").Float()) * scale)))
	h := int(math.Ceil(float64(float32(c.Get("clientHeight").Float()) * scale)))
	if w <= 0 || h <= 0 {
		return
	}
	if c.Get("width").Int() != w {
		c.Set("width", w)
	}
	if c.Get("height").Int() != h {
		c.Set("height", h)
	}
}
