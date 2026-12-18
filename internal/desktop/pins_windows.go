//go:build windows

package desktop

import (
	"errors"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"image"
	"runtime"
	"sync"
	"unsafe"
)

var pinWindows sync.Map
var pinClassOnce sync.Once
var pinClassError error
var pinClassName = mustPinUTF16("snapTrans.PinnedImage")
var pinClassCallback = windows.NewCallback(pinWindowProc)
var pinSlots = make(chan struct{}, 12)
var pinSetAlpha = user32.NewProc("SetLayeredWindowAttributes")
var pinAppendMenu = user32.NewProc("AppendMenuW")
var pinStretchDIBits = windows.NewLazySystemDLL("gdi32.dll").NewProc("StretchDIBits")

const pinUnlockMessage = win.WM_APP + 80

type nativePin struct {
	pixels        []byte
	width, height int
	alpha         int
}

func mustPinUTF16(text string) *uint16 { p, _ := windows.UTF16PtrFromString(text); return p }

func showNativePin(img image.Image, x, y int) error {
	select {
	case pinSlots <- struct{}{}:
	default:
		return errors.New("close a pin first (maximum 12)")
	}
	ready := make(chan error, 1)
	go func() {
		defer func() { <-pinSlots }()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		// Physical virtual-desktop coordinates must not be DPI-virtualized.
		dpi := user32.NewProc("SetThreadDpiAwarenessContext")
		if dpi.Find() == nil {
			previous, _, _ := dpi.Call(^uintptr(3))
			defer dpi.Call(previous)
		}
		pinClassOnce.Do(func() {
			wc := win.WNDCLASSEX{CbSize: uint32(unsafe.Sizeof(win.WNDCLASSEX{})), LpfnWndProc: pinClassCallback, LpszClassName: pinClassName}
			if win.RegisterClassEx(&wc) == 0 {
				pinClassError = errors.New("could not register pin window")
			}
		})
		if pinClassError != nil {
			ready <- pinClassError
			return
		}
		b := img.Bounds()
		p := &nativePin{width: b.Dx(), height: b.Dy(), alpha: 255, pixels: make([]byte, b.Dx()*b.Dy()*4)}
		for yy := 0; yy < p.height; yy++ {
			for xx := 0; xx < p.width; xx++ {
				r, g, b, a := img.At(xx+img.Bounds().Min.X, yy+img.Bounds().Min.Y).RGBA()
				i := (yy*p.width + xx) * 4
				// Composite transparent pixels onto white before native opaque rendering.
				p.pixels[i] = byte((b + 65535 - a) >> 8)
				p.pixels[i+1] = byte((g + 65535 - a) >> 8)
				p.pixels[i+2] = byte((r + 65535 - a) >> 8)
				p.pixels[i+3] = 255
			}
		}
		// Select the screen by the capture origin, even when a large image
		// would initially overlap a neighbouring monitor.
		area := monitorWorkArea(image.Rect(x, y, x+1, y+1))
		initial := fitPinRect(x, y, p.width, p.height, area)
		if initial.Empty() {
			ready <- errors.New("could not locate the pin display")
			return
		}
		hwnd := win.CreateWindowEx(win.WS_EX_TOPMOST|win.WS_EX_TOOLWINDOW|win.WS_EX_LAYERED, pinClassName, mustPinUTF16("snapTrans · 贴钉 / Pin"), win.WS_POPUP, int32(initial.Min.X), int32(initial.Min.Y), int32(initial.Dx()), int32(initial.Dy()), 0, 0, 0, nil)
		if hwnd == 0 {
			ready <- errors.New("could not create pin window")
			return
		}
		pinWindows.Store(hwnd, p)
		pinSetAlpha.Call(uintptr(hwnd), 0, 255, 2)
		setPinBounds(hwnd, initial)
		win.ShowWindow(hwnd, win.SW_SHOWNOACTIVATE)
		ready <- nil
		var msg win.MSG
		for win.GetMessage(&msg, 0, 0, 0) > 0 {
			win.TranslateMessage(&msg)
			win.DispatchMessage(&msg)
		}
	}()
	return <-ready
}
func setPinBounds(hwnd win.HWND, rect image.Rectangle) {
	if rect.Empty() || rect == windowBounds(hwnd) {
		return
	}
	win.SetWindowPos(hwnd, win.HWND_TOPMOST, int32(rect.Min.X), int32(rect.Min.Y), int32(rect.Dx()), int32(rect.Dy()), win.SWP_NOACTIVATE)
	win.InvalidateRect(hwnd, nil, false)
}

func keepPinVisible(hwnd win.HWND, requested image.Rectangle) {
	work := monitorWorkArea(requested)
	setPinBounds(hwnd, fitPinRect(requested.Min.X, requested.Min.Y, requested.Dx(), requested.Dy(), work))
}

