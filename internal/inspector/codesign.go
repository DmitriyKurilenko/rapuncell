package inspector

import (
	"bytes"
	"os/exec"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func CheckSignature(appPath string) model.SignatureInfo {
	info := model.SignatureInfo{}

	cmd := exec.Command("codesign", "-dvvvv", appPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	_ = cmd.Run()

	info.Raw = out.String()
	info.Signed = !strings.Contains(info.Raw, "not signed")

	for _, line := range strings.Split(info.Raw, "\n") {
		line = strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(line, "Authority="):
			info.Authority = append(info.Authority, strings.TrimPrefix(line, "Authority="))
		case strings.HasPrefix(line, "TeamIdentifier="):
			info.TeamID = strings.TrimPrefix(line, "TeamIdentifier=")
		case strings.HasPrefix(line, "Signature="):
			info.Status = strings.TrimPrefix(line, "Signature=")
		case strings.Contains(line, "Notarized"):
			info.Notarized = true
		}
	}

	cmd2 := exec.Command("codesign", "--display", "--entitlements", "-", appPath)
	var out2 bytes.Buffer
	cmd2.Stdout = &out2
	cmd2.Stderr = &out2
	_ = cmd2.Run()

	if strings.Contains(out2.String(), "com.apple.security.cs.disable-library-validation") ||
		strings.Contains(out2.String(), "Hardened Runtime") ||
		strings.Contains(out2.String(), "runtime") {
		info.Hardened = true
	}

	return info
}

func HasHardenedRuntime(appPath string) bool {
	cmd := exec.Command("codesign", "--display", "--entitlements", "-", appPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	_ = cmd.Run()
	return strings.Contains(out.String(), "runtime")
}
