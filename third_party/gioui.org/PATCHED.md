# Patched Gio

Upstream gioui.org v0.10.3, used through the `replace` in dot's go.mod.
Changes, all marked "dot patch":

- app/os_windows.go: a pen (PT_PEN) is reported as pointer.Mouse instead
  of pointer.Touch, so pen strokes draw rather than pan, and pen hover
  updates the cursor. The window also remembers which cursor it shows,
  for the crosshair image below.
- app/dot_cursor*.go, app/os_macos.m, app/os_windows.go:
  app.SetCrosshairImage lets pointer.CursorCrosshair be an image drawn by
  the system (macOS and Windows; elsewhere it reports false). dot no
  longer uses it (the pen shows the plain system crosshair), so it can be
  dropped on the next Gio upgrade.
- gpu/gpu.go (boundsForTransformedRect): a rectangle under a transform
  that only scales it (no rotation, shear or mirroring) stays a
  rectangle. Upstream, every rectangle clip and every paint under a zoom
  took the stencil path, so a page's clip and paper each needed a
  screen-sized stencil texture every frame, and each filled shape was
  stenciled twice. With a whiteboard on screen this grew the stencil
  textures to 8192² (about 130 MB).
- gpu/internal/metal/metal_darwin.go (shrinkStaging): the staging buffer
  for uploads grows to twice the most one frame has uploaded and was never
  given back; it is now freed when it is over 4× what the last ~2 seconds
  of frames needed.

To upgrade Gio: copy the new release here, reapply these changes, and
bump the version in go.mod.
