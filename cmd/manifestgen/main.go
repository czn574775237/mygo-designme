// Command manifestgen generates components.manifest.json from the component
// sources and renders the static docs-site pages from that manifest. The
// metadata table holds only what cannot be read from Go source; component
// names are checked against galleryshots.Components so the two cannot drift.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"html/template"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const module = "github.com/czn574775237/mygo-designme"

type manifest struct {
	Schema     int         `json:"schema"`
	Generator  string      `json:"generator"`
	Components []component `json:"components"`
}

type component struct {
	Name             string   `json:"name"`
	Group            string   `json:"group"`
	Summary          string   `json:"summary"`
	Package          string   `json:"package"`
	SourcePath       string   `json:"sourcePath"`
	NewSignature     string   `json:"newSignature"`
	Example          string   `json:"example"`
	Props            []prop   `json:"props"`
	States           []string `json:"states"`
	DesktopReference string   `json:"desktopReference"`
	DesktopShot      string   `json:"desktopShot"`
	Motion           string   `json:"motion"`
	Preview          string   `json:"preview"`
}

type prop struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Note string `json:"note,omitempty"`
}

type meta struct {
	group, summary, example string
}

// D0 metadata. Adding a batch entry here plus the component package extends
// the manifest and the docs site; Props/States are read from the source.
var metadata = map[string]meta{
	"status-pill": {
		group:   "Status & feedback",
		summary: "One live line for what the agent is doing now, as a pill or a bar with a progress track.",
		example: `th := tokens.Resolve(tokens.Soft, tokens.Light)
statuspill.New(th, statuspill.Props{
    Variant:   statuspill.Pill,
    State:     statuspill.Reading,
    Label:     "Reading Figma frames",
    Meta:      "1 of 4",
    NoShimmer: true,
})`,
	},
	"thinking": {
		group:   "Status & feedback",
		summary: "An expandable step trace with running, retry and done states, a timer and a settled summary.",
		example: `th := tokens.Resolve(tokens.Soft, tokens.Light)
thinking.New(th, thinking.Props{
    Steps: []thinking.Step{
        {Key: "1", Label: "Open Pricing v4 in Figma",
            State: thinking.Done, Result: "6 frames", Time: "1.3s"},
        {Key: "2", Label: "Read the spacing tokens",
            State: thinking.Done, Result: "tokens.css, 9 values", Time: "1.2s"},
    },
    Summary: "3 cards to fix, 2 changes planned",
})`,
	},
	"composer": {
		group:   "Input",
		summary: "A message box with context and mode menus, attachments, a thread and dictation.",
		example: `th := tokens.Resolve(tokens.Soft, tokens.Light)
composer.New(th, composer.Props{
    Contexts:    []composer.Option{{Value: "v4", Label: "Pricing v4", Icon: "frame"}},
    Context:     "v4",
    Mode:        "edit",
    ShowDictate: true,
    Bubbles: []composer.Bubble{{
        Role: "user", Text: "Tighten the spacing on the plan cards",
        Attachments: []composer.Attachment{{
            Key: "frame", Label: "Pricing / Desktop",
            Icon: "clip", Status: composer.StatusReady,
        }},
    }},
})`,
	},
}

type siteData struct {
	Components  []component
	Groups      []group
	Styles      []choice
	Themes      []choice
	SearchIndex []searchEntry
	DataJSON    template.JS
	Base        string
}

type group struct {
	Name       string
	Components []component
}

type choice struct {
	Value, Label string
}

