// Package fonts embeds the Inter and JetBrains Mono faces used by the ported
// components and registers them with MyGo's text stack.
package fonts

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"
)

//go:embed *.ttf
var files embed.FS

var inter = []string{
	"Inter-Regular.ttf", "Inter-Medium.ttf", "Inter-SemiBold.ttf", "Inter-Bold.ttf",
}

var mono = []string{"JetBrainsMono-Medium.ttf", "JetBrainsMono-Bold.ttf"}

// Register installs every bundled face. Call it once before opening a window
// or rendering offscreen; it is safe to call more than once.
func Register() error {
	for _, name := range append(append([]string{}, inter...), mono...) {
		data, err := files.ReadFile(name)
		if err != nil {
			return fmt.Errorf("fonts: %s: %w", name, err)
		}
		family := "Inter"
		if name[0] == 'J' {
			family = "JetBrains Mono"
		}
		if err := ui.RegisterFont(data, family); err != nil {
			return fmt.Errorf("fonts: register %s: %w", name, err)
		}
	}
	return nil
}
