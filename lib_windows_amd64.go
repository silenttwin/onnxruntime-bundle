//go:build windows && amd64

package onnxruntime

import ort "github.com/silenttwin/onnxruntime-bundle/windows/amd64"

const libName = "onnxruntime.dll"

const libSum = ort.Sum

var libData = ort.Lib
