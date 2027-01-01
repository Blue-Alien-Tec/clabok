package grammar

import (
	"strings"
	"testing"
)

func TestPrepareTextMasksValueTokens(t *testing.T) {
	input := "Format {{app.format}} and `{{app.format}}`.\n"
	prepared := prepareText(input)
	if strings.Contains(prepared.text, "{{") {
		t.Fatalf("a value token leaked into the checked prose: %q", prepared.text)
	}
	if !strings.Contains(prepared.text, "code") {
		t.Fatalf("the masked token was not replaced by the code marker: %q", prepared.text)
	}
	start := strings.Index(input, "{{app.format}}")
	end := start + len("{{app.format}}")
	if !prepared.maskedOverlap(start, end) {
		t.Fatalf("the value token range %d..%d is not masked", start, end)
	}
	if mapped := prepared.original(strings.Index(prepared.text, "code")); mapped != start {
		t.Fatalf("offset map points at %d, want %d", mapped, start)
	}
}
