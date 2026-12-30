//go:build unix

package main

// Visual C++ solo hace falta en Windows.
const hayVC = false

var (
	versionVC  = func() string { return "" }
	instalarVC = func(string) (uint32, error) { return 0, errSinPermiso }
)
