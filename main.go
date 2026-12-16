package main

import (
	"embed"
	"errors"
	"log"
	"os"

	"snaptrans/internal/config"
	"snaptrans/internal/desktop"
	"snaptrans/internal/singleinstance"

	"github.com/wailsapp/wails/v2"
	"golang.org/x/sys/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var trayIcon []byte

const instanceMutexName = "snapTrans.single-instance"

func main() {
	// Wails binding generation only reflects methods; it does not run the app.
	var store *config.Store
	if !generatingBindings {
		// Check a newly extracted bundle independently of any running version.
		if len(os.Args) > 1 && os.Args[1] == "--check-install" {
			os.Exit(checkInstall(len(os.Args) > 2 && os.Args[2] == "--quiet"))
		}
		instance, err := singleinstance.Acquire(instanceMutexName)
		if err != nil {
			if errors.Is(err, singleinstance.ErrAlreadyRunning) {
				showAlreadyRunningMessage()
				return
			}
			log.Fatal(err)
		}
		defer instance.Release()
		store, err = config.NewStore("snapTrans")
		if err != nil {
			log.Fatal(err)
		}
	}

	app := desktop.NewApp(trayIcon)

	runErr := wails.Run(desktop.NewOptions(app, assets, store))
	if runErr != nil {
		log.Fatal(runErr)
	}
}

func showAlreadyRunningMessage() {
	caption, _ := windows.UTF16PtrFromString("snapTrans")
	text, _ := windows.UTF16PtrFromString("snapTrans 已在运行。升级时请先从系统托盘退出旧版，再打开新版本。\n\nsnapTrans is running. To upgrade, quit the old version from the system tray and open the new copy.")
	ret, _ := windows.MessageBox(0, text, caption, windows.MB_OK|windows.MB_ICONINFORMATION)
	_ = ret
}
