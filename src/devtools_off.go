//go:build !sdtools

package main

// runDevTool: the developer tools are left out of normal builds (devtools.go).
func runDevTool() bool { return false }
