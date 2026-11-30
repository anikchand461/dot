# Patched Gio

Upstream gioui.org v0.10.3, used through the `replace` in dot's go.mod.
Changes, all marked "dot patch":

- app/os_windows.go: a pen (PT_PEN) is reported as pointer.Mouse instead
  of pointer.Touch, so pen strokes draw rather than pan, and pen hover
  updates the cursor. The window also remembers which cursor it shows,
  for the crosshair image below.
- app/dot_cursor*.go, app/os_macos.m, app/os_windows.go:
  app.SetCrosshairImage lets pointer.CursorCrosshair be an image drawn by
  the system (macOS and Windows; elsewhere it reports false). dot uses it
  for the pen dot, which then follows the pen with no lag.

To upgrade Gio: copy the new release here, reapply these changes, and
bump the version in go.mod.
