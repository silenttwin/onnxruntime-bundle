// Package onnxruntime embeds a telemetry-free build of the ONNX Runtime
// native library so that a Go program can load it without a separate
// installation.
//
// The libraries are built from source with --no_telemetry by
// .github/workflows/build-ort.yml and tagged after the ONNX Runtime release
// they bundle. Each library living in its own module keeps the root module
// zip small and keeps platform builds narrow: a plain build with a committed
// go.mod fetches only the root module plus the one submodule for the target
// platform. `go get`, `go mod download` and `go mod vendor` still download
// every submodule zip once, because they pin the whole build list.
//
// There is no build for every OS/arch combination: on a platform without a
// lib_*.go file, this package fails to compile.
package onnxruntime

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/minio/minlz"
)

const hashFileSuffix = ".xxh3"

// Extract writes the embedded lib and its hash file into libDir and returns
// its path. The returned path is for dlopen, for example with
// github.com/ebitengine/purego.
func Extract(libDir string) (libPath string, err error) {
	dest := filepath.Join(libDir, libName)
	hashFile := dest + hashFileSuffix

	if _, err := os.Stat(dest); err == nil {
		sum, _ := os.ReadFile(hashFile)
		if string(sum) == libSum {
			return dest, nil
		}
	}

	// best-effort. it can fail even if writing into the dir works
	_ = os.MkdirAll(libDir, 0o755)

	tmp, err := os.CreateTemp(libDir, ".onnxruntime-*")
	if err != nil {
		return "", fmt.Errorf("onnxruntime: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err := io.Copy(tmp, minlz.NewReader(bytes.NewReader(libData))); err != nil {
		return "", fmt.Errorf("onnxruntime: extract: %w", err)
	}

	if err := tmp.Chmod(0o644); err != nil {
		return "", fmt.Errorf("onnxruntime: extract: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("onnxruntime: extract: %w", err)
	}

	if err := os.Rename(tmp.Name(), dest); err != nil {
		return "", fmt.Errorf("onnxruntime: extract: %w", err)
	}

	// worst-case we extract again next time
	_ = os.WriteFile(hashFile, []byte(libSum), 0o644)

	return dest, nil
}
