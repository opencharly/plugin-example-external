package externalprobe

import (
	"context"
	"testing"

	"github.com/opencharly/spec/spec"
)

// TestExternalprobeVerb pins the verb's one observation: a pass echoing plugin_input.marker,
// and the default marker when the input carries none.
func TestExternalprobeVerb(t *testing.T) {
	t.Run("marker round-trips", func(t *testing.T) {
		res := verb{}.RunVerb(context.Background(), nil, &spec.Step{Input: map[string]any{"marker": "external-plugin-ok"}})
		if res.ExitStatus != 0 || res.Stdout != "external-plugin-ok" {
			t.Fatalf("RunVerb = %+v, want exit 0 and stdout external-plugin-ok", res)
		}
	})
	t.Run("empty input falls back to the default marker", func(t *testing.T) {
		res := verb{}.RunVerb(context.Background(), nil, &spec.Step{})
		if res.ExitStatus != 0 || res.Stdout != "externalprobe-ok" {
			t.Fatalf("RunVerb = %+v, want exit 0 and stdout externalprobe-ok", res)
		}
	})
}
