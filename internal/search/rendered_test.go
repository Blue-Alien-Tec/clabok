package search

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Blue-Alien-Tec/clabok/internal/cli"
	"github.com/Blue-Alien-Tec/clabok/internal/render"
	"github.com/Blue-Alien-Tec/clabok/internal/store"
)

func TestRenderedSurfaceMatchesOutputLines(t *testing.T) {
	scene := newScene(t)
	scene.Service.RenderBook = func(entry store.RegistryEntry) ([]render.File, error) {
		if entry.ID != "fixture" {
			return nil, errors.New("unexpected book")
		}
		return []render.File{
			{Path: "README.md", Content: "Fixture\n\nHello rendered line\n"},
			{Path: "one.md", Content: "One\nSecond Hello line\n"},
		}, nil
	}
	result, err := scene.Service.Find(Options{
		Book: "fixture", Queries: []Query{{Text: "Hello", Mode: ModeLiteral}}, Join: "or",
		Surface: "rendered", Context: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Surface != "rendered" || result.Index.Mode != "off" {
		t.Fatalf("surface/index = %q/%q", result.Surface, result.Index.Mode)
	}
	if len(result.Matches) != 2 {
		t.Fatalf("matches = %d: %+v", len(result.Matches), result.Matches)
	}
	first := result.Matches[0]
	if first.Kind != "rendered" || first.File != "Docs/fixture/README.md" || first.Line != 3 ||
		first.Field != "rendered" || first.Text != "Hello rendered line" || first.Column != 1 {
		t.Fatalf("first match = %+v", first)
	}
	if first.Node != "" || first.Block != "" {
		t.Fatalf("rendered match carries source metadata: %+v", first)
	}
	if len(first.Context) != 2 {
		t.Fatalf("context = %v", first.Context)
	}
	second := result.Matches[1]
	if second.File != "Docs/fixture/one.md" || second.Line != 2 || second.Column != 8 {
		t.Fatalf("second match = %+v", second)
	}
}

func TestRenderedSurfaceRejectsSourceFilters(t *testing.T) {
	scene := newScene(t)
	scene.Service.RenderBook = func(store.RegistryEntry) ([]render.File, error) {
		return []render.File{{Path: "README.md", Content: "Hello\n"}}, nil
	}
	cases := []struct {
		name    string
		options Options
		code    string
	}{
		{"no query", Options{Book: "fixture", Surface: "rendered"}, "search.surface-query"},
		{"field", Options{Book: "fixture", Query: "x", Surface: "rendered", FieldsExplicit: true},
			"search.surface-conflict"},
		{"kind", Options{Book: "fixture", Query: "x", Surface: "rendered",
			Filter: Filter{Kinds: []string{"chapter"}}}, "search.surface-conflict"},
		{"result blocks", Options{Book: "fixture", Query: "x", Surface: "rendered", Result: "blocks"},
			"search.surface-conflict"},
		{"group", Options{Book: "fixture", Query: "x", Surface: "rendered", GroupBy: "type"},
			"search.surface-conflict"},
		{"index force", Options{Book: "fixture", Query: "x", Surface: "rendered", IndexMode: "force"},
			"search.surface-conflict"},
	}
	for _, test := range cases {
		_, err := scene.Service.Find(test.options)
		searchErr, ok := err.(*Error)
		if !ok || searchErr.Code != test.code {
			t.Fatalf("%s: err = %v, want %s", test.name, err, test.code)
		}
	}
}

func TestRenderedSurfaceAllWarnsOnRenderFailure(t *testing.T) {
	scene := newScene(t)
	scene.Service.RenderBook = func(entry store.RegistryEntry) ([]render.File, error) {
		if entry.ID == "second" {
			return nil, errors.New("render broken")
		}
		return []render.File{{Path: "README.md", Content: "Hello fixture\n"}}, nil
	}
	result, err := scene.Service.Find(Options{
		All: true, Query: "Hello", Surface: "rendered",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) != 1 || len(result.Warnings) != 1 ||
		result.Warnings[0].Code != "search.render-failed" || result.Warnings[0].Book != "second" {
		t.Fatalf("result = %+v", result)
	}
}

func TestRenderedSurfaceCLIOnClosedBook(t *testing.T) {
	scene := newScene(t)
	code, stdout, stderr := run(t, scene.Layout.Root,
		commandArgs(scene, "find", "--book", "fixture", "--query", "Hello", "--surface", "rendered")...)
	if code != cli.ExitOK {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Surface string  `json:"surface"`
			Count   int     `json:"count"`
			Matches []Match `json:"matches"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("payload %s: %v", stdout, err)
	}
	if !envelope.OK || envelope.Data.Surface != "rendered" || envelope.Data.Count == 0 {
		t.Fatalf("payload %+v", envelope)
	}
	for _, match := range envelope.Data.Matches {
		if match.Kind != "rendered" || !strings.HasPrefix(match.File, "Docs/fixture/") {
			t.Fatalf("match %+v", match)
		}
		if match.Line < 1 || match.Column < 1 || !strings.Contains(match.Text, "Hello") {
			t.Fatalf("match %+v", match)
		}
	}
	code, stdout, stderr = run(t, scene.Layout.Root,
		commandArgs(scene, "find", "--book", "fixture", "--query", "Hello",
			"--surface", "rendered", "--text")...)
	if code != cli.ExitOK || !strings.Contains(stdout, "Docs/fixture/") {
		t.Fatalf("text exit %d: %s / %s", code, stdout, stderr)
	}
}
