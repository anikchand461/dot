# dot! for Android phones

dot! on a phone: the same notebooks, pens, PDFs, Analytics and badges, laid
out for a small touch screen. It's its own app (`app.dot.mobile`,
`dot-android-mobile.apk`), separate from the tablet app in `android_tab/`.

## Kept apart from the desktop

Nothing under `internal/ui` or `internal/update` is changed for the phone:

- `ui/` is a **copy of `internal/ui`** with the phone's layout added
  (`ui/phone.go`, and the places that call it). The desktop and tablet apps
  never compile it. A feature added to `internal/ui` later reaches the
  phone only when it's copied in here too.
- `update/` is a copy of `internal/update` whose Android updater fetches
  `dot-android-mobile.apk` (the tablet's is `dot-android-tab.apk`).
- The rest (`internal/canvas`, `internal/stats`, `internal/account`, …) is
  shared as it is.

## The phone's layout

Below 600 dp wide, or 480 dp tall (Material's *compact* window). The phone
chrome uses Material 3 compact tokens: tonal surfaces, rounded buttons,
primary-container selection states, and 48 dp touch targets.

| | |
|---|---|
| **Notebook** | A clear top bar with Home, the notebook name, undo, redo, fullscreen focus, and menu. The **bottom bar** shows only the current tool, **Tools**, and **Style**. Tools opens a Notion-style workspace drawer with every tool, page and zoom controls, and notebook actions; nothing essential requires horizontal scrolling. Focus mode hides the chrome and leaves a **Controls** button to restore it. Pen opens a wrapping pen picker first, then a color grid and full-width width slider. |
| **Home** | A quieter **My notebooks** dashboard with search, large New/Open/Annotate actions, folder chips, and two-column notebook cards. The bottom bar has four tabs: Notes, Templates, Stats, **More**. More opens the complete sidebar, including Leaderboard, Settings, updates, account, theme, and GitHub. A large round **+** makes a notebook. |
| **Menu** | A full-width, scrollable action sheet with large rows instead of a narrow desktop menu. Update popups stay out of the way; updates remain available from More. |
| **Leaderboard** | A compact ranked list with full-width player cards, wrapping names and levels, colored top-three ranks, and readable scores instead of the desktop podium. |
| **Size** | The interface at 125%, so buttons are about 50 dp: above Android's 48 dp minimum for a finger. |
| **Touch** | Everything the tablet has: pen pressure, finger writing until a pen is used, pinch, two- and three-finger taps for undo and redo, palm rejection, long press for a notebook's menu. Text editing has a fixed formatting bar and **Done** button; Android Back closes the current layer or returns to Home instead of quitting. Live Room is not included in the phone app. |

On a wider screen (a tablet) it lays out like the tablet app.

## Build

```sh
./android_mobile/build.sh            # → android_mobile/build/dot-android-mobile.apk (arm64)
adb install -r android_mobile/build/dot-android-mobile.apk
```

The same needs and release key as `android_tab/` (see its README); it uses
the tablet's gogio.

## See it on a computer

```sh
go run ./android_mobile                                          # a phone-sized window
go test ./android_mobile/ui -run TestPhone                       # phone interaction regressions
UI_SNAP=/tmp/shots go test ./android_mobile/ui -run PhoneSnapshot # pictures, upright and on its side
```
