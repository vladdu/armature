//go:build !dev

package main

// devReload is a no-op outside dev builds, so no reload code ships to users.
func devReload() {}
