package inspector

import (
	"os/exec"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func CheckPlist(appPath string) model.PlistInfo {
	info := model.PlistInfo{}

	plistPath := appPath + "/Contents/Info.plist"

	if _, err := exec.Command("plutil", plistPath).Output(); err != nil {
		return info
	}

	info.Valid = true

	raw, err := exec.Command("plutil", "-p", plistPath).Output()
	if err != nil {
		return info
	}

	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		val := extractQuoted(line)

		switch {
		case strings.HasPrefix(line, `"CFBundleIdentifier"`):
			info.BundleID = val
		case strings.HasPrefix(line, `"CFBundleShortVersionString"`):
			info.Version = val
		case strings.HasPrefix(line, `"CFBundleVersion"`) && info.Version == "":
			info.Version = val
		case strings.HasPrefix(line, `"CFBundleDisplayName"`):
			info.DisplayName = val
		case strings.HasPrefix(line, `"CFBundleName"`) && info.DisplayName == "":
			info.DisplayName = val
		}
	}

	return info
}

func extractQuoted(line string) string {
	parts := strings.SplitN(line, "=>", 2)
	if len(parts) < 2 {
		return ""
	}
	val := strings.TrimSpace(parts[1])
	val = strings.Trim(val, `"`)
	return val
}
