// Package arm64 embeds the telemetry-free onnxruntime.dll for
// windows/arm64, built by .github/workflows/build-ort.yml.
package arm64

import _ "embed"

//go:embed onnxruntime.dll.mz
var Lib []byte
