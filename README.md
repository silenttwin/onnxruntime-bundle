# onnxruntime-bundle

A bundled (`//go:embed`) distribution of [ONNX Runtime](https://github.com/microsoft/onnxruntime)

## Install

```bash
go get github.com/silenttwin/onnxruntime-bundle
```

## Usage

```go
import "github.com/silenttwin/onnxruntime-bundle"

func main() {
	// extract the embedded shared lib into your cache dir
	libPath, _ := onnxruntime.Extract("cacheDir/onnxruntime-bundle")

	// then dlopen libPath, e.g. with github.com/ebitengine/purego
}
```

## Supported OS (only Linux amd64 is tested)

| OS      | Architectures              |
| ------- | -------------------------- |
| macOS   | universal (arm64 + x86_64) |
| Linux   | amd64, arm64               |
| Windows | amd64, arm64               |

## No Telemetry

The Official ONNX Runtime builds have telemetry enabled by default and send trace
events to Microsoft over HTTPS. Env var `ORT_DISABLE_TELEMETRY=1` can be used to disable collection
at runtime, but the telemetry code remains in the binary.

The libraries bundled here are built from source with ONNX Runtime's
`--no_telemetry`, which omits the telemetry provider and its SDK from the libs at build time.

## License

This module, its sub-modules and the bundled ONNX Runtime libraries
([microsoft/onnxruntime](https://github.com/microsoft/onnxruntime)) are both
MIT licensed.

The bundled binaries also statically links third-party
components under their own licenses - among others Apache-2.0 (ONNX,
Abseil), BSD-3-Clause (Protobuf, RE2), MPL-2.0 (Eigen), MIT
(nlohmann/json, SafeInt) and zlib/BSL-1.0 (Boost). The set varies by build
configuration; review ORT's
[ThirdPartyNotices.txt](https://github.com/microsoft/onnxruntime/blob/main/ThirdPartyNotices.txt)
and confirm which licenses apply to what you ship.
