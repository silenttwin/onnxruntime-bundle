// Package amd64 embeds the telemetry-free libonnxruntime.so for
// linux/amd64, built by .github/workflows/build-ort.yml.
package amd64

import _ "embed"

//go:embed libonnxruntime.so.mz
var Lib []byte
