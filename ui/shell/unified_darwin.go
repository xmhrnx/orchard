//go:build darwin

package shell

// unifiedTitleBar: on macOS the view runs under a transparent title bar
// that keeps only the native traffic lights, as Safari and Finder do.
const unifiedTitleBar = true
