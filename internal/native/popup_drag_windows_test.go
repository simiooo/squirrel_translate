//go:build windows

package native

import (
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/simiooo/squirrel_translate/internal/core"
	"golang.org/x/sys/windows"
)

func TestPopupDragMovesRealWin32WindowAndCleansUp(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	createWindowEx := user32.NewProc("CreateWindowExW")
	destroyWindow := user32.NewProc("DestroyWindow")
	sendMessage := user32.NewProc("SendMessageW")
	staticClass, _ := windows.UTF16PtrFromString("STATIC")
	emptyTitle, _ := windows.UTF16PtrFromString("")

	const (
		wsPopup   = 0x80000000
		wsChild   = 0x40000000
		wsVisible = 0x10000000
	)
	root, _, err := createWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(staticClass)),
		uintptr(unsafe.Pointer(emptyTitle)),
		wsPopup,
		100, 120, 320, 220,
		0, 0, 0, 0,
	)
	if root == 0 {
		t.Fatalf("CreateWindowExW root failed: %v", err)
	}
	defer destroyWindow.Call(root)

	child, _, err := createWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(staticClass)),
		uintptr(unsafe.Pointer(emptyTitle)),
		wsChild|wsVisible,
		0, 0, 320, 220,
		root, 0, 0, 0,
	)
	if child == 0 {
		t.Fatalf("CreateWindowExW child failed: %v", err)
	}

	var dragEvents []bool
	var savedBounds core.Rect
	ConfigurePopupDrag(root, PopupDragOptions{
		AllowDrag: func(dipX, dipY float32) bool { return true },
		Resizable: true,
		OnDragState: func(dragging bool) {
			dragEvents = append(dragEvents, dragging)
		},
		OnBoundsChanged: func(r core.Rect) {
			savedBounds = r
		},
	})

	v, ok := popupDrags.Load(child)
	if !ok {
		t.Fatal("ConfigurePopupDrag did not attach subclass to child surface HWND")
	}
	ctrl := v.(*popupDragController)

	// Simulate an active long-press drag directly through the real Win32
	// subclass window proc to verify direct SetWindowPos movement without
	// depending on physical cursor buttons in headless CI.
	ctrl.state.OnDown(40, 40, time.Now().Add(-time.Second), true)
	if !ctrl.state.OnTimer(time.Now(), 40, 40, true) {
		t.Fatal("state did not enter DragActive")
	}
	sx, sy := Cursor()
	ctrl.dragHwnd = child
	ctrl.dragStartCursorX = sx - 45
	ctrl.dragStartCursorY = sy - 30
	ctrl.dragStartWinX = 100
	ctrl.dragStartWinY = 120
	if ctrl.opts.OnDragState != nil {
		ctrl.opts.OnDragState(true)
	}

	// Send real WM_MOUSEMOVE with MK_LBUTTON through the Win32 subclass!
	sendMessage.Call(child, wmMouseMove, mkLButton, 0)

	// Finish drag via WM_LBUTTONUP delivered through the real Win32 subclass.
	sendMessage.Call(child, wmLButtonUp, 0, 0)

	got, ok := WindowBounds(root)
	if !ok {
		t.Fatal("WindowBounds failed")
	}
	if got.X != 145 || got.Y != 150 {
		t.Fatalf("expected window moved to (145,150), got (%d,%d)", got.X, got.Y)
	}
	if savedBounds != got {
		t.Fatalf("OnBoundsChanged got %+v, want %+v", savedBounds, got)
	}
	if len(dragEvents) != 2 || !dragEvents[0] || dragEvents[1] {
		t.Fatalf("unexpected drag state transitions: %v", dragEvents)
	}

	// Verify cleanup on destroy removes both root and child from popupDrags.
	destroyWindow.Call(root)
	if _, exists := popupDrags.Load(root); exists {
		t.Fatal("root HWND leaked in popupDrags after destroy")
	}
	if _, exists := popupDrags.Load(child); exists {
		t.Fatal("child HWND leaked in popupDrags after destroy")
	}
}

func TestColorRefEncodesWin32BGR(t *testing.T) {
	if got := colorRef(0x31, 0x5E, 0xCA); got != 0x00CA5E31 {
		t.Fatalf("colorRef = 0x%08x, want 0x00ca5e31", got)
	}
}
