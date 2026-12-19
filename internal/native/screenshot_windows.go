//go:build windows

package native

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"runtime"
	"unsafe"

	"github.com/simiooo/squirrel_translate/internal/core"
	"github.com/simiooo/squirrel_translate/internal/i18n"
	"golang.org/x/image/draw"
	"golang.org/x/sys/windows"
)

const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79
	srccopy           = 0x00CC0020
	captureblt        = 0x40000000
	biRGB             = 0
	dibRGBColors      = 0
	swpShowWindow     = 0x0040
	hwndTopmost       = ^uintptr(0)
)

var (
	gdi32                  = windows.NewLazySystemDLL("gdi32.dll")
	procGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	procGetDC              = user32.NewProc("GetDC")
	procReleaseDC          = user32.NewProc("ReleaseDC")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procBitBlt             = gdi32.NewProc("BitBlt")
)

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

// VirtualScreen returns the bounding box of all connected monitors in physical
// screen pixels. Origins may be negative when secondary monitors sit left or
// above the primary display.
func VirtualScreen() core.Rect {
	x, _, _ := procGetSystemMetrics.Call(smXVirtualScreen)
	y, _, _ := procGetSystemMetrics.Call(smYVirtualScreen)
	w, _, _ := procGetSystemMetrics.Call(smCXVirtualScreen)
	h, _, _ := procGetSystemMetrics.Call(smCYVirtualScreen)
	return core.Rect{
		X:      int(int32(x)),
		Y:      int(int32(y)),
		Width:  int(int32(w)),
		Height: int(int32(h)),
	}
}

