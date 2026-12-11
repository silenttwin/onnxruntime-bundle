//go:build windows && arm64

package onnxruntime

import ort "github.com/silenttwin/onnxruntime-bundle/windows/arm64"

const libName = "onnxruntime.dll"

const libSum = ort.Sum

var libData = ort.Lib
