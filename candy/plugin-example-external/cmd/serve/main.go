// Command serve is the OUT-OF-PROCESS entrypoint for the externalprobe verb plugin: a thin shim
// serving the importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO charly
// in-process via plugins_generated.go, its default compiled-in placement).
package main

import (
	externalprobe "github.com/opencharly/plugin-example-external/candy/plugin-example-external"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(externalprobe.NewServer(), externalprobe.CLIMain) }
