// Package darwin embeds the telemetry-free libonnxruntime.dylib for macOS
// (universal: arm64 + x86_64), built by .github/workflows/build-ort.yml.
package darwin

import _ "embed"

//go:embed libonnxruntime.dylib.mz
var Lib []byte
