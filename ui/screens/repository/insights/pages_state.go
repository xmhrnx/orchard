package insights

import (
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

// pagesCard keeps publishing information separate from repository traffic.
func (v *View) pagesCard(p *forge.PagesSite) giode.Element {
	status := p.Result
	if status == "" {
		status = p.Status
	}
	color := theme.Muted
	switch status {
	case "built", "success":
		status, color = "Deployed", theme.Success
	case "errored", "failure", "error":
		status, color = "Failed", theme.Danger
	case "building", "in_progress":
		status, color = "Deploying", theme.Warning
	default:
		status = strings.ReplaceAll(status, "_", " ")
	}
	details := []string{}
	switch {
	case p.Workflow:
		details = append(details, "GitHub Actions")
	case p.Branch != "":
		details = append(details, strings.TrimSpace(p.Branch+" "+p.Path))
	}
	if p.Domain != "" {
		details = append(details, p.Domain)
	}
	if p.HTTPS != nil {
		https := "HTTPS optional"
		if *p.HTTPS {
			https = "HTTPS enforced"
		}
		details = append(details, https)
	}
	if p.Commit != "" {
		details = append(details, p.Commit[:min(7, len(p.Commit))])
	}
	if !p.Updated.IsZero() {
		details = append(details, "Updated "+components.Ago(p.Updated))
	}
	if len(details) == 0 && status == "" && p.URL == "" {
		details = append(details, "Site details unavailable. Check Pages and Deployments read access.")
	}
	return v.pagesCardView(status, color, p, details)
}