func pinWindowProc(hwnd win.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	value, ok := pinWindows.Load(hwnd)
	if !ok {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	p := value.(*nativePin)
	switch msg {
	case win.WM_PAINT:
		var ps win.PAINTSTRUCT
		dc := win.BeginPaint(hwnd, &ps)
		defer win.EndPaint(hwnd, &ps)
		var rect win.RECT
		win.GetClientRect(hwnd, &rect)
		info := win.BITMAPINFO{BmiHeader: win.BITMAPINFOHEADER{BiSize: uint32(unsafe.Sizeof(win.BITMAPINFOHEADER{})), BiWidth: int32(p.width), BiHeight: -int32(p.height), BiPlanes: 1, BiBitCount: 32, BiCompression: win.BI_RGB}}
		pinStretchDIBits.Call(uintptr(dc), 0, 0, uintptr(rect.Right), uintptr(rect.Bottom), 0, 0, uintptr(p.width), uintptr(p.height), uintptr(unsafe.Pointer(&p.pixels[0])), uintptr(unsafe.Pointer(&info)), 0, win.SRCCOPY)
		runtime.KeepAlive(p)
		return 0
	case win.WM_LBUTTONDOWN:
		win.ReleaseCapture()
		return win.SendMessage(hwnd, win.WM_NCLBUTTONDOWN, win.HTCAPTION, 0)
	case win.WM_MOUSEWHEEL:
		delta := int(int16(wParam >> 16))
		if delta == 0 {
			return 0
		}
		if wParam&win.MK_CONTROL != 0 {
			change := 16
			if delta < 0 {
				change = -16
			}
			p.alpha = max(64, min(255, p.alpha+change))
			pinSetAlpha.Call(uintptr(hwnd), 0, uintptr(p.alpha), 2)
		} else {
			bounds := windowBounds(hwnd)
			cursor := image.Pt(int(int16(lParam)), int(int16(lParam>>16)))
			target := bounds
			if cursor.In(bounds) {
				target = image.Rectangle{Min: cursor, Max: cursor.Add(image.Pt(1, 1))}
			}
			setPinBounds(hwnd, pinZoomRect(bounds, monitorWorkArea(target), image.Pt(p.width, p.height), cursor, delta > 0))
		}
		return 0
	case win.WM_RBUTTONUP:
		menu := win.CreatePopupMenu()
		defer win.DestroyMenu(menu)
		labels := []string{"鼠标穿透 / Click-through (设置 → 效率工具)", "恢复原尺寸 / Original size", "关闭贴钉 / Close", "拖动移动 · 滚轮缩放 · Ctrl+滚轮透明度"}
		for i, label := range labels {
			flags := uintptr(0)
			if i == 3 {
				flags = win.MF_GRAYED
			}
			pinAppendMenu.Call(uintptr(menu), flags, uintptr(i+1), uintptr(unsafe.Pointer(mustPinUTF16(label))))
		}
		var point win.POINT
		win.GetCursorPos(&point)
		win.SetForegroundWindow(hwnd)
		choice := win.TrackPopupMenu(menu, win.TPM_RETURNCMD|win.TPM_RIGHTBUTTON, point.X, point.Y, 0, hwnd, nil)
		switch choice {
		case 1:
			win.SetWindowLong(hwnd, win.GWL_EXSTYLE, win.GetWindowLong(hwnd, win.GWL_EXSTYLE)|win.WS_EX_TRANSPARENT)
		case 2:
			r := windowBounds(hwnd)
			setPinBounds(hwnd, fitPinRect(r.Min.X, r.Min.Y, p.width, p.height, monitorWorkArea(r)))
		case 3:
			win.DestroyWindow(hwnd)
		}
		return 0
	case pinUnlockMessage:
		win.SetWindowLong(hwnd, win.GWL_EXSTYLE, win.GetWindowLong(hwnd, win.GWL_EXSTYLE)&^win.WS_EX_TRANSPARENT)
		p.alpha = 255
		pinSetAlpha.Call(uintptr(hwnd), 0, 255, 2)
		keepPinVisible(hwnd, windowBounds(hwnd))
		return 0
	case win.WM_DISPLAYCHANGE:
		keepPinVisible(hwnd, windowBounds(hwnd))
		return 0
	case win.WM_DPICHANGED:
		// MonitorFromWindow can still refer to the old monitor during a move.
		// Select the destination using the suggested rectangle instead.
		if r, ok := readPinSuggestedRect(lParam); ok {
			target := image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
			size := scaledPinSize(image.Pt(p.width, p.height), target.Size())
			keepPinVisible(hwnd, image.Rectangle{Min: target.Min, Max: target.Min.Add(size)})
		}
		return 0
	case win.WM_KEYDOWN:
		if wParam == win.VK_ESCAPE {
			win.DestroyWindow(hwnd)
			return 0
		}
	case win.WM_CLOSE:
		win.DestroyWindow(hwnd)
		return 0
	case win.WM_DESTROY:
		pinWindows.Delete(hwnd)
		win.PostQuitMessage(0)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

// Copy the native callback's borrowed RECT while the message is being handled.
// ReadProcessMemory accepts a native address and rejects unreadable pointers;
// Go must not turn the arbitrary LPARAM integer into a managed pointer.
func readPinSuggestedRect(address uintptr) (win.RECT, bool) {
	var rect win.RECT
	var read uintptr
	if address == 0 {
		return rect, false
	}
	size := unsafe.Sizeof(rect)
	err := windows.ReadProcessMemory(windows.CurrentProcess(), address, (*byte)(unsafe.Pointer(&rect)), size, &read)
	return rect, err == nil && read == size && rect.Right > rect.Left && rect.Bottom > rect.Top
}
func activePinCount() int { return len(pinSlots) }

func closeAllPins() {
	pinWindows.Range(func(key, value any) bool { win.PostMessage(key.(win.HWND), win.WM_CLOSE, 0, 0); return true })
}
func restoreAllPins() {
	pinWindows.Range(func(key, value any) bool { win.PostMessage(key.(win.HWND), pinUnlockMessage, 0, 0); return true })
}
