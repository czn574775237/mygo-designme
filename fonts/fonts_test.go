package fonts

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRegisterWeightFaces(t *testing.T) {
	if err := Register(); err != nil {
		t.Fatal(err)
	}
	families := map[string]ui.FontFamily{}
	for _, f := range ui.FontFamilies() {
		families[f.Name] = f
	}
	for _, name := range []string{"Inter", "JetBrains Mono"} {
		f, ok := families[name]
		if !ok {
			t.Fatalf("%s not registered", name)
		}
		if !f.Registered {
			t.Fatalf("%s has no registered faces: %+v", name, f)
		}
	}
}
