package project

import (
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/project"
	"orchard/internal/tasks"
	"orchard/ui/components"
	"orchard/ui/env"
)

// Task kinds, so starting one again replaces the one running.
const (
	taskRun   = "run"
	taskDev   = "dev"
	taskBuild = "build"
	taskTool  = "tool"
	taskSetup = "setup"
)

// ProjectBar puts the project's own commands in the repository header:
// Run and a Build with a target dropdown for Giode apps, the start, dev
// and build scripts for npm projects, run and build for Go modules.
type ProjectBar struct {
	env     *env.Env
	repoID  func() string
	found   map[string]detected
	doctor  *doctorCache
	targets *BuildTargetsPanel
	popover *components.Popover
	// setups is the setup task started from the bar, by repository, so
	// doctor runs again once it ends.
	setups         map[string]*tasks.Task
	run            *giode.ButtonElement
	dev            *giode.ButtonElement
	build          *giode.ButtonElement
	signedBuild    *giode.ButtonElement
	chooser        *components.IconAction
	giode          *giode.MenuElement
	giodeBtn       giode.Element
	node           *giode.MenuElement
	nodeBtn        giode.Element
	signingConfirm *components.ConfirmDialog
}

func (b *ProjectBar) handlePopoverContent() giode.Element { return b.targets }

func (b *ProjectBar) handleRun() { b.toggle(taskRun) }

func (b *ProjectBar) handleDev() { b.toggle(taskDev) }

func (b *ProjectBar) handleDoctor() { b.tool("Doctor", "doctor") }

func (b *ProjectBar) setupAll() { b.setup("all") }

func (b *ProjectBar) upgradeGiode() { b.tool("Upgrade Giode", "upgrade") }

func (b *ProjectBar) updateCLI() { b.tool("Update giode CLI", "self-update") }

func (b *ProjectBar) handleBumpPatchVersion() { b.tool("Bump patch", "bump", "patch") }

func (b *ProjectBar) handleBumpMinorVersion() { b.tool("Bump minor", "bump", "minor") }

func (b *ProjectBar) handleBumpMajorVersion() { b.tool("Bump major", "bump", "major") }

func (b *ProjectBar) handleCleanBuildOutput() { b.tool("Clean", "clean") }

// NewProjectBar creates the bar for whichever repository repoID names.
// Create it once.
func NewProjectBar(e *env.Env, repoID func() string) *ProjectBar {
	b := &ProjectBar{env: e, repoID: repoID, found: map[string]detected{}, doctor: newDoctorCache(e), setups: map[string]*tasks.Task{}}
	b.signingConfirm = newSigningConfirmation()
	b.targets = NewBuildTargetsPanel(e, b.doctor, repoID, func() {
		b.popover.Close()
		b.startBuild()
	}, func() { b.popover.Close(); b.startSignedBuild() }, b.setup, b.settingUp)
	b.bindControls(e)
	b.giodeBtn = b.giode.Trigger(projectBarGiodeTools(func() {}))
	b.node = b.newNode()
	b.nodeBtn = b.node.Trigger(projectBarPackageTools(func() {}))
	return b
}

// Layout draws the bar; it is empty for repositories that aren't a
// recognised project.
func (b *ProjectBar) Layout(gtx giode.Context) giode.Dimensions {
	b.afterSetup()
	p, ok := b.current()
	if !ok {
		return noProject().Layout(gtx)
	}
	busy := b.running(taskBuild)
	b.build.Disabled(busy)
	b.signedBuild.Disabled(busy)
	badge := p.Kind.Title()
	if p.Kind == project.Node {
		badge = p.Manager
	}
	if busy {
		b.build.Label("Building…")
	} else {
		b.build.Label("Build")
	}
	return b.view(badge, p).Layout(gtx)
}

// runButton shows Run, or Stop while the task runs.
func (b *ProjectBar) runButton(btn *giode.ButtonElement, kind, label string) giode.Element {
	if b.running(kind) {
		stop := "Stop"
		if label != "Run" {
			stop = "Stop " + strings.ToLower(label)
		}
		btn.Label(stop).Icon(stopIcon())
	} else {
		btn.Label(label).Icon(playIcon())
	}
	return btn
}