type searchEntry struct {
	Name    string `json:"name"`
	Group   string `json:"group"`
	Summary string `json:"summary"`
	URL     string `json:"url"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "manifestgen:", err)
		os.Exit(1)
	}
}

func run() error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	names, err := registry()
	if err != nil {
		return err
	}
	m := manifest{Schema: 1, Generator: "cmd/manifestgen", Components: make([]component, 0, len(names))}
	for _, name := range names {
		md, ok := metadata[name]
		if !ok {
			return fmt.Errorf("no D0 metadata for registered component %q", name)
		}
		c, err := readComponent(root, name, md)
		if err != nil {
			return err
		}
		m.Components = append(m.Components, c)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, "components.manifest.json"), buf.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote components.manifest.json")
	return writeSite(root, m)
}

// registry reads the component list from the shared gallery registry via the
// Go source of galleryshots, the same list the native gallery uses.
func registry() ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join("internal", "galleryshots", "galleryshots.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) == 0 || vs.Names[0].Name != "Components" || len(vs.Values) == 0 {
				continue
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			var names []string
			for _, elt := range lit.Elts {
				if s, ok := elt.(*ast.BasicLit); ok && s.Kind == token.STRING {
					v, err := strconv.Unquote(s.Value)
					if err != nil {
						return nil, err
					}
					names = append(names, v)
				}
			}
			return names, nil
		}
	}
	return nil, fmt.Errorf("galleryshots.Components not found")
}

func readComponent(root, name string, md meta) (component, error) {
	pkgDir := filepath.Join(root, strings.ReplaceAll(name, "-", ""))
	src := filepath.Join(pkgDir, filepath.Base(pkgDir)+".go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, src, nil, parser.ParseComments)
	if err != nil {
		return component{}, err
	}
	relSrc, err := filepath.Rel(root, src)
	if err != nil {
		return component{}, err
	}
	c := component{
		Name:             name,
		Group:            md.group,
		Summary:          md.summary,
		Package:          module + "/" + filepath.Base(pkgDir),
		SourcePath:       filepath.ToSlash(relSrc),
		Example:          md.example,
		DesktopReference: "shots/" + name + "/",
		DesktopShot:      "shots/" + name + "/soft-light.png",
		Motion:           "https://github.com/czn574775237/mygo-designme/blob/main/docs/motion-parity.md#scenario-table",
		Preview:          "wasm/index.html",
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			switch d.Tok {
			case token.TYPE:
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Name.Name != "Props" {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, field := range st.Fields.List {
						typ, err := exprString(fset, field.Type)
						if err != nil {
							return component{}, err
						}
						note := ""
						if field.Doc != nil {
							note = strings.TrimSpace(field.Doc.Text())
						}
						for _, n := range field.Names {
							c.Props = append(c.Props, prop{Name: n.Name, Type: typ, Note: note})
						}
					}
				}
			case token.CONST:
				for _, spec := range d.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, n := range vs.Names {
						if i >= len(vs.Values) || vs.Type == nil && !strings.HasPrefix(n.Name, "Status") {
							continue
						}
						lit, ok := vs.Values[i].(*ast.BasicLit)
						if !ok || lit.Kind != token.STRING {
							continue
						}
						v, err := strconv.Unquote(lit.Value)
						if err != nil {
							return component{}, err
						}
						c.States = append(c.States, v)
					}
				}
			}
		case *ast.FuncDecl:
			if d.Name.Name != "New" {
				continue
			}
			sig, err := exprString(fset, d.Type)
			if err != nil {
				return component{}, err
			}
			c.NewSignature = "New" + strings.TrimPrefix(sig, "func")
		}
	}
	return c, nil
}

func exprString(fset *token.FileSet, e ast.Node) (string, error) {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, e); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func writeSite(root string, m manifest) error {
	site := filepath.Join(root, "docs-site")
	for _, dir := range []string{site, filepath.Join(site, "components"), filepath.Join(site, "assets")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	var groups []group
	idx := make(map[string]int)
	search := make([]searchEntry, 0, len(m.Components))
	for _, c := range m.Components {
		k, ok := idx[c.Group]
		if !ok {
			k = len(groups)
			idx[c.Group] = k
			groups = append(groups, group{Name: c.Group})
		}
		groups[k].Components = append(groups[k].Components, c)
		search = append(search, searchEntry{c.Name, c.Group, c.Summary, "components/" + c.Name + ".html"})
	}
	dataJSON, err := json.Marshal(search)
	if err != nil {
		return err
	}
	d := siteData{
		Components:  m.Components,
		Groups:      groups,
		Styles:      []choice{{"blueprint", "Blueprint"}, {"soft", "Soft"}, {"studio", "Studio"}},
		Themes:      []choice{{"light", "Light"}, {"dark", "Dark"}},
		SearchIndex: search,
		DataJSON:    template.JS(dataJSON),
		Base:        "components/",
	}
	funcs := template.FuncMap{
		"eq": func(a, b string) bool { return a == b },
	}
	pageTmpl, err := template.New("page.html.tmpl").Funcs(funcs).ParseFiles(filepath.Join(site, "templates", "page.html.tmpl"))
	if err != nil {
		return err
	}
	indexTmpl, err := template.New("index.html.tmpl").Funcs(funcs).ParseFiles(filepath.Join(site, "templates", "index.html.tmpl"))
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := indexTmpl.Execute(&out, d); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(site, "index.html"), out.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote docs-site/index.html")
	d.Base = ""
	for _, c := range m.Components {
		out.Reset()
		if err := pageTmpl.Execute(&out, struct {
			siteData
			Component component
		}{d, c}); err != nil {
			return err
		}
		p := filepath.Join(site, "components", c.Name+".html")
		if err := os.WriteFile(p, out.Bytes(), 0o644); err != nil {
			return err
		}
		relPage, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		fmt.Println("wrote", filepath.ToSlash(relPage))
	}
	out.Reset()
	if err := json.NewEncoder(&out).Encode(search); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(site, "assets", "search-index.json"), out.Bytes(), 0o644)
}
