package inspector

import (
	"path/filepath"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func Inspect(appPath string) *model.App {
	name := filepath.Base(appPath)
	name = strings.TrimSuffix(name, ".app")

	diag := model.Diagnostics{
		Quarantine:    CheckQuarantine(appPath),
		Gatekeeper:    CheckGatekeeper(appPath),
		Signature:     CheckSignature(appPath),
		Structure:     CheckStructure(appPath),
		Translocation: CheckTranslocation(appPath),
		Plist:         CheckPlist(appPath),
	}

	app := &model.App{
		Path:        appPath,
		Name:        name,
		BundleID:    diag.Plist.BundleID,
		Version:     diag.Plist.Version,
		Diagnostics: diag,
	}

	if diag.Plist.DisplayName != "" {
		app.Name = diag.Plist.DisplayName
	}

	classify(app)
	return app
}

func InspectMany(paths []string) []*model.App {
	apps := make([]*model.App, len(paths))
	for i, p := range paths {
		apps[i] = Inspect(p)
	}
	return apps
}

func classify(app *model.App) {
	d := app.Diagnostics

	if d.Translocation.Active {
		app.Status = model.StatusTranslocation
		app.Issues = append(app.Issues, model.Issue{
			Type:        model.IssueTranslocation,
			Description: "App Translocation active — app running from read-only DMG mount",
			Fixable:     true,
		})
		return
	}

	if d.Gatekeeper.Rejected && d.Signature.Signed &&
		strings.Contains(d.Signature.Status, "not valid") {
		app.Status = model.StatusBlocked
		app.Issues = append(app.Issues, model.Issue{
			Type:        model.IssueGatekeeperBlocked,
			Description: "Gatekeeper rejected — signature not valid or notarization missing",
			Fixable:     true,
		})
	}

	if d.Quarantine.Present && !d.Gatekeeper.Rejected {
		app.Status = model.StatusQuarantine
		app.Issues = append(app.Issues, model.Issue{
			Type:        model.IssueQuarantined,
			Description: "Quarantine attribute present (agent: " + d.Quarantine.Agent + ")",
			Fixable:     true,
		})
	}

	if d.Gatekeeper.Rejected && d.Quarantine.Present {
		app.Status = model.StatusDamaged
		app.Issues = append(app.Issues, model.Issue{
			Type:        model.IssueDamagedBundle,
			Description: "Damaged bundle — quarantine + rejected signature",
			Fixable:     true,
		})
	}

	if !d.Signature.Signed && !d.Quarantine.Present && !d.Gatekeeper.Rejected {
		app.Status = model.StatusBadSignature
		app.Issues = append(app.Issues, model.Issue{
			Type:        model.IssueBadSignature,
			Description: "Application is unsigned",
			Fixable:     true,
		})
	}

	if !d.Plist.Valid {
		app.Issues = append(app.Issues, model.Issue{
			Type:        model.IssueCorruptPlist,
			Description: "Info.plist is corrupt or unreadable",
			Fixable:     false,
		})
		if app.Status == model.StatusClean {
			app.Status = model.StatusUnknown
		}
	}

	if d.Signature.Signed && !d.Signature.Notarized && !d.Gatekeeper.Rejected && !d.Quarantine.Present {
		app.Issues = append(app.Issues, model.Issue{
			Type:        model.IssueMissingEntitlements,
			Description: "Signed but not notarized — may be blocked on first launch",
			Fixable:     false,
		})
	}

	if len(app.Issues) == 0 {
		app.Status = model.StatusClean
	}
}
