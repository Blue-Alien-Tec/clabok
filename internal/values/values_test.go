package values

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Blue-Alien-Tec/clabok/internal/badge"
)

func writeProjectFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestValidKey(t *testing.T) {
	for _, key := range []string{"a", "galaxy.prep.format", "a_b-c.1", "A.B"} {
		if !ValidKey(key) {
			t.Fatalf("expected %q to be valid", key)
		}
	}
	for _, key := range []string{"", " ", "a b", "a/b", "a{b", "ä"} {
		if ValidKey(key) {
			t.Fatalf("expected %q to be invalid", key)
		}
	}
}

func TestDetectorAllowedRejectsExternalKinds(t *testing.T) {
	if err := DetectorAllowed(badge.Detector{Kind: badge.KindCommand}); err == nil {
		t.Fatal("command detector must be rejected for values")
	}
	if err := DetectorAllowed(badge.Detector{Kind: badge.KindHTTP}); err == nil {
		t.Fatal("http detector must be rejected for values")
	}
	if err := DetectorAllowed(badge.Detector{Kind: badge.KindFile}); err != nil {
		t.Fatalf("file detector must be allowed: %v", err)
	}
}

func TestExpandReplacesTokensInProseAndTables(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "src/Version.cs", "public const int FormatVersion = 16;\nconst int Generation = 53;\n")
	writeProjectFile(t, project, "labels.txt", "beta\n")
	resolver := badge.Resolver{
		ProjectDir: project,
		Detectors: map[string]badge.Detector{
			"app.format": {Kind: badge.KindFile, Path: "src/Version.cs", Format: badge.FormatRegex,
				Pattern: `FormatVersion\s*=\s*(\d+)`},
			"app.generation": {Kind: badge.KindFile, Path: "src/Version.cs", Format: badge.FormatRegex,
				Pattern: `Generation\s*=\s*(\d+)`, Prefix: "gen-"},
			"app.label": {Kind: badge.KindFile, Path: "labels.txt", Format: badge.FormatText,
				Pattern: "beta", Map: map[string]string{"beta": "stable"}},
			"app.static": {Kind: badge.KindStatic, Value: "fixed"},
		},
	}
	input := "Format {{app.format}}, generation {{ app.generation }}, label {{app.label}}, static {{app.static}}, again {{app.format}}.\n" +
		"| Format | {{app.format}} |\n"
	got, problems := Expand(input, resolver)
	if len(problems) > 0 {
		t.Fatalf("problems %+v", problems)
	}
	want := "Format 16, generation gen-53, label stable, static fixed, again 16.\n| Format | 16 |\n"
	if got != want {
		t.Fatalf("expanded %q, want %q", got, want)
	}
}

func TestExpandSkipsCodeSpansAndFences(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "v.txt", "16\n")
	resolver := badge.Resolver{
		ProjectDir: project,
		Detectors:  map[string]badge.Detector{"v": {Kind: badge.KindFile, Path: "v.txt", Format: badge.FormatText}},
	}
	input := "Prose {{v}} and code `{{v}}` and more {{v}}.\n```text\n{{v}}\n```\nAfter {{v}}.\n"
	got, problems := Expand(input, resolver)
	if len(problems) > 0 {
		t.Fatalf("problems %+v", problems)
	}
	want := "Prose 16 and code `{{v}}` and more 16.\n```text\n{{v}}\n```\nAfter 16.\n"
	if got != want {
		t.Fatalf("expanded %q, want %q", got, want)
	}
}

func TestExpandReportsProblems(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "v.txt", "16\n")
	resolver := badge.Resolver{
		ProjectDir: project,
		Detectors: map[string]badge.Detector{
			"v":       {Kind: badge.KindFile, Path: "v.txt", Format: badge.FormatText},
			"bad":     {Kind: badge.KindFile, Path: "missing.txt", Format: badge.FormatText},
			"nomatch": {Kind: badge.KindFile, Path: "v.txt", Format: badge.FormatRegex, Pattern: `XYZ`},
			"ext":     {Kind: badge.KindCommand, Command: []string{"echo", "x"}},
		},
	}
	cases := []struct {
		input  string
		reason string
	}{
		{"A\n{{unknown.key}}\n", "no value detector"},
		{"{{}}", "invalid value token key"},
		{"{{not a key}}", "invalid value token key"},
		{"{{v", "unterminated value token"},
		{"{{bad}}", "missing.txt is missing"},
		{"{{nomatch}}", "does not match"},
		{"{{ext}}", "not available during render"},
	}
	for _, testCase := range cases {
		_, problems := Expand(testCase.input, resolver)
		if len(problems) == 0 {
			t.Fatalf("input %q: expected a problem", testCase.input)
		}
		if !strings.Contains(problems[0].Reason, testCase.reason) {
			t.Fatalf("input %q: reason %q does not contain %q", testCase.input, problems[0].Reason, testCase.reason)
		}
		checked := Check(testCase.input, resolver)
		if len(checked) != len(problems) || checked[0].Reason != problems[0].Reason {
			t.Fatalf("Check(%q) = %+v, Expand = %+v", testCase.input, checked, problems)
		}
	}
	if problems := Check("plain prose\n", resolver); len(problems) != 0 {
		t.Fatalf("unexpected problems %+v", problems)
	}
}

func TestResolveValueKeepsFullMessageAndTrims(t *testing.T) {
	project := t.TempDir()
	long := strings.Repeat("segment-", 12)
	writeProjectFile(t, project, "long.txt", long+"\n")
	resolver := badge.Resolver{
		ProjectDir: project,
		Detectors:  map[string]badge.Detector{"long": {Kind: badge.KindFile, Path: "long.txt", Format: badge.FormatText}},
	}
	got, ok, reason := resolver.ResolveValue("long")
	if !ok {
		t.Fatalf("ResolveValue failed: %s", reason)
	}
	if got != long {
		t.Fatalf("value %q, want %q", got, long)
	}
	if _, ok, reason := resolver.ResolveValue("missing"); ok || reason == "" {
		t.Fatalf("expected a missing detector failure, got ok=%v reason=%q", ok, reason)
	}
}
