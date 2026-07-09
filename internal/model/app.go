package model

type Status uint8

const (
	StatusClean         Status = iota
	StatusQuarantine           // com.apple.quarantine present
	StatusBlocked              // Gatekeeper rejected
	StatusTranslocation        // App Translocation (read-only DMG mount)
	StatusBadSignature         // broken/expired signature
	StatusDamaged              // quarantine + bad signature
	StatusUnknown
)

func (s Status) String() string {
	switch s {
	case StatusClean:
		return "clean"
	case StatusQuarantine:
		return "quarantine"
	case StatusBlocked:
		return "blocked"
	case StatusTranslocation:
		return "translocation"
	case StatusBadSignature:
		return "bad_signature"
	case StatusDamaged:
		return "damaged"
	case StatusUnknown:
		return "unknown"
	default:
		return "unknown"
	}
}

func (s Status) Icon() string {
	switch s {
	case StatusClean:
		return "\u2713" // ✓
	case StatusQuarantine:
		return "\u26A0" // ⚠
	case StatusBlocked:
		return "\u26D4" // ⛔
	case StatusTranslocation:
		return "🔒"
	case StatusBadSignature:
		return "🔧"
	case StatusDamaged:
		return "\u274C" // ❌
	default:
		return "\u2753" // ❓
	}
}

type IssueType uint8

const (
	IssueQuarantined IssueType = iota
	IssueGatekeeperBlocked
	IssueTranslocation
	IssueBadSignature
	IssueDamagedBundle
	IssueMissingEntitlements
	IssueBadPermissions
	IssueCorruptPlist
)

func (i IssueType) String() string {
	switch i {
	case IssueQuarantined:
		return "quarantined"
	case IssueGatekeeperBlocked:
		return "gatekeeper_blocked"
	case IssueTranslocation:
		return "translocation"
	case IssueBadSignature:
		return "bad_signature"
	case IssueDamagedBundle:
		return "damaged_bundle"
	case IssueMissingEntitlements:
		return "missing_entitlements"
	case IssueBadPermissions:
		return "bad_permissions"
	case IssueCorruptPlist:
		return "corrupt_plist"
	default:
		return "unknown"
	}
}

type Issue struct {
	Type        IssueType `json:"type"`
	Description string    `json:"description"`
	Fixable     bool      `json:"fixable"`
}

type QuarantineInfo struct {
	Present   bool   `json:"present"`
	Agent     string `json:"agent"`
	Timestamp int64  `json:"timestamp"`
	Raw       string `json:"raw"`
}

type GatekeeperInfo struct {
	Rejected bool   `json:"rejected"`
	Source   string `json:"source"`
	Raw      string `json:"raw"`
}

type SignatureInfo struct {
	Signed    bool     `json:"signed"`
	Notarized bool     `json:"notarized"`
	Hardened  bool     `json:"hardened_runtime"`
	TeamID    string   `json:"team_id"`
	Authority []string `json:"authority"`
	Status    string   `json:"status"`
	Raw       string   `json:"raw"`
}

type StructureInfo struct {
	Architectures []string `json:"architectures"`
	Dylibs        []string `json:"dylibs,omitempty"`
}

type TranslocationInfo struct {
	Active bool   `json:"active"`
	Path   string `json:"path,omitempty"`
}

type PlistInfo struct {
	Valid       bool   `json:"valid"`
	BundleID    string `json:"bundle_id"`
	Version     string `json:"version"`
	DisplayName string `json:"display_name"`
}

type Diagnostics struct {
	Quarantine    QuarantineInfo    `json:"quarantine"`
	Gatekeeper    GatekeeperInfo    `json:"gatekeeper"`
	Signature     SignatureInfo     `json:"signature"`
	Structure     StructureInfo     `json:"structure"`
	Translocation TranslocationInfo `json:"translocation"`
	Plist         PlistInfo         `json:"plist"`
}

type App struct {
	Path        string      `json:"path"`
	Name        string      `json:"name"`
	BundleID    string      `json:"bundle_id"`
	Version     string      `json:"version"`
	Status      Status      `json:"status"`
	Issues      []Issue     `json:"issues"`
	Diagnostics Diagnostics `json:"diagnostics"`
	Selected    bool        `json:"-"`
}

type FixResult struct {
	App     string   `json:"app"`
	Fixed   []string `json:"fixed"`
	Skipped []string `json:"skipped,omitempty"`
	Unfixed []string `json:"unfixed"`
	Before  Status   `json:"before"`
	After   Status   `json:"after"`
	Error   string   `json:"error,omitempty"`
	// SkippedPaths records per-file skip reasons (e.g. permission errors on
	// individual nested files inside an .app bundle). Always paired with a
	// human-readable message in Skipped when populated.
	SkippedPaths []SkippedPath `json:"skipped_paths,omitempty"`
}

type SkippedPath struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}
