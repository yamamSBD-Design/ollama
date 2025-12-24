package personas

import (
	"strings"
	"testing"
)

func TestSovereignContainsActivation(t *testing.T) {
	if !strings.Contains(SovereignPrompt, ActivationPhrase) {
		t.Fatalf("SovereignPrompt does not contain activation phrase %q", ActivationPhrase)
	}
}

func TestFormatSovereignPrompt(t *testing.T) {
	tpl := "Hello {{NAME}}, welcome to {{PLACE}}."
	out := FormatSovereignPrompt(tpl, map[string]string{"NAME": "Ava", "PLACE": "The Grid"})
	if !strings.Contains(out, "Ava") || !strings.Contains(out, "The Grid") {
		t.Fatalf("FormatSovereignPrompt did not replace placeholders, got: %s", out)
	}
}

func TestPersonaByName(t *testing.T) {
	p, ok := PersonaByName("sovereign")
	if !ok {
		t.Fatalf("PersonaByName("sovereign") returned ok=false")
	}
	if !strings.Contains(p, ActivationPhrase) {
		t.Fatalf("persona string did not contain activation phrase")
	}
}
