// Package externalprobe is the reference out-of-tree plugin: it serves the `externalprobe`
// check verb (a deterministic pass-with-marker probe) on the sdk/kit check-verb contract. It
// is compiled INTO charly in-process (charly imports this package and registers
// NewCheckVerb()/NewMeta() via plugins_generated.go).
package externalprobe

import (
	"context"
	"embed"

	"github.com/opencharly/plugin-example-external/candy/plugin-example-external/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the externalprobe verb as a kit.CheckVerbProvider for compiled-in
// registration.
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:externalprobe (plugin_input #ExternalprobeInput) + the embedded CUE
// schema, via sdk.NewMeta — the ONE meta a kit verb serves (charly's compiled-in
// registerCompiledCheckVerb reads it via Describe); the verb is compiled-in only.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "externalprobe", InputDef: "#ExternalprobeInput"}},
		schemaFS)
}

type verb struct{}

func (verb) Reserved() string { return "externalprobe" }

// RunVerb handles the `externalprobe` verb: returns a deterministic pass, echoing
// plugin_input.marker so a bed can assert the value travelled author -> wire -> provider ->
// result (the params round-trip; an empty marker falls back to "externalprobe-ok"). It decodes
// into the CUE-GENERATED typed struct (params.ExternalprobeInput), never a hand-parsed map.
func (verb) RunVerb(_ context.Context, _ kit.CheckContext, step *spec.Step) spec.CheckOutput {
	var in params.ExternalprobeInput
	fields, _ := step.Input.(map[string]any)
	kit.DecodeInput(fields, &in)
	marker := in.Marker
	if marker == "" {
		marker = "externalprobe-ok"
	}
	return kit.Observe(marker)
}
