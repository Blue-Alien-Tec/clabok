package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Blue-Alien-Tec/clabok/internal/badge"
	"github.com/Blue-Alien-Tec/clabok/internal/model"
	"github.com/Blue-Alien-Tec/clabok/internal/store"
)

func valueScene(t *testing.T) (scene, string) {
	t.Helper()
	s := newScene(t, model.OutputMonolith)
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "Version.cs"),
		[]byte("const int FormatVersion = 16;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.service.ProjectDir = project
	s.service.ValueDetectors = map[string]badge.Detector{
		"app.format": {Kind: badge.KindFile, Path: "Version.cs", Format: badge.FormatRegex,
			Pattern: `FormatVersion\s*=\s*(\d+)`},
	}
	return s, project
}

func TestRenderExpandsValueTokens(t *testing.T) {
	s, project := valueScene(t)
	body := "Format {{app.format}}.\n"
	if err := os.WriteFile(filepath.Join(s.paths.BlocksDir, "11.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := s.service.Render("fixture")
	if err != nil {
		t.Fatal(err)
	}
	if content := s.file(t, result, "README.md"); !strings.Contains(content, "Format 16.") {
		t.Fatalf("unexpected render output\n%s", content)
	}
	if err := os.WriteFile(filepath.Join(project, "Version.cs"),
		[]byte("const int FormatVersion = 17;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err = s.service.Render("fixture")
	if err != nil {
		t.Fatal(err)
	}
	if content := s.file(t, result, "README.md"); !strings.Contains(content, "Format 17.") {
		t.Fatalf("code change was not picked up\n%s", content)
	}
}

func TestSyncReportsValueDrift(t *testing.T) {
	s, project := valueScene(t)
	if err := os.WriteFile(filepath.Join(s.paths.BlocksDir, "11.md"), []byte("Format {{app.format}}.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	if _, err := s.service.Sync("fixture", output, SyncOptions{Write: true}); err != nil {
		t.Fatal(err)
	}
	clean, err := s.service.Sync("fixture", output, SyncOptions{Check: true})
	if err != nil {
		t.Fatal(err)
	}
	if clean.Status != store.StatusClean || len(clean.Changed) != 0 {
		t.Fatalf("clean result %+v", clean)
	}
	if err := os.WriteFile(filepath.Join(project, "Version.cs"),
		[]byte("const int FormatVersion = 17;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	drifted, err := s.service.Sync("fixture", output, SyncOptions{Check: true})
	if err != nil {
		t.Fatal(err)
	}
	if drifted.Status == store.StatusClean || len(drifted.Changed) == 0 {
		t.Fatalf("value change did not report drift: %+v", drifted)
	}
}

func TestUnresolvedValueTokenFailsRenderAndCheck(t *testing.T) {
	s := newScene(t, model.OutputMonolith)
	if err := os.WriteFile(filepath.Join(s.paths.BlocksDir, "11.md"), []byte("Line one\n{{missing.key}}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.service.Render("fixture"); err == nil {
		t.Fatal("render must fail on an unresolved value token")
	} else if coded, ok := err.(interface{ ErrorCode() string }); !ok || coded.ErrorCode() != "values.unresolved" {
		t.Fatalf("render error code %v", err)
	}
	findings, err := s.service.Check("fixture")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, finding := range findings {
		if finding.Code == "values.unresolved" && finding.Blocking && strings.Contains(finding.Message, "line 2") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing blocking finding in %+v", findings)
	}
}
