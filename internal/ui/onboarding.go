package ui

import (
	"dot/internal/settings"
	"dot/internal/update"
)

// onboardingVersion is the first version with the animated writing-focused
// professional intro. Keeping the version in settings makes it a one-time experience for
// both new installations and users upgrading from 0.29.2.
const onboardingVersion = "0.30.0"

// onboardingSteps starts with an animated welcome and a platform-specific
// page, then walks through writing, diagrams, organization, and live
// collaboration. The account page offers Google sign-in without making it
// mandatory, and the final page hands off to Home.
var onboardingSteps = []tourStep{
	{
		title:   "Welcome to dot!",
		body:    "A fresh space for your ideas.",
		welcome: true,
	},
	{
		title:    "Welcome to dot!",
		body:     "A warm welcome for your computer.",
		platform: true,
	},
	{
		title: "Write without limits",
		body:  "A pen, a highlighter, and a blank page—your ideas start here.",
		art:   "write",
	},
	{
		title: "Shapes & diagrams",
		body:  "Turn thoughts into boxes, arrows, and connected ideas.",
		art:   "shapes",
	},
	{
		title: "Every notebook in its place",
		body:  "Organize pages, folders, and templates without losing the flow.",
		art:   "organize",
	},
	{
		title: "Create together, live",
		body:  "Share a room, see cursors move, and write together in real time.",
		art:   "collaborate",
	},
	{
		title:   "Google account (optional)",
		body:    "Sign in with Google to keep your progress across devices, or skip for now. dot! works fully offline.",
		account: true,
		art:     "account",
	},
	{
		title: "You're set",
		body:  "Your canvas is ready. Start writing whenever inspiration strikes.",
		art:   "finish",
	},
}

// startOnboarding starts the versioned intro before the older first-run
// tours. It is intentionally independent of TourDone: upgrading users get
// the new intro too, while new installations get it instead of two tours.
func (a *App) startOnboarding() {
	if !update.Released() || update.Version != onboardingVersion || a.cfg.OnboardingVersion == onboardingVersion || a.tourUI.on || a.isPane || a.loading != "" {
		return
	}
	if saved := settings.Load(); saved.OnboardingVersion == onboardingVersion {
		a.cfg.OnboardingVersion = saved.OnboardingVersion
		return
	}
	a.replayOnboarding()
}

// replayOnboarding shows the complete intro again, including in development
// builds and after OnboardingVersion has already been saved. Finishing or
// skipping it saves the usual one-time flag again.
func (a *App) replayOnboarding() {
	// The new sequence ends on Home, including when it is skipped. Start with
	// Home underneath the full-screen pages so the later cards have a stable
	// place to appear.
	a.home = true
	a.leavePages()
	a.tourUI = tourState{on: true, home: true, onboarding: true, steps: onboardingSteps}
	a.showMenu, a.showHelp, a.showStyle = false, false, false
}

// syncOnboardingPage keeps the intro visible if the user changes between
// Home and a notebook while it is open. Onboarding cards are centred and do
// not depend on a particular page's spotlight targets.
func (a *App) syncOnboardingPage() {
	if a.tourUI.onboarding {
		a.tourUI.home = a.home
	}
}

// finishOnboarding records that this version's intro was completed or
// skipped, and suppresses the older intro cards for this version as well.
func (a *App) finishOnboarding() {
	a.home = true
	a.leavePages()
	a.showMenu, a.showStyle, a.showSetup = false, false, false
	a.cfg.OnboardingVersion = onboardingVersion
	a.cfg.TourDone = true
	a.cfg.HomeTourDone = true
	a.cfg.AccountIntroDone = true
	a.cfg.SearchIntroDone = true
	a.cfg.NotesSeen = update.Version
}