// CaptureVirtualScreen snapshots the full virtual desktop into a Go RGBA image
// and releases every Win32 GDI handle before returning.
func CaptureVirtualScreen() (*image.RGBA, core.Rect, error) {
	bounds := VirtualScreen()
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return nil, core.Rect{}, fmt.Errorf("%s", i18n.T("无法读取屏幕尺寸"))
	}
	hdcScreen, _, err := procGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, core.Rect{}, fmt.Errorf(i18n.T("无法获取屏幕画面：%w"), err)
	}
	defer procReleaseDC.Call(0, hdcScreen)

	hdcMem, _, err := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, core.Rect{}, fmt.Errorf(i18n.T("无法创建截图缓冲区：%w"), err)
	}
	defer procDeleteDC.Call(hdcMem)

	bmi := bitmapInfo{
		Header: bitmapInfoHeader{
			Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			Width:       int32(bounds.Width),
			Height:      -int32(bounds.Height), // Top-down DIB.
			Planes:      1,
			BitCount:    32,
			Compression: biRGB,
		},
	}
	var bits unsafe.Pointer
	hBitmap, _, err := procCreateDIBSection.Call(
		hdcMem,
		uintptr(unsafe.Pointer(&bmi)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if hBitmap == 0 || bits == nil {
		return nil, core.Rect{}, fmt.Errorf(i18n.T("无法分配截图位图：%w"), err)
	}
	defer procDeleteObject.Call(hBitmap)

	oldObj, _, _ := procSelectObject.Call(hdcMem, hBitmap)
	if oldObj == 0 {
		return nil, core.Rect{}, fmt.Errorf("%s", i18n.T("无法绑定截图位图"))
	}
	defer procSelectObject.Call(hdcMem, oldObj)

	ok, _, err := procBitBlt.Call(
		hdcMem,
		0,
		0,
		uintptr(bounds.Width),
		uintptr(bounds.Height),
		hdcScreen,
		uintptr(int32(bounds.X)),
		uintptr(int32(bounds.Y)),
		srccopy|captureblt,
	)
	if ok == 0 {
		return nil, core.Rect{}, fmt.Errorf(i18n.T("截图捕获失败：%w"), err)
	}

	pixelBytes := bounds.Width * bounds.Height * 4
	src := unsafe.Slice((*byte)(bits), pixelBytes)
	img := image.NewRGBA(image.Rect(0, 0, bounds.Width, bounds.Height))
	dst := img.Pix
	for i := 0; i < pixelBytes; i += 4 {
		dst[i] = src[i+2]   // R
		dst[i+1] = src[i+1] // G
		dst[i+2] = src[i]   // B
		dst[i+3] = 255      // Opaque desktop pixel.
	}
	runtime.KeepAlive(hBitmap)
	return img, bounds, nil
}

// PlaceOverlay positions a frameless topmost overlay over the exact physical
// virtual-screen rectangle.
func PlaceOverlay(h uintptr, bounds core.Rect) {
	if h == 0 {
		return
	}
	procPosition.Call(
		h,
		hwndTopmost,
		uintptr(int32(bounds.X)),
		uintptr(int32(bounds.Y)),
		uintptr(bounds.Width),
		uintptr(bounds.Height),
		swpShowWindow,
	)
}

// MapOverlayRegion maps a DIP rectangle from an overlay view of size (viewW,
// viewH) onto the physical screen rectangle represented by screenBounds.
func MapOverlayRegion(x0, y0, x1, y1, viewW, viewH float32, screenBounds core.Rect) core.Rect {
	if viewW <= 0 || viewH <= 0 || screenBounds.Width <= 0 || screenBounds.Height <= 0 {
		return core.Rect{}
	}
	left := max(float32(0), min(x0, x1))
	top := max(float32(0), min(y0, y1))
	right := min(viewW, max(x0, x1))
	bottom := min(viewH, max(y0, y1))
	px0 := int(math.Round(float64(left) / float64(viewW) * float64(screenBounds.Width)))
	py0 := int(math.Round(float64(top) / float64(viewH) * float64(screenBounds.Height)))
	px1 := int(math.Round(float64(right) / float64(viewW) * float64(screenBounds.Width)))
	py1 := int(math.Round(float64(bottom) / float64(viewH) * float64(screenBounds.Height)))
	px0 = max(0, min(px0, screenBounds.Width))
	py0 = max(0, min(py0, screenBounds.Height))
	px1 = max(px0, min(px1, screenBounds.Width))
	py1 = max(py0, min(py1, screenBounds.Height))
	return core.Rect{
		X:      screenBounds.X + px0,
		Y:      screenBounds.Y + py0,
		Width:  px1 - px0,
		Height: py1 - py0,
	}
}

// ExpandedCaptureRegion returns the wider context crop around the selected
// region: the monitor's work area, clamped to screenBounds and always
// containing the selection. Pass the monitor work area the selection sits on;
// an empty monitor falls back to the virtual screen bounds.
func ExpandedCaptureRegion(region, screenBounds, monitorBounds core.Rect) core.Rect {
	if region.Width <= 0 || region.Height <= 0 || screenBounds.Width <= 0 || screenBounds.Height <= 0 {
		return region
	}
	x0, y0 := max(region.X, screenBounds.X), max(region.Y, screenBounds.Y)
	x1 := min(region.X+region.Width, screenBounds.X+screenBounds.Width)
	y1 := min(region.Y+region.Height, screenBounds.Y+screenBounds.Height)
	if x1 <= x0 || y1 <= y0 {
		return region
	}
	context := screenBounds
	if monitorBounds.Width > 0 && monitorBounds.Height > 0 {
		mx0, my0 := max(monitorBounds.X, screenBounds.X), max(monitorBounds.Y, screenBounds.Y)
		mx1 := min(monitorBounds.X+monitorBounds.Width, screenBounds.X+screenBounds.Width)
		my1 := min(monitorBounds.Y+monitorBounds.Height, screenBounds.Y+screenBounds.Height)
		if mx1 > mx0 && my1 > my0 {
			context = core.Rect{X: mx0, Y: my0, Width: mx1 - mx0, Height: my1 - my0}
		}
	}
	left, top := min(context.X, x0), min(context.Y, y0)
	right, bottom := max(context.X+context.Width, x1), max(context.Y+context.Height, y1)
	return core.Rect{
		X:      max(screenBounds.X, left),
		Y:      max(screenBounds.Y, top),
		Width:  min(screenBounds.X+screenBounds.Width, right) - max(screenBounds.X, left),
		Height: min(screenBounds.Y+screenBounds.Height, bottom) - max(screenBounds.Y, top),
	}
}

// CropScreenshotPNG crops region (in physical screen coordinates) from a full
// virtual-desktop capture, optionally downscaling if the longest edge exceeds
// maxEdge, and encodes the result as PNG bytes.
func CropScreenshotPNG(src *image.RGBA, screenBounds, region core.Rect, maxEdge int) ([]byte, core.Rect, error) {
	if src == nil {
		return nil, core.Rect{}, fmt.Errorf("%s", i18n.T("截图图像为空"))
	}
	if region.Width < 0 {
		region.X += region.Width
		region.Width = -region.Width
	}
	if region.Height < 0 {
		region.Y += region.Height
		region.Height = -region.Height
	}
	x0 := max(region.X, screenBounds.X)
	y0 := max(region.Y, screenBounds.Y)
	x1 := min(region.X+region.Width, screenBounds.X+screenBounds.Width)
	y1 := min(region.Y+region.Height, screenBounds.Y+screenBounds.Height)
	w, h := x1-x0, y1-y0
	if w < 8 || h < 8 {
		return nil, core.Rect{}, fmt.Errorf("%s", i18n.T("截图区域过小"))
	}
	clamped := core.Rect{X: x0, Y: y0, Width: w, Height: h}
	relX := x0 - screenBounds.X
	relY := y0 - screenBounds.Y
	srcBounds := src.Bounds()
	cropRect := image.Rect(relX, relY, relX+w, relY+h).Intersect(srcBounds)
	if cropRect.Dx() < 8 || cropRect.Dy() < 8 {
		return nil, core.Rect{}, fmt.Errorf("%s", i18n.T("截图区域超出屏幕范围"))
	}
	cropped := image.NewRGBA(image.Rect(0, 0, cropRect.Dx(), cropRect.Dy()))
	for y := 0; y < cropRect.Dy(); y++ {
		srcStart := src.PixOffset(cropRect.Min.X, cropRect.Min.Y+y)
		dstStart := cropped.PixOffset(0, y)
		copy(cropped.Pix[dstStart:dstStart+cropRect.Dx()*4], src.Pix[srcStart:srcStart+cropRect.Dx()*4])
	}
	var out image.Image = cropped
	if maxEdge > 0 && (cropRect.Dx() > maxEdge || cropRect.Dy() > maxEdge) {
		scale := float64(maxEdge) / float64(max(cropRect.Dx(), cropRect.Dy()))
		nw := max(1, int(math.Round(float64(cropRect.Dx())*scale)))
		nh := max(1, int(math.Round(float64(cropRect.Dy())*scale)))
		scaled := image.NewRGBA(image.Rect(0, 0, nw, nh))
		draw.BiLinear.Scale(scaled, scaled.Bounds(), cropped, cropped.Bounds(), draw.Over, nil)
		out = scaled
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, out); err != nil {
		return nil, core.Rect{}, err
	}
	return buf.Bytes(), clamped, nil
}
