// Package arm64 embeds the telemetry-free libonnxruntime.so for
// linux/arm64, built by .github/workflows/build-ort.yml.
package arm64

import _ "embed"

//go:embed libonnxruntime.so.mz
var Lib []byte
