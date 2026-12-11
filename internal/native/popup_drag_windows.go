//go:build windows

package native

import (
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/simiooo/squirrel_translate/internal/core"
)

const (
	popupDragSubclassID = 2
	popupDragTimerID    = 0x5172

	wmKillFocus     = 0x0008
	wmCancelMode    = 0x001F
	wmSetCursor     = 0x0020
	wmNCDestroy     = 0x0082
	wmNCHitTest     = 0x0084
	wmKeyDown       = 0x0100
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmCaptureChange = 0x0215
	wmExitSizeMove  = 0x0232

	mkLButton      = 0x0001
	mkShift        = 0x0004
	vkLButton      = 0x01
	vkRButton      = 0x02
	vkEscape       = 0x1B
	smSwapButton   = 23
	idcSizeAll     = 32646
	swpNoSize      = 0x0001
	swpNoZOrder    = 0x0004
	swpNoActivate  = 0x0010

	// DefaultLongPressHold balances quick drag-to-select against intentional
	// press-and-hold window repositioning anywhere on the frameless card.
	DefaultLongPressHold = 240 * time.Millisecond
	DefaultLongPressSlop = 5
)

var (
	procSetTimer       = user32.NewProc("SetTimer")
	procKillTimer      = user32.NewProc("KillTimer")
	procSetCapture     = user32.NewProc("SetCapture")
	procGetCapture     = user32.NewProc("GetCapture")
	procReleaseCapture = user32.NewProc("ReleaseCapture")
	procScreenToClient = user32.NewProc("ScreenToClient")
	procLoadCursorW    = user32.NewProc("LoadCursorW")
	procSetCursor      = user32.NewProc("SetCursor")
	procGetKeyState    = user32.NewProc("GetKeyState")
	procGetDpiForWin   = user32.NewProc("GetDpiForWindow")
	procEnumChild      = user32.NewProc("EnumChildWindows")

	popupDragCallback uintptr
	popupDrags        sync.Map // hwnd (root or child) -> *popupDragController

	popupDragChildCallback = syscall.NewCallback(func(child, root uintptr) uintptr {
		if v, ok := popupDrags.Load(root); ok {
			ctrl := v.(*popupDragController)
			ctrl.attachChild(child)
		}
		return 1
	})
)

func init() {
	popupDragCallback = syscall.NewCallback(popupDragProc)
}

// DragPhase describes the disambiguation state between immediate drag-to-select
// text and press-and-hold window dragging.
type DragPhase uint8

const (
	DragIdle DragPhase = iota
	DragBlocked
	DragPending
	DragSelecting
	DragActive
)

// LongPressDragState resolves the gesture conflict between selecting text and
// dragging a frameless window by long-pressing anywhere on its surface.
//
// Rules:
//  1. Pressing inside an interactive control (hover buttons, scrollbar, etc.)
//     enters DragBlocked so clicks and drags belong strictly to that control.
//  2. Pressing elsewhere enters DragPending.
//  3. Moving beyond SlopPx before HoldDuration elapses transitions permanently
//     to DragSelecting so native text selection proceeds uninterrupted.
//  4. Holding within SlopPx until HoldDuration elapses transitions to
//     DragActive and starts native window movement.
type LongPressDragState struct {
	HoldDuration time.Duration
	SlopPx       int

	phase        DragPhase
	downX, downY int
	downAt       time.Time
}

func (s *LongPressDragState) Phase() DragPhase { return s.phase }

func (s *LongPressDragState) OnDown(x, y int, now time.Time, allowDrag bool) DragPhase {
	if !allowDrag {
		s.phase = DragBlocked
		return s.phase
	}
	s.phase = DragPending
	s.downX, s.downY = x, y
	s.downAt = now
	return s.phase
}

func (s *LongPressDragState) OnMove(x, y int) (phase DragPhase, cancelTimer bool) {
	if s.phase != DragPending {
		return s.phase, false
	}
	slop := max(1, s.SlopPx)
	dx, dy := x-s.downX, y-s.downY
	if dx*dx+dy*dy > slop*slop {
		s.phase = DragSelecting
		return s.phase, true
	}
	return s.phase, false
}

