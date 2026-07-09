package fixer

import (
	"golang.org/x/sync/errgroup"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

type Options struct {
	AllowAdHocSign           bool
	ReplaceExistingSignature bool
	AllowGatekeeperAllow     bool
	GatekeeperLabel          string
	AllowPermissionsRepair   bool
	ForcePermissionsRepair   bool
	AllowTranslocationCopy   bool
	TranslocationTargetDir   string
}

func DefaultOptions() Options {
	return Options{
		AllowTranslocationCopy: true,
		TranslocationTargetDir: "/Applications",
		GatekeeperLabel:        "rapuncell",
	}
}

func AdvancedOptions() Options {
	options := DefaultOptions()
	options.AllowAdHocSign = true
	options.ReplaceExistingSignature = true
	options.AllowPermissionsRepair = true
	options.ForcePermissionsRepair = true
	return options
}

func FixApps(apps []*model.App, concurrency int) []model.FixResult {
	return FixAppsWithOptions(apps, concurrency, DefaultOptions())
}

func FixAppsWithOptions(apps []*model.App, concurrency int, options Options) []model.FixResult {
	if concurrency <= 0 {
		concurrency = 4
	}

	results := make([]model.FixResult, len(apps))
	g := new(errgroup.Group)
	g.SetLimit(concurrency)

	for i, a := range apps {
		i, a := i, a
		g.Go(func() error {
			results[i] = FixAppWithOptions(a, options)
			return nil
		})
	}

	_ = g.Wait()
	return results
}
