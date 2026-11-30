# Patched Gio

Upstream gioui.org v0.10.3, used through the `replace` in dot's go.mod.
The only change is in app/os_windows.go (Windows only): a pen
(PT_PEN) is reported as pointer.Mouse instead of pointer.Touch, so pen
strokes draw rather than pan, and pen hover updates the cursor.

To upgrade Gio: copy the new release here, reapply that change, and
bump the version in go.mod.
