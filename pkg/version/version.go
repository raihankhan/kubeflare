// Package version exposes the build-time version string.
//
// The value is overridden at build time via the Makefile:
//
//	-ldflags "-X github.com/raihankhan/kubeflare/pkg/version.Version=vX.Y.Z"
//
// It defaults to "0.0.1" for `go run` and `go build` invocations. Code that
// prints the version prepends a "v" so users see e.g. "v0.0.1".
package version

// Version is the build-time version string. Keep the variable name stable;
// the Makefile references it by symbol.
var Version = "0.0.1"
