package project

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"

	"orchard/internal/project"
	"orchard/internal/signing"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// BuildTargetsPanel is the build dropdown: every giode target, checked
// against giode doctor, with the ones to build ticked. The choice is
// saved per repository at once, so Build needs no setup next time.
type BuildTargetsPanel struct {
	env       *env.Env
	repoID    func() string
	doctor    *doctorCache
	setup     func(setups ...string)
	settingUp func() string
	boxes     map[string]*checkbox.Checkbox
	fixes     map[string]*giode.PressableElement
	recheck   *components.IconAction
	build     *giode.ButtonElement
	signed    *giode.ButtonElement
	fixAll    *giode.ButtonElement
	missing   []string
}

// NewBuildTargetsPanel creates the panel; build starts a build of the
// ticked targets, setup runs giode doctor install for what targets
// lack, and settingUp names the setups running ("" when none). Create
// it once.
func NewBuildTargetsPanel(e *env.Env, doctor *doctorCache, repoID func() string, build, signed func(), setup func(...string), settingUp func() string) *BuildTargetsPanel {
	p := &BuildTargetsPanel{
		env: e, repoID: repoID, doctor: doctor, setup: setup, settingUp: settingUp,
		boxes: map[string]*checkbox.Checkbox{}, fixes: map[string]*giode.PressableElement{},
	}
	for _, t := range project.Targets {
		id, need := t.ID, t.Setup
		p.boxes[id] = targetCheckbox(func(on bool) { p.set(id, on) })
		if t.Settable() {
			p.fixes[id] = newSetupLink(need, func(s giode.PressState) giode.Element {
				st := giode.Styles{
					FontSize: 12, FontWeight: giode.FontWeightSemiBold, Color: theme.Primary,
					Padding: giode.SymmetricInset(8, 3), BorderRadius: 6,
				}
				if s.Hovered {
					st.Background = giode.Mix("theme.primary", "transparent", 0.85)
				}
				return setupLabel(st)
			}, func(giode.ClickEvent) { setup(need) })
		}
	}
	p.fixAll = setupAllButton(func() { setup(p.missing...) })
	p.recheck = recheckButton(func() { doctor.refresh(p.dir()) })
	p.bindControls(build, signed)
	return p
}

// Layout draws the panel.
func (p *BuildTargetsPanel) Layout(gtx giode.Context) giode.Dimensions {
	d, loaded, err := p.doctor.get(p.dir())
	status := p.status(loaded, err)
	rows := make([]giode.Element, 0, len(project.Targets))
	for _, t := range project.Targets {
		rows = append(rows, p.row(t, d, loaded && err == nil))
	}
	p.build.Label("Build " + components.Plural(len(p.Targets()), "target", "targets"))
	canSign := false
	p.missing = nil
	if loaded && err == nil {
		p.missing = missingSetups(d)
	}
	if len(p.missing) > 0 {
		busy := p.settingUp() != ""
		p.fixAll.Label("Set up " + strings.Join(p.missing, ", ")).Disabled(busy)
	}
	for _, t := range p.Targets() {
		if p.env.CanSignWithCoffer() && signing.Supported(t) {
			canSign = true
			break
		}
	}
	return p.view(status, rows, canSign).Layout(gtx)
}

// fixButton is a target's Set up link, or a download icon while its setup
// runs.
func (p *BuildTargetsPanel) fixButton(t project.Target, fix giode.Element) giode.Element {
	if running := p.settingUp(); running != "" {
		if strings.Contains(" "+running+" ", " "+t.Setup+" ") || strings.Contains(" "+running+" ", " all ") {
			return setupInProgress()
		}
		return fixButtonBox()
	}
	return fix
}

func (p *BuildTargetsPanel) row(t project.Target, d project.Doctor, known bool) giode.Element {
	avail := project.Availability{OK: true}
	if known {
		avail = d.Available(t)
	}
	chosen := false
	for _, id := range p.Targets() {
		chosen = chosen || id == t.ID
	}
	p.boxes[t.ID].SetChecked(chosen)
	title := theme.Body
	if !avail.OK && !chosen {
		title = theme.Tinted(title, theme.Faint)
	}
	return p.targetRow(t, avail, chosen, title, p.fixes[t.ID])
}

func (p *BuildTargetsPanel) status(loaded bool, err error) giode.Element {
	switch {
	case !loaded:
		return checkingTargets()
	case err != nil:
		msg := err.Error()
		if hint := project.InstallHint("giode"); strings.Contains(msg, "not found") {
			msg = hint
		}
		return doctorError(msg)
	}
	if p.settingUp() != "" {
		return p.statusRow()
	}
	return targetsReady()
}
