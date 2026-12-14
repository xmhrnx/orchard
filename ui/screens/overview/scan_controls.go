package overview

import (
	"fmt"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/ui/components"
	"orchard/ui/env"
)

// ScanDialog lists the repositories found under a folder and adds the
// ones the user keeps checked.
type ScanDialog struct {
	env      *env.Env
	open     bool
	root     string
	scanning bool
	found    []string
	sel      *components.Selection
	dlg      *dialog.Dialog
	list     *scroll.Scroll
	add      *giode.ButtonElement
	cancel   *giode.ButtonElement
}

func (d *ScanDialog) handleCancel() { d.open = false }

// NewScanDialog creates the dialog. Create it once.
func NewScanDialog(e *env.Env) *ScanDialog {
	d := &ScanDialog{env: e, sel: components.NewSelection()}
	d.bindControls()
	return d
}

// Start scans root and opens the dialog with what it finds.
func (d *ScanDialog) Start(root string) {
	d.root, d.scanning, d.found, d.open = root, true, nil, true
	d.sel.Clear()
	d.env.WS.Scan(root, func(found []string, err error) {
		d.scanning, d.found = false, found
		d.sel.SetAll(found, true)
		d.env.Fail("Scanning", err)
	})
}

func (d *ScanDialog) addSelected() {
	paths := d.sel.Keys()
	d.open = false
	d.env.WS.AddPaths(paths, func(added int, err error) {
		d.env.Done(fmt.Sprintf("Added %d repositories", added), err)
	})
}

func (d *ScanDialog) content() giode.Element {
	var body giode.Element
	switch {
	case d.scanning:
		body = scanningRepos()
	case len(d.found) == 0:
		body = noNewRepos()
	default:
		body = d.bodyContent()
	}
	d.add.Disabled(d.sel.Count() == 0)
	return d.contentView(body)
}

// Layout draws the dialog.
func (d *ScanDialog) Layout(gtx giode.Context) giode.Dimensions { return d.dlg.Layout(gtx) }

func (d *ScanDialog) rows() giode.Element {
	rows := make([]giode.Element, 0, len(d.found))
	for _, p := range d.found {
		rel, err := filepath.Rel(d.root, p)
		if err != nil {
			rel = p
		}
		rows = append(rows, d.selectRow(p, func() giode.Element {
			return scanResultsRowsStack(p, rel)
		}))
	}
	return scanResultsRowsView(rows)
}
