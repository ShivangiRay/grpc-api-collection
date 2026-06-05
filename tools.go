//go:build tools

package tools

// INTERVIEW KNOWLEDGE: Why tools.go?
// In Go, build-time CLI tools (like `swag` or code generators) are not directly imported by our application code.
// As a result, running `go mod tidy` will identify their dependencies as unused and prune them from `go.mod` and `go.sum`.
// The standard Go community practice is to create a `tools.go` file with the `//go:build tools` build tag.
// This file is ignored during normal compilation, but the Go module system parses its imports,
// preventing the toolchain from pruning these CLI tools and their dependencies (like `urfave/cli/v2`).
import (
	_ "github.com/swaggo/swag"
)
