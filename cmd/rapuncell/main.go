package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/DmitriyKurilenko/rapuncell/internal/fixer"
	"github.com/DmitriyKurilenko/rapuncell/internal/inspector"
	"github.com/DmitriyKurilenko/rapuncell/internal/model"
	"github.com/DmitriyKurilenko/rapuncell/internal/scanner"
	"github.com/DmitriyKurilenko/rapuncell/internal/tui"
)

var (
	version          = "0.2.0"
	scanDir          string
	jsonOut          bool
	fixAll           bool
	allowAdhocSign   bool
	replaceSignature bool
	gatekeeperAllow  bool
	gatekeeperLabel  string
	allowPermissions bool
	showVer          bool
)

func init() {
	flag.StringVar(&scanDir, "scan-dir", "", "Directory to scan (default: /Applications, ~/Applications)")
	flag.BoolVar(&jsonOut, "json", false, "Output diagnostics as JSON")
	flag.BoolVar(&fixAll, "fix-all", false, "Fix all safely fixable issues without TUI")
	flag.BoolVar(&allowAdhocSign, "allow-adhoc-sign", false, "Allow ad-hoc signing of unsigned apps during --fix-all")
	flag.BoolVar(&allowAdhocSign, "allow-resign", false, "Deprecated alias for --allow-adhoc-sign")
	flag.BoolVar(&replaceSignature, "replace-signature", false, "Advanced repair: replace existing signatures with ad-hoc signatures during --fix-all")
	flag.BoolVar(&gatekeeperAllow, "gatekeeper-allow", false, "Advanced repair: add rejected apps to Gatekeeper allow-list during --fix-all")
	flag.StringVar(&gatekeeperLabel, "gatekeeper-label", "rapuncell", "Gatekeeper allow-list label for --gatekeeper-allow")
	flag.BoolVar(&allowPermissions, "allow-permissions", false, "Advanced repair: run recursive chmod permission repair during --fix-all")
	flag.BoolVar(&showVer, "version", false, "Show version")
}

func main() {
	flag.Parse()

	if showVer {
		fmt.Printf("rapuncell %s\n", version)
		os.Exit(0)
	}

	var dirs []string
	if scanDir != "" {
		dirs = []string{scanDir}
	}

	if fixAll {
		runFixAll(dirs)
		return
	}

	if jsonOut {
		runJSON(dirs)
		return
	}

	runTUI(dirs)
}

func runTUI(dirs []string) {
	m := tui.NewModel(dirs)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "rapuncell: %v\n", err)
		os.Exit(1)
	}
}

func runJSON(dirs []string) {
	paths, err := scanner.Scan(dirs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rapuncell: scan error: %v\n", err)
		os.Exit(1)
	}

	apps := inspector.InspectMany(paths)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(apps); err != nil {
		fmt.Fprintf(os.Stderr, "rapuncell: json error: %v\n", err)
		os.Exit(1)
	}
}

func runFixAll(dirs []string) {
	paths, err := scanner.Scan(dirs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rapuncell: scan error: %v\n", err)
		os.Exit(1)
	}

	apps := inspector.InspectMany(paths)

	var filtered []*model.App
	for _, a := range apps {
		for _, issue := range a.Issues {
			if issue.Fixable {
				filtered = append(filtered, a)
				break
			}
		}
	}

	options := fixer.DefaultOptions()
	options.AllowAdHocSign = allowAdhocSign
	options.ReplaceExistingSignature = replaceSignature
	options.AllowGatekeeperAllow = gatekeeperAllow
	options.GatekeeperLabel = gatekeeperLabel
	options.AllowPermissionsRepair = allowPermissions
	options.ForcePermissionsRepair = allowPermissions

	results := fixer.FixAppsWithOptions(filtered, 4, options)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(results); err != nil {
		fmt.Fprintf(os.Stderr, "rapuncell: json error: %v\n", err)
		os.Exit(1)
	}
}
