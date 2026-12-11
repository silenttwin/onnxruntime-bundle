//go:build darwin

package onnxruntime

import ort "github.com/silenttwin/onnxruntime-bundle/darwin"

const libName = "libonnxruntime.dylib"

const libSum = ort.Sum

var libData = ort.Lib
