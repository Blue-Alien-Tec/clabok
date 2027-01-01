package config

import (
	"strings"
	"testing"

	"github.com/Blue-Alien-Tec/clabok/internal/badge"
	"github.com/Blue-Alien-Tec/clabok/internal/cli"
)

func TestValueDetectorConfiguration(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	detector := `{"kind":"file","path":"Version.cs","format":"regex","pattern":"FormatVersion\\s*=\\s*(\\d+)"}`
	code, _, stderr := runCommand(t, "config", "set", "values.detectors.app.format", detector)
	if code != cli.ExitOK {
		t.Fatalf("set exit %d: %s", code, stderr)
	}
	code, stdout, stderr := runCommand(t, "config", "get", "values.detectors.app.format")
	if code != cli.ExitOK || !strings.Contains(stdout, "Version.cs") {
		t.Fatalf("get exit %d: %s", code, stderr)
	}
	code, stdout, stderr = runCommand(t, "config", "show", "--text")
	if code != cli.ExitOK || !strings.Contains(stdout, "values: 1 detector(s)") {
		t.Fatalf("show exit %d: %s", code, stderr)
	}
	values, loadErr := Load(testEnv())
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if len(values.ValueDetectors) != 1 || values.ValueDetectors["app.format"].Path != "Version.cs" {
		t.Fatalf("value detectors %+v", values.ValueDetectors)
	}
	if code, _, stderr := runCommand(t, "config", "set", "values.detectors.app.ext",
		`{"kind":"command","command":["echo","x"]}`); code == cli.ExitOK {
		t.Fatalf("an external detector kind must be refused: %s", stderr)
	}
	if code, _, stderr := runCommand(t, "config", "set", "values.detectors.app.http",
		`{"kind":"http","url":"https://example.com/x"}`); code == cli.ExitOK {
		t.Fatalf("an http detector must be refused: %s", stderr)
	}
	if code, _, stderr := runCommand(t, "config", "set", "values.detectors.app.unknown",
		`{"kind":"static","value":"x","unknown":1}`); code == cli.ExitOK {
		t.Fatalf("an unknown field must be refused: %s", stderr)
	}
	if code, _, stderr := runCommand(t, "config", "set", "values.detectors.bad key",
		`{"kind":"static","value":"x"}`); code == cli.ExitOK {
		t.Fatalf("an invalid value key must be refused: %s", stderr)
	}
	if code, _, stderr := runCommand(t, "config", "unset", "values.detectors.app.format"); code != cli.ExitOK {
		t.Fatalf("unset exit %d: %s", code, stderr)
	}
	values, loadErr = Load(testEnv())
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if len(values.ValueDetectors) != 0 {
		t.Fatalf("value detectors after unset %+v", values.ValueDetectors)
	}
}

func TestValueDetectorValidation(t *testing.T) {
	valid := validate(&file{Values: &valuesSection{Detectors: map[string]badge.Detector{
		"app.format": {Kind: badge.KindFile, Path: "Version.cs", Format: badge.FormatRegex, Pattern: `(\d+)`},
	}}})
	if len(valid) != 0 {
		t.Fatalf("valid value detector reported issues %+v", valid)
	}
	issues := validate(&file{Values: &valuesSection{Detectors: map[string]badge.Detector{
		"bad key":  {Kind: badge.KindStatic, Value: "x"},
		"external": {Kind: badge.KindCommand, Command: []string{"echo", "x"}},
	}}})
	if len(issues) != 2 {
		t.Fatalf("issues %+v", issues)
	}
	for _, issue := range issues {
		if issue.Code != "config.invalid-value" {
			t.Fatalf("issue code %s", issue.Code)
		}
	}
}
