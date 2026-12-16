package main

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
	"snaptrans/internal/ocr"
)

// Check the default portable installation only. The working directory,
// saved custom paths and the optional Thai pack must not mask a broken ZIP.
func bundledOCRStatus(executable string) string {
	engine := filepath.Join(filepath.Dir(executable), "RapidOCR-json_v0.2.0", "RapidOCR-json.exe")
	if info, err := os.Stat(engine); err != nil || !info.Mode().IsRegular() {
		return "missing"
	}
	return ocr.CheckInstallation(engine, "default")
}

func checkInstall(quiet bool) int {
	exe, err := os.Executable()
	status := "missing"
	if err == nil {
		status = bundledOCRStatus(exe)
	}
	code, icon := 0, uint32(windows.MB_ICONINFORMATION)
	message := "随包 OCR 程序和默认中英文模型校验通过。\nThe bundled OCR engine and default Chinese and English models passed verification."
	if status != "verified" {
		code, icon = 1, windows.MB_ICONWARNING
		message = "未找到原版 OCR 程序，或模型文件损坏。请将完整 ZIP 解压到新文件夹后重试。\nThe bundled OCR engine or model files are missing or modified. Extract the complete ZIP into a new folder and try again."
	}
	if !quiet {
		title, _ := windows.UTF16PtrFromString("snapTrans · 安装检查 / Installation check")
		text, _ := windows.UTF16PtrFromString(message)
		_, _ = windows.MessageBox(0, text, title, icon|windows.MB_OK)
	}
	return code
}