func (s *LongPressDragState) OnTimer(now time.Time, curX, curY int, buttonDown bool) bool {
	if s.phase != DragPending {
		return false
	}
	if !buttonDown {
		s.phase = DragIdle
		return false
	}
	hold := s.HoldDuration
	if hold <= 0 {
		hold = DefaultLongPressHold
	}
	// Windows SetTimer can fire slightly early under timer coalescing.
	if now.Sub(s.downAt)+20*time.Millisecond < hold {
		return false
	}
	slop := max(1, s.SlopPx)
	dx, dy := curX-s.downX, curY-s.downY
	if dx*dx+dy*dy > slop*slop {
		s.phase = DragSelecting
		return false
	}
	s.phase = DragActive
	return true
}

func (s *LongPressDragState) OnUp() (cancelTimer bool) {
	wasPending := s.phase == DragPending
	s.phase = DragIdle
	return wasPending
}

func (s *LongPressDragState) Reset() (cancelTimer bool) {
	wasPending := s.phase == DragPending
	s.phase = DragIdle
	return wasPending
}

// PopupDragOptions configures frameless popup long-press dragging and edge
// resizing. Callbacks run on the Windows UI thread.
type PopupDragOptions struct {
	AllowDrag       func(dipX, dipY float32) bool
	OnDragState     func(dragging bool)
	OnBoundsChanged func(bounds core.Rect)
	Resizable       bool
}

type popupDragController struct {
	mu               sync.Mutex
	root             uintptr
	children         []uintptr
	opts             PopupDragOptions
	state            LongPressDragState
	downLParam       uintptr
	timerHwnd        uintptr
	dragHwnd         uintptr
	dragStartCursorX int
	dragStartCursorY int
	dragStartWinX    int
	dragStartWinY    int
	dragMoved        bool
	synthesizing     bool
	detached         bool
}

// ConfigurePopupDrag installs a single shared Win32 subclass on root and its
// surface children to resolve long-press dragging vs text selection without
// allocating per-window syscall callbacks. All hooks and map entries are
// removed automatically on WM_NCDESTROY or explicitly via DetachPopupDrag.
func ConfigurePopupDrag(root uintptr, opts PopupDragOptions) {
	if root == 0 {
		return
	}
	DetachPopupDrag(root)
	RoundCorners(root)
	ctrl := &popupDragController{
		root: root,
		opts: opts,
		state: LongPressDragState{
			HoldDuration: DefaultLongPressHold,
			SlopPx:       DefaultLongPressSlop,
		},
	}
	popupDrags.Store(root, ctrl)
	setFrameSubclass.Call(root, popupDragCallback, popupDragSubclassID, root)
	procEnumChild.Call(root, popupDragChildCallback, root)
}

func (c *popupDragController) attachChild(child uintptr) {
	c.mu.Lock()
	if c.detached {
		c.mu.Unlock()
		return
	}
	c.children = append(c.children, child)
	c.mu.Unlock()
	popupDrags.Store(child, c)
	setFrameSubclass.Call(child, popupDragCallback, popupDragSubclassID, c.root)
}

// DetachPopupDrag eagerly cancels any pending hold timer, removes all window
// subclasses, and drops Go closure references so destroyed popups cannot leak.
func DetachPopupDrag(root uintptr) {
	if root == 0 {
		return
	}
	v, ok := popupDrags.Load(root)
	if !ok {
		return
	}
	ctrl := v.(*popupDragController)
	ctrl.detachAll()
}

func (c *popupDragController) detachAll() {
	c.mu.Lock()
	if c.detached {
		c.mu.Unlock()
		return
	}
	c.detached = true
	root := c.root
	children := append([]uintptr(nil), c.children...)
	c.children = nil
	timerHwnd := c.timerHwnd
	c.timerHwnd = 0
	dragHwnd := c.dragHwnd
	c.dragHwnd = 0
	c.opts = PopupDragOptions{}
	c.state.Reset()
	c.mu.Unlock()

	if timerHwnd != 0 {
		procKillTimer.Call(timerHwnd, popupDragTimerID)
	}
	if dragHwnd != 0 {
		if capHwnd, _, _ := procGetCapture.Call(); capHwnd == dragHwnd {
			procReleaseCapture.Call()
		}
	}
	for _, ch := range children {
		popupDrags.Delete(ch)
		removeFrameSubclass.Call(ch, popupDragCallback, popupDragSubclassID)
	}
	popupDrags.Delete(root)
	removeFrameSubclass.Call(root, popupDragCallback, popupDragSubclassID)
}

