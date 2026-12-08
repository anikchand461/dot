//go:build !darwin || !cgo

package menubar

// Native: the system has a menu bar for the app.
const Native = false

// Install does nothing: the app draws the menus.
func Install(menus func() []Menu, run func(id string)) {}
