package ocr

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

// Pinned to RapidAI/RapidOCR's v3.10.0 model registry. The original and
// compatible recognition model have different digests. Never convert other models.
const (
	thaiSource      = "https://www.modelscope.cn/models/RapidAI/RapidOCR/resolve/v3.10.0/"
	thaiModelURL    = thaiSource + "onnx/PP-OCRv5/rec/th_PP-OCRv5_rec_mobile.onnx"
	thaiKeysURL     = thaiSource + "paddle/PP-OCRv5/rec/th_PP-OCRv5_rec_mobile/ppocrv5_th_dict.txt"
	thaiOriginalSHA = "de541dd83161c241ff426f7ecfd602a0ba77d686cf3ab9a6c255ea82fd08006e"
)

func thaiAssets(cache string) (ocrRuntimeAsset, ocrRuntimeAsset) {
	dir := filepath.Join(cache, "snapTrans", "ocr-models", "thai-v5-3.10.0")
	return ocrRuntimeAsset{name: "th_PP-OCRv5_rec_mobile.onnx", sourceDir: dir, model: true,
			size: 7915294, digest: "38c37dad06ad267e17e961febce8931697d84a9ece707736459c6a69e2b1fd1d"},
		ocrRuntimeAsset{name: "ppocrv5_th_dict.txt", sourceDir: dir,
			size: 1767, digest: "57f5406f94bb6688fb7077f7be65f08bbd71cecf48c01ea26c522cb5c4836b7a"}
}

// PrepareThaiOCR downloads only fixed public assets, never screenshots or credentials.
func PrepareThaiOCR(ctx context.Context, path, language string) error {
	cwd, _ := os.Getwd()
	executable, _ := os.Executable()
	resolved, err := ResolveExecutablePath(path, cwd, executable)
	if err != nil {
		return err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	// Auto needs the default recognizer as well. Validate local dependencies
	// before starting a download or changing the active profile.
	switch checkBundledModels(resolved, language, stockOCRRuntimeProfile) {
	case "models":
		return errors.New("OCR model files are missing or damaged. Extract the complete RapidOCR-json v0.2.0 folder and save again")
	case "verified":
	default:
		return errors.New("Thai OCR requires the bundled RapidOCR-json v0.2.0 executable")
	}
	model, keys := thaiAssets(cache)
	if err := installThaiAsset(ctx, model, thaiModelURL); err != nil {
		return fmt.Errorf("Thai OCR model: %w", err)
	}
	if err := installThaiAsset(ctx, keys, thaiKeysURL); err != nil {
		return fmt.Errorf("Thai OCR dictionary: %w", err)
	}
	// Validate the full configuration before the settings transaction.
	_, err = workerCommand(ctx, resolved, "th")
	return err
}

func installThaiAsset(ctx context.Context, asset ocrRuntimeAsset, url string) error {
	path := asset.path("")
	if digest, _, err := hashOCRRuntimeAsset(path, asset.size, nil); err == nil && digest == asset.digest {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed (HTTP %d)", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, asset.size+1))
	if err != nil {
		return err
	}
	if int64(len(data)) != asset.size {
		return errors.New("unexpected download size")
	}
	if asset.model {
		// The pinned opset-14 graph passes onnx.checker at IR 8. RapidOCR-json
		// uses ORT 1.12.1, which rejects its IR 10 header. Change only the
		// ModelProto.ir_version varint in this verified in-memory copy.
		if fmt.Sprintf("%x", sha256.Sum256(data)) != thaiOriginalSHA || data[0] != 8 || data[1] != 10 {
			return errors.New("unexpected Thai model version or checksum")
		}
		data[1] = 8
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != asset.digest {
		return errors.New("Thai OCR checksum mismatch")
	}
	if err := os.MkdirAll(asset.sourceDir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(asset.sourceDir, ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

// Reuse the stock detector, classifier and CPU settings. A missing Thai pack
// must never silently send text from the Chinese recognizer to the translator.
func configureThaiOCR(cmd *exec.Cmd) error {
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	model, keys := thaiAssets(cache)
	profile := stockOCRRuntimeProfile
	profile.files = []ocrRuntimeAsset{profile.files[0], profile.files[1], model, keys}
	applied, err := applyOCRRuntimeProfile(cmd, cache, profile)
	if err != nil || !applied {
		return errors.New("Thai OCR unavailable. Check the bundled RapidOCR-json v0.2.0 path and save settings again to prepare the Thai model")
	}
	cmd.Args = append(cmd.Args, "--rec="+model.name, "--keys="+keys.name)
	return nil
}
