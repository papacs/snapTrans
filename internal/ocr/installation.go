package ocr

import (
	"os"
	"path/filepath"
	"strings"
)

// CheckInstallation verifies the installed files without starting the engine,
// staging a runtime profile, or fetching missing language packs. Non-bundled
// executables have no known manifest and must not be reported as verified.
func CheckInstallation(resolved, language string) string {
	cache, _ := os.UserCacheDir()
	return checkInstallation(resolved, language, cache, stockOCRRuntimeProfile)
}

func checkInstallation(resolved, language, cache string, profile ocrRuntimeProfile) string {
	if status := checkBundledModels(resolved, language, profile); status != "verified" {
		return status
	}
	if language == "th" || language == "auto" {
		model, keys := thaiAssets(cache)
		if cache == "" || validateOCRRuntimeCache(model.sourceDir, []ocrRuntimeAsset{model, keys}) != nil {
			return "thai"
		}
	}
	return "verified"
}

func checkBundledModels(resolved, language string, profile ocrRuntimeProfile) string {
	exe := profile.executable
	digest, _, err := hashOCRRuntimeAsset(resolved, exe.size, nil)
	if err != nil || digest != exe.digest || !strings.EqualFold(filepath.Base(resolved), exe.name) {
		if language == "th" || language == "auto" {
			return "unsupported"
		}
		return "custom"
	}
	files := profile.files
	if language == "th" {
		files = files[:2]
	}
	if validateOCRRuntimeCache(filepath.Join(filepath.Dir(resolved), "models"), files) != nil {
		return "models"
	}
	return "verified"
}
