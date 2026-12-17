// Package externalprobe is the reference out-of-tree plugin: it serves the `externalprobe`
// check verb (a deterministic pass-with-marker probe) on the sdk/kit check-verb contract. The
// same server is COMPILED INTO charly in-process (charly imports this package and registers
// NewCheckVerb()/NewMeta() via plugins_generated.go) or served OUT-OF-PROCESS by cmd/serve
// through transport.Main (D-PROTO-3).
package externalprobe

import (
	"context"
	"embed"
	"fmt"
	"os"

	"github.com/opencharly/plugin-example-external/candy/plugin-example-external/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the externalprobe verb as a kit.CheckVerbProvider for compiled-in
// registration.
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:externalprobe (plugin_input #ExternalprobeInput) + the embedded CUE
// schema, via sdk.NewMeta — the ONE meta a kit verb serves (charly's compiled-in
// registerCompiledCheckVerb reads it via Describe; the fetched placement's Describe answers the
// same capability over gRPC).
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "externalprobe", InputDef: "#ExternalprobeInput"}},
		schemaFS)
}

// server is the plugin's CharlyServer: sdk.Meta answers `describe`, sdk.CheckRow answers the
// method table's `check` row from the validated #CheckInput and runs the same NewCheckVerb() the
// compiled-in placement calls. Every other row refuses as unimplemented.
type server struct {
	*sdk.Meta
	*sdk.CheckRow
}

// NewServer is the plugin's CharlyServer for the fetched (out-of-process) placement: the one
// constructor cmd/serve passes to transport.Main.
func NewServer() pb.CharlyServer {
	return server{NewMeta(), sdk.NewCheckRow(NewCheckVerb())}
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

// CLIMain is this plugin's command mode: a verb serves the `check` row and has no command of its
// own, so it refuses loudly rather than reporting success for work it never did.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-example-external: no command mode (asked with %v); a verb serves the `check` row\n", args)
	return 2
}
