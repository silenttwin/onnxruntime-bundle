//go:build linux && arm64

package onnxruntime

import ort "github.com/silenttwin/onnxruntime-bundle/linux/arm64"

const libName = "libonnxruntime.so"

const libSum = ort.Sum

var libData = ort.Lib
