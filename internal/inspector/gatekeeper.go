package inspector

import (
	"bytes"
	"os/exec"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func CheckGatekeeper(appPath string) model.GatekeeperInfo {
	info := model.GatekeeperInfo{}

	cmd := exec.Command("spctl", "-a", "-vvvv", appPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	_ = cmd.Run()

	info.Raw = out.String()

	if strings.Contains(info.Raw, "rejected") {
		info.Rejected = true
	}

	for _, line := range strings.Split(info.Raw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "source=") {
			info.Source = strings.TrimPrefix(line, "source=")
		}
	}

	return info
}
