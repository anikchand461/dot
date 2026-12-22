package ui

import (
	"path/filepath"

	"gioui.org/io/key"
)

// phoneBack handles Android's Back key without letting it fall through to
// Android's default "finish the activity" behavior. Each press closes the
// current layer; at the root it is consumed without navigating or quitting.
func (a *App) phoneBack(gtx C) {
	h := &a.homeUI
	switch {
	case a.cv.Editing():
		a.cv.FinishText()
	case a.exportUI.on:
		a.exportUI.on, a.exportUI.data = false, nil
	case a.pngUI.on:
		a.cancelPNGExport()
	case a.paletteUI.on:
		a.paletteUI.on = false
	case a.showHelp:
		a.closeShortcuts()
	case a.settingsUI.over:
		a.settingsUI.over = false
	case a.findUI.on:
		a.closeFind(gtx)
	case a.phone.workspaceDrawer:
		a.phone.workspaceDrawer = false
	case a.phone.moreSheet:
		a.phone.moreSheet = false
	case a.phone.zoomChipOpen:
		a.phone.zoomChipOpen = false
	case a.phone.topHidden:
		a.phone.topHidden = false
	case a.cv.Cropping():
		a.cv.CancelCrop()
	case a.cv.Picking():
		a.cv.CancelPick()
	case a.showMenu || a.showStyle || a.showPages || a.showSetup || a.stickerUI.on || a.selExporting:
		a.showMenu, a.showStyle, a.showPages, a.showSetup = false, false, false, false
		a.stickerUI.on, a.selExporting = false, false
	case a.focus:
		a.focus = false
	case a.cv.HasSelection():
		a.cv.ClearSelection()
	case !a.home:
		a.goHome()
	case h.noteMenu.path != "":
		h.noteMenu.path = ""
	case h.tagEdit.path != "":
		h.tagEdit = tagEdit{}
	case h.confirmDelete != nil:
		h.confirmDelete = nil
	case h.renaming != nil:
		h.renaming = nil
	case h.avatarMenu:
		h.avatarMenu = false
	case a.showAccountIntro():
		a.doneAccountIntro()
	case a.showSearchIntro():
		a.doneSearchIntro()
	case a.showWhatsNew():
		a.doneWhatsNew()
	case a.statsUI.on:
		a.closeStatsLayer()
	case a.boardUI.on || a.settingsUI.on || h.gallery:
		a.leavePages()
	case a.phone.drawer:
		a.phone.drawer = false
	case h.search.Text() != "" || gtx.Focused(&h.search):
		h.search.SetText("")
		gtx.Execute(key.FocusCmd{})
	case a.homeDir() != filepath.Clean(a.cfg.Dir()):
		a.openFolder(filepath.Dir(a.homeDir()))
	}
}
