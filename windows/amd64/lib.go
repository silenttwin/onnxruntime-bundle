// Package amd64 embeds the telemetry-free onnxruntime.dll for
// windows/amd64, built by .github/workflows/build-ort.yml.
package amd64

import _ "embed"

//go:embed onnxruntime.dll.mz
var Lib []byte
