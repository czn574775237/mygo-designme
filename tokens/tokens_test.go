package tokens

import (
	s "github.com/egoist/mygo/style"
	"testing"
)

func TestResolveSixThemes(t *testing.T) {
	for _, style := range []Style{Blueprint, Soft, Studio} {
		for _, mode := range []Mode{Light, Dark} {
			th := Resolve(style, mode)
			if th.Style != style || th.Mode != mode {
				t.Fatalf("Resolve(%v, %v) = %v/%v", style, mode, th.Style, th.Mode)
			}
			if th.Surface == (s.Color{}) || th.FG == (s.Color{}) || th.Accent == (s.Color{}) {
				t.Fatalf("Resolve(%v, %v) has unset colors", style, mode)
			}
			if len(th.ShadowPops) == 0 {
				t.Fatalf("Resolve(%v, %v) has no shadow", style, mode)
			}
			if mode == Dark && th.Page.R > 0x20 {
				t.Errorf("%v dark page %+v is too light", style, th.Page)
			}
		}
	}
}

func TestUpstreamAnchors(t *testing.T) {
	bp := Resolve(Blueprint, Light)
	if bp.Page != hex("#f3f3f0") || bp.Accent != hex("#c2f23c") || bp.RadiusCard != 0 {
		t.Errorf("blueprint light anchors: page %+v accent %+v radius %v", bp.Page, bp.Accent, bp.RadiusCard)
	}
	soft := Resolve(Soft, Light)
	if soft.Page != hex("#f7f7f7") || soft.Accent != hex("#116ff8") || soft.RadiusCard != 27.2 {
		t.Errorf("soft light anchors: page %+v accent %+v radius %v", soft.Page, soft.Accent, soft.RadiusCard)
	}
	studio := Resolve(Studio, Dark)
	if studio.Page != hex("#0a0a0a") || studio.Accent != hex("#f5f5f5") || studio.RadiusCard != 22 {
		t.Errorf("studio dark anchors: page %+v accent %+v radius %v", studio.Page, studio.Accent, studio.RadiusCard)
	}
}

func TestParse(t *testing.T) {
	for _, name := range []string{"blueprint", "soft", "studio"} {
		s, ok := ParseStyle(name)
		if !ok || s.String() != name {
			t.Errorf("ParseStyle(%q) = %v, %v", name, s, ok)
		}
	}
	for _, name := range []string{"light", "dark"} {
		m, ok := ParseMode(name)
		if !ok || m.String() != name {
			t.Errorf("ParseMode(%q) = %v, %v", name, m, ok)
		}
	}
}
