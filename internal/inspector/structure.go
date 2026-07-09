package inspector

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func CheckStructure(appPath string) model.StructureInfo {
	info := model.StructureInfo{}

	macOSDir := filepath.Join(appPath, "Contents", "MacOS")
	entries, err := os.ReadDir(macOSDir)
	if err != nil {
		return info
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		binaryPath := filepath.Join(macOSDir, entry.Name())
		archs := detectArch(binaryPath)
		info.Architectures = append(info.Architectures, archs...)

		dylibs := detectDylibs(binaryPath)
		info.Dylibs = append(info.Dylibs, dylibs...)
	}

	info.Architectures = uniqueStr(info.Architectures)
	info.Dylibs = uniqueStr(info.Dylibs)

	return info
}

func detectArch(binaryPath string) []string {
	cmd := exec.Command("file", binaryPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return nil
	}

	output := out.String()
	var archs []string

	for _, arch := range []string{"arm64", "x86_64", "arm64e"} {
		if strings.Contains(output, arch) {
			archs = append(archs, arch)
		}
	}

	if strings.Contains(output, "universal") || strings.Contains(output, "Mach-O universal") {
		if len(archs) == 0 {
			archs = []string{"universal"}
		}
	}

	return archs
}

func detectDylibs(binaryPath string) []string {
	cmd := exec.Command("otool", "-L", binaryPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return nil
	}

	var dylibs []string
	for _, line := range strings.Split(out.String(), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "@rpath") || strings.Contains(line, "@executable_path") {
			dylibs = append(dylibs, line)
		}
	}
	return dylibs
}

func uniqueStr(slice []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, s := range slice {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
