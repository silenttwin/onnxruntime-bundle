//go:build linux && amd64

package onnxruntime

import ort "github.com/silenttwin/onnxruntime-bundle/linux/amd64"

const libName = "libonnxruntime.so"

const libSum = ort.Sum

var libData = ort.Lib