func (c *popupDragController) killTimer() {
	if c.timerHwnd != 0 {
		procKillTimer.Call(c.timerHwnd, popupDragTimerID)
		c.timerHwnd = 0
	}
}

func (c *popupDragController) windowScale() float32 {
	dpi, _, _ := procGetDpiForWin.Call(c.root)
	if dpi == 0 {
		dpi = 96
	}
	return float32(dpi) / 96.0
}

func primaryMouseDown() bool {
	if r, _, _ := procGetKeyState.Call(vkLButton); uint16(r)&0x8000 != 0 {
		return true
	}
	swapped, _, _ := procGetSystemMetrics.Call(smSwapButton)
	if swapped != 0 {
		return KeyDown(vkRButton)
	}
	return KeyDown(vkLButton)
}

func (c *popupDragController) endActiveDrag(h uintptr, restoreOrigin bool) {
	if c.state.Phase() != DragActive {
		return
	}
	moved := c.dragMoved
	origX, origY := c.dragStartWinX, c.dragStartWinY
	c.state.Reset()
	c.dragHwnd = 0
	c.dragMoved = false

	if restoreOrigin && moved {
		procPosition.Call(c.root, 0, uintptr(int32(origX)), uintptr(int32(origY)), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
		moved = false
	}
	if capHwnd, _, _ := procGetCapture.Call(); capHwnd == h {
		c.synthesizing = true
		procReleaseCapture.Call()
		c.synthesizing = false
	}
	c.mu.Lock()
	detached := c.detached
	onDrag := c.opts.OnDragState
	onBounds := c.opts.OnBoundsChanged
	c.mu.Unlock()
	if !detached && onDrag != nil {
		onDrag(false)
	}
	if !detached && moved && onBounds != nil {
		if r, ok := WindowBounds(c.root); ok {
			onBounds(r)
		}
	}
}

func popupDragProc(h uintptr, msg uint32, wp, lp, id, root uintptr) uintptr {
	v, ok := popupDrags.Load(h)
	if !ok {
		if msg == wmNCDestroy {
			removeFrameSubclass.Call(h, popupDragCallback, id)
		}
		res, _, _ := defaultFrameSubclass.Call(h, uintptr(msg), wp, lp)
		return res
	}
	ctrl := v.(*popupDragController)

	switch msg {
	case wmNCDestroy:
		ctrl.detachAll()
		res, _, _ := defaultFrameSubclass.Call(h, uintptr(msg), wp, lp)
		return res

	case wmExitSizeMove:
		if h == root {
			ctrl.mu.Lock()
			onBounds := ctrl.opts.OnBoundsChanged
			detached := ctrl.detached
			ctrl.mu.Unlock()
			if !detached && onBounds != nil {
				if r, ok := WindowBounds(root); ok {
					onBounds(r)
				}
			}
		}

	case wmNCHitTest:
		if ctrl.opts.Resizable && ctrl.state.Phase() != DragActive {
			var r rect
			procRect.Call(root, uintptr(unsafe.Pointer(&r)))
			scale := ctrl.windowScale()
			x, y := int(int16(lp&0xffff)), int(int16((lp>>16)&0xffff))
			hit := frameEdge(x-int(r.Left), y-int(r.Top), int(r.Right-r.Left), int(r.Bottom-r.Top), max(1, int(8*scale)))
			if hit != 0 {
				if h != root {
					return ^uintptr(0) // HTTRANSPARENT to parent for border resize.
				}
				return uintptr(hit)
			}
		}

	case wmSetCursor:
		if ctrl.state.Phase() == DragActive {
			if cursor, _, _ := procLoadCursorW.Call(0, idcSizeAll); cursor != 0 {
				procSetCursor.Call(cursor)
			}
			return 1
		}

	case wmLButtonDown:
		if h != root {
			ctrl.killTimer()
			scale := ctrl.windowScale()
			ctrl.state.SlopPx = max(4, int(float32(DefaultLongPressSlop)*scale+0.5))
			px, py := int(int16(lp&0xffff)), int(int16((lp>>16)&0xffff))
			allow := wp&mkShift == 0
			if allow && ctrl.opts.AllowDrag != nil {
				allow = ctrl.opts.AllowDrag(float32(px)/scale, float32(py)/scale)
			}
			if ctrl.state.OnDown(px, py, time.Now(), allow) == DragPending {
				ctrl.downLParam = lp
				ctrl.timerHwnd = h
				procSetTimer.Call(h, popupDragTimerID, uintptr(ctrl.state.HoldDuration.Milliseconds()), 0)
			}
		}

	case wmLButtonDblClk:
		if h != root {
			ctrl.killTimer()
			ctrl.state.OnDown(0, 0, time.Now(), false)
		}

	case wmMouseMove:
		if h != root && !ctrl.synthesizing {
			if ctrl.state.Phase() == DragActive {
				if wp&mkLButton == 0 && !primaryMouseDown() {
					ctrl.endActiveDrag(h, false)
					return 0
				}
				sx, sy := Cursor()
				nx := ctrl.dragStartWinX + (sx - ctrl.dragStartCursorX)
				ny := ctrl.dragStartWinY + (sy - ctrl.dragStartCursorY)
				if nx != ctrl.dragStartWinX || ny != ctrl.dragStartWinY {
					ctrl.dragMoved = true
				}
				procPosition.Call(ctrl.root, 0, uintptr(int32(nx)), uintptr(int32(ny)), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
				return 0
			}
			px, py := int(int16(lp&0xffff)), int(int16((lp>>16)&0xffff))
			if _, cancel := ctrl.state.OnMove(px, py); cancel {
				ctrl.killTimer()
			}
		}

	case wmLButtonUp:
		if h != root && !ctrl.synthesizing {
			if ctrl.state.Phase() == DragActive {
				ctrl.endActiveDrag(h, false)
				return 0
			}
			if ctrl.state.OnUp() {
				ctrl.killTimer()
			}
		}

	case wmKeyDown:
		if h != root && wp == vkEscape && ctrl.state.Phase() == DragActive {
			ctrl.endActiveDrag(h, true)
			return 0
		}

	case wmCaptureChange, wmCancelMode, wmKillFocus:
		if h != root && !ctrl.synthesizing {
			if ctrl.state.Phase() == DragActive {
				if msg != wmCaptureChange || lp != h {
					ctrl.endActiveDrag(h, false)
				}
			} else if ctrl.state.Reset() {
				ctrl.killTimer()
			}
		}

	case wmTimer:
		if h != root && wp == popupDragTimerID {
			ctrl.killTimer()
			sx, sy := Cursor()
			pt := point{X: int32(sx), Y: int32(sy)}
			procScreenToClient.Call(h, uintptr(unsafe.Pointer(&pt)))
			if ctrl.state.OnTimer(time.Now(), int(pt.X), int(pt.Y), primaryMouseDown()) {
				// End MyGo's nascent zero-length press cleanly so text selection
				// stops tracking before direct window movement takes capture.
				ctrl.synthesizing = true
				defaultFrameSubclass.Call(h, wmLButtonUp, 0, ctrl.downLParam)
				procSetCapture.Call(h)
				ctrl.synthesizing = false

				var wr rect
				procRect.Call(ctrl.root, uintptr(unsafe.Pointer(&wr)))
				ctrl.dragHwnd = h
				ctrl.dragStartCursorX, ctrl.dragStartCursorY = sx, sy
				ctrl.dragStartWinX, ctrl.dragStartWinY = int(wr.Left), int(wr.Top)
				ctrl.dragMoved = false

				if cursor, _, _ := procLoadCursorW.Call(0, idcSizeAll); cursor != 0 {
					procSetCursor.Call(cursor)
				}
				ctrl.mu.Lock()
				detached := ctrl.detached
				onDrag := ctrl.opts.OnDragState
				ctrl.mu.Unlock()
				if !detached && onDrag != nil {
					onDrag(true)
				}
			}
			return 0
		}
	}

	res, _, _ := defaultFrameSubclass.Call(h, uintptr(msg), wp, lp)
	return res
}
