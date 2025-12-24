Sovereign persona

This package exposes a pre-defined system prompt for the "THE SOVEREIGN" persona and a small helper to perform simple template replacements.

Usage

Import and use the constant or formatter in code that prepares system prompts for the model.

Example:

```go
import "github.com/ollama/ollama/app/personas"

sys := personas.SovereignPrompt
sys = personas.FormatSovereignPrompt(sys, map[string]string{"USER_NAME": "Ava"})
// send `sys` as the system prompt in a `GenerateRequest` or `ChatRequest`
```

Notes

- The prompt text is documented for developer review and editing.
- The `FormatSovereignPrompt` helper performs simple {{KEY}} -> value substitutions and is intentionally lightweight.
