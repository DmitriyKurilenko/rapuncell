package inspector

import (
	"os"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func CheckTranslocation(appPath string) model.TranslocationInfo {
	info := model.TranslocationInfo{}

	if strings.HasPrefix(appPath, "/private/var/folders/") &&
		strings.Contains(appPath, "AppTranslocation") {
		info.Active = true
		info.Path = appPath
		return info
	}

	realPath, err := os.Readlink(appPath)
	if err != nil {
		return info
	}

	if strings.HasPrefix(realPath, "/private/var/folders/") &&
		strings.Contains(realPath, "AppTranslocation") {
		info.Active = true
		info.Path = realPath
	}

	return info
}
