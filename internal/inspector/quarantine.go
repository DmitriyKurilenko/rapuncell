package inspector

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func CheckQuarantine(appPath string) model.QuarantineInfo {
	info := model.QuarantineInfo{}

	cmd := exec.Command("xattr", "-l", appPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return info
	}

	output := out.String()
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, "com.apple.quarantine") {
			continue
		}

		info.Present = true
		info.Raw = line

		parts := strings.Split(line, ": ")
		if len(parts) < 2 {
			continue
		}

		value := parts[len(parts)-1]
		fields := strings.Split(value, ";")
		if len(fields) < 2 {
			continue
		}

		info.Agent = fields[0]

		if ts, err := strconv.ParseInt(fields[1], 16, 64); err == nil {
			info.Timestamp = ts
		}
	}

	contentsDir := appPath + "/Contents"
	cmd2 := exec.Command("xattr", "-l", contentsDir)
	var out2 bytes.Buffer
	cmd2.Stdout = &out2
	cmd2.Stderr = &out2
	_ = cmd2.Run()

	output2 := out2.String()
	for _, line := range strings.Split(output2, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "com.apple.quarantine") {
			info.Present = true
			info.Raw = line
			break
		}
	}

	return info
}

func ParseQuarantineTimestamp(raw string) string {
	parts := strings.Split(raw, ";")
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if ts, err := strconv.ParseInt(p, 16, 64); err == nil {
			return fmt.Sprintf("timestamp: %d", ts)
		}
	}
	return ""
}
