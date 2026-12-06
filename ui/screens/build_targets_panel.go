package screens

import (
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/checkbox"

	"orchard/internal/project"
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
	fixAll    *giode.ButtonElement
	missing   []string
}

// NewBuildTargetsPanel creates the panel; build starts a build of the
// ticked targets, setup runs giode doctor install for what targets
// lack, and settingUp names the setups running ("" when none). Create
// it once.
func NewBuildTargetsPanel(e *env.Env, doctor *doctorCache, repoID func() string, build func(), setup func(...string), settingUp func() string) *BuildTargetsPanel {
	p := &BuildTargetsPanel{env: e, repoID: repoID, doctor: doctor, setup: setup, settingUp: settingUp,
		boxes: map[string]*checkbox.Checkbox{}, fixes: map[string]*giode.PressableElement{}}
	for _, t := range project.Targets {
		id, need := t.ID, t.Setup
		p.boxes[id] = giode.Input.Checkbox("", giode.Styles{Background: theme.Primary, BorderColor: theme.Muted}).
			OnChange(func(on bool) { p.set(id, on) })
		if t.Settable() {
			p.fixes[id] = giode.Pressable(func(s giode.PressState) giode.Element {
				st := giode.Styles{FontSize: 12, FontWeight: giode.FontWeightSemiBold, Color: theme.Primary,
					Padding: giode.SymmetricInset(8, 3), BorderRadius: 6}
				if s.Hovered {
					st.Background = giode.Mix("theme.primary", "transparent", 0.85)
				}
				return giode.Text("Set up", st)
			}).Label("Set up " + need + " with giode doctor install").OnClick(func(giode.ClickEvent) { setup(need) })
		}
	}
	p.fixAll = components.Button("Set up missing tools", "download", components.Secondary, func() { setup(p.missing...) })
	p.recheck = components.NewIconAction("fetch", "Check again with giode doctor", func() { doctor.refresh(p.dir()) })
	p.build = components.Button("Build", "play", components.Primary, build)
	return p
}

func (p *BuildTargetsPanel) dir() string {
	if r := p.env.WS.Repo(p.repoID()); r != nil {
		return r.Path
	}
	return ""
}

// Targets is what Build builds for the repository: the saved choice, or
// this computer's own platform before anything was chosen.
func (p *BuildTargetsPanel) Targets() []string {
	if r := p.env.WS.Repo(p.repoID()); r != nil && len(r.BuildTargets) > 0 {
		return r.BuildTargets
	}
	return project.DefaultTargets()
}

func (p *BuildTargetsPanel) set(id string, on bool) {
	var next []string
	for _, t := range project.Targets {
		chosen := t.ID == id && on
		if t.ID != id {
			for _, cur := range p.Targets() {
				chosen = chosen || cur == t.ID
			}
		}
		if chosen {
			next = append(next, t.ID)
		}
	}
	if len(next) == 0 {
		p.env.Toasts.Show(giode.ToastInfo, "Keep at least one target")
		return
	}
	p.env.Fail("Saving build targets", p.env.WS.SetBuildTargets(p.repoID(), next))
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
	box := giode.Element(p.boxes[t.ID])
	title, sub := theme.Body, theme.CodeDim
	if !avail.OK && !chosen {
		box = giode.Box(giode.Styles{Width: 18, Height: 18, BorderRadius: 4, BorderWidth: 1, BorderColor: theme.Hairline, Background: theme.Sunken})
		title = theme.Tinted(title, theme.Faint)
	}
	right := giode.Element(giode.Text(t.ID, sub))
	if !avail.OK {
		right = giode.Text(avail.Reason, giode.Styles{FontSize: 11.5, Color: theme.Warning, MaxWidth: 240, MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis})
		if fix := p.fixes[t.ID]; fix != nil && known {
			right = giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
				giode.Text(avail.Reason, giode.Styles{FontSize: 11.5, Color: theme.Warning, MaxWidth: 190, MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis}),
				p.fixButton(t, fix))
		}
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(2, 3)},
		box, giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(t.Title, title)), right)
}

// fixButton is a target's Set up link, or a spinner while its setup
// runs.
func (p *BuildTargetsPanel) fixButton(t project.Target, fix giode.Element) giode.Element {
	if running := p.settingUp(); running != "" {
		if strings.Contains(" "+running+" ", " "+t.Setup+" ") || strings.Contains(" "+running+" ", " all ") {
			return giode.Spinner(giode.Styles{Width: 14, Height: 14, Color: theme.Primary})
		}
		return giode.Box(giode.Styles{})
	}
	return fix
}

// missingSetups lists the distinct setups the unbuildable targets need.
func missingSetups(d project.Doctor) []string {
	var out []string
	for _, t := range project.Targets {
		if !t.Settable() || d.Available(t).OK {
			continue
		}
		seen := false
		for _, s := range out {
			seen = seen || s == t.Setup
		}
		if !seen {
			out = append(out, t.Setup)
		}
	}
	return out
}

func (p *BuildTargetsPanel) status(loaded bool, err error) giode.Element {
	switch {
	case !loaded:
		return giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 12, Height: 12, Color: theme.Primary}), giode.Text("Asking giode doctor what this computer can build…", theme.Caption))
	case err != nil:
		msg := err.Error()
		if hint := project.InstallHint("giode"); strings.Contains(msg, "not found") {
			msg = hint
		}
		return giode.Text(msg, giode.Styles{FontSize: 12, Color: theme.Warning, MaxWidth: 420})
	}
	if p.settingUp() != "" {
		return giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 12, Height: 12, Color: theme.Primary}),
			giode.Text("Setting up "+p.settingUp()+"; progress is in the console below.", theme.Caption))
	}
	return giode.Text("Checked with giode doctor. Your choice is saved for this repository.", theme.Caption)
}

// Layout draws the panel.
func (p *BuildTargetsPanel) Layout(gtx giode.Context) giode.Dimensions {
	d, loaded, err := p.doctor.get(p.dir())
	rows := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text("Build targets", theme.Overline)), p.recheck),
		p.status(loaded, err),
		giode.Divider(giode.Styles{Color: theme.Hairline}),
	}
	for _, t := range project.Targets {
		rows = append(rows, p.row(t, d, loaded && err == nil))
	}
	p.build.Label("Build " + count(len(p.Targets()), "target", "targets"))
	foot := []giode.Element{giode.Box(giode.Styles{FlexGrow: 1})}
	if p.missing = nil; loaded && err == nil {
		p.missing = missingSetups(d)
	}
	if len(p.missing) > 0 {
		busy := p.settingUp() != ""
		p.fixAll.Label("Set up " + strings.Join(p.missing, ", ")).Loading(busy).Disabled(busy)
		foot = []giode.Element{p.fixAll, giode.Box(giode.Styles{FlexGrow: 1})}
	}
	foot = append(foot, p.build)
	rows = append(rows, giode.Divider(giode.Styles{Color: theme.Hairline}),
		giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, foot...))
	return giode.Stack(giode.Styles{Width: 440, Gap: 6}, rows...).Layout(gtx)
}
