//go:build windows

package capture

// window_windows.go — THE NATIVE CAPTURE WINDOW (spec §10.1): wails v2.17
// is a single-window framework, so the capture window is its OWN native
// window riding the same stack wails itself rides — pure syscalls for the
// Win32 shell (the tray's run_windows.go recipe: RegisterClassExW +
// CreateWindowExW + a message loop on a locked-OS-thread goroutine) and
// github.com/wailsapp/go-webview2's edge.Chromium for the WebView2 host
// (the exact bindings wails' own Windows frontend embeds its controller
// with). The page itself is the router's /__capture const, loaded from
// the F1 LOOPBACK origin — the same token'd wire the gateway pages ride
// (RECON §25.7: "the exact wire the S27/S28 capture window will ride"),
// so every save goes through Lane B like every other page fetch.
//
// THE WINDOW LAWS (§10.1's own wording):
//   - FRAMELESS (WS_POPUP, no caption) and ALWAYS-ON-TOP (WS_EX_TOPMOST),
//     with no taskbar entry (WS_EX_TOOLWINDOW) but a resizable edge
//     (WS_THICKFRAME — the one size the window remembers).
//   - CENTERED on the primary monitor's work area at every open; the
//     POSITION is never persisted ("remembers nothing but its size").
//   - THE FOCUS LAW: the window that was foreground BEFORE the open is
//     captured; on close the capture window hides and
//     SetForegroundWindow(prev) hands focus BACK TO THE PREVIOUS APP.
//   - The pre-creation law: the window + its WebView2 are created HIDDEN
//     at app boot, so the hotkey opens instantly (no environment spin-up
//     on the hotkey path); every open re-navigates the page — a fresh
//     box, nothing carried over.
//
// THREADING: every window/chromium call happens on the window's own
// thread — Open/Stop from other goroutines marshal through the wake
// messages (the hotkeys backend's command-queue law; a WebView2 COM call
// from a foreign thread is an apartment violation).
import (
        "fmt"
        "runtime"
        "sync"
        "sync/atomic"
        "syscall"
        "unsafe"

        "github.com/wailsapp/go-webview2/pkg/edge"
)

var (
        capU32   = syscall.NewLazyDLL("user32.dll")
        capK32   = syscall.NewLazyDLL("kernel32.dll")
        capOle32 = syscall.NewLazyDLL("ole32.dll")

        pCoInitializeEx = capOle32.NewProc("CoInitializeEx")

        pRegisterClassExW    = capU32.NewProc("RegisterClassExW")
        pCreateWindowExW     = capU32.NewProc("CreateWindowExW")
        pDefWindowProcW      = capU32.NewProc("DefWindowProcW")
        pGetMessageW         = capU32.NewProc("GetMessageW")
        pTranslateMessage    = capU32.NewProc("TranslateMessage")
        pDispatchMessageW    = capU32.NewProc("DispatchMessageW")
        pPostQuitMessage     = capU32.NewProc("PostQuitMessage")
        pPostMessageW        = capU32.NewProc("PostMessageW")
        pPostThreadMessageW  = capU32.NewProc("PostThreadMessageW")
        pShowWindow          = capU32.NewProc("ShowWindow")
        pSetForegroundWindow = capU32.NewProc("SetForegroundWindow")
        pGetForegroundWindow = capU32.NewProc("GetForegroundWindow")
        pIsWindow            = capU32.NewProc("IsWindow")
        pIsWindowVisible     = capU32.NewProc("IsWindowVisible")
        pSetWindowPos        = capU32.NewProc("SetWindowPos")
        pGetClientRect       = capU32.NewProc("GetClientRect")
        pSystemParametersW   = capU32.NewProc("SystemParametersInfoW")
        pGetModuleHandleW    = capK32.NewProc("GetModuleHandleW")
        pGetCurrentThreadId  = capK32.NewProc("GetCurrentThreadId")
)

// winuser constants — exactly the ones this file uses.
const (
        wsPopup     = 0x80000000
        wsThickFram = 0x00040000
        wsExTopmost = 0x00000008
        wsExToolWdw = 0x00000080

        wmDestroy      = 0x0002
        wmSize         = 0x0005
        wmClose        = 0x0010
        wmQuit         = 0x0012
        wmOpenCmd      = 0x0400 + 0x1001 // WM_APP+0x1001: the open command wake
        wmExitSizeMove = 0x0232

        swHide = 0
        swShow = 5

        hwndTopmost   = ^uintptr(0)
        swpNoActivate = 0x0010

        spiGetWorkArea = 48

        // COINIT_APARTMENTTHREADED (objbase.h): the WebView2 controller must be
        // created on a thread whose COM apartment is initialized — the loader's
        // environment callback marshals through COM and the runtime refuses the
        // whole creation with "CoInitialize has not been called" otherwise
        // (the live CI catch, RECON §30.5).
        coinitApartmentThreaded = 0x2

        captureClassName = "HibanaCaptureWindow"
)

// capRect is the win32 RECT.
type capRect struct{ Left, Top, Right, Bottom int32 }

// capMsg is the win32 MSG.
type capMsg struct {
        Hwnd    uintptr
        Message uint32
        WParam  uintptr
        LParam  uintptr
        Time    uint32
        Pt      struct{ X, Y int32 }
}

// capWndClassEx is WNDCLASSEXW, field-for-field (the tray's own layout).
type capWndClassEx struct {
        Size       uint32
        Style      uint32
        WndProc    uintptr
        ClsExtra   int32
        WndExtra   int32
        Instance   uintptr
        Icon       uintptr
        Cursor     uintptr
        Background uintptr
        MenuName   *uint16
        ClassName  *uint16
        IconSm     uintptr
}

// capState is the package-level singleton — syscall.NewCallback's receiver
// must stay alive and fixed for the process lifetime (the tray's law).
type capState struct {
        hwnd      uintptr
        chromium  *edge.Chromium
        prevFocus uintptr // THE FOCUS LAW: the foreground window before the open

        mu       sync.Mutex
        pending  []openRequest
        saveSize func(Size)
}

// openRequest is one queued hotkey open (the window thread drains them).
type openRequest struct {
        target Target
        kind   Kind
}

var capShellState capState
var capHwnd atomic.Uintptr
var capThreadID atomic.Uintptr

// winShell is the native capture window (the Shell seam on Windows).
type winShell struct {
        base     string // the loopback token'd base URL (http://127.0.0.1:<port>/<token>)
        dataPath string // the capture WebView2's OWN user data folder
        loadSize func() Size
        saveSize func(Size)

        started  chan struct{}
        stopOnce sync.Once
}

// NewShell builds the native capture window shell. base must be the F1
// loopback base URL; dataPath is the capture WebView2's own user data
// folder (never shared with the main window's environment — two WebView2
// environments in one process each own their profile); loadSize/saveSize
// carry the one remembered fact (the size) — nil falls to the default.
func NewShell(base string, dataPath string, loadSize func() Size, saveSize func(Size)) Shell {
        if loadSize == nil {
                d := DefaultSize()
                loadSize = func() Size { return d }
        }
        if saveSize == nil {
                saveSize = func(Size) {}
        }
        return &winShell{base: base, dataPath: dataPath, loadSize: loadSize, saveSize: saveSize, started: make(chan struct{})}
}

// wndProc is the capture window's message handler.
func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
        switch msg {
        case wmOpenCmd:
                drainOpens(hwnd)
                return 0
        case wmClose:
                // THE CLOSE LAW: hide, then hand focus BACK to the previous app.
                _, _, _ = pShowWindow.Call(hwnd, swHide)
                if prev := capShellState.prevFocus; prev != 0 && prev != hwnd {
                        if ok, _, _ := pIsWindow.Call(prev); ok != 0 {
                                _, _, _ = pSetForegroundWindow.Call(prev)
                        }
                }
                return 0
        case wmSize:
                if capShellState.chromium != nil {
                        capShellState.chromium.Resize()
                }
                return 0
        case wmExitSizeMove:
                // The resize drag ended: persist the client size (the one fact).
                sz := windowClientSize(hwnd)
                if capShellState.saveSize != nil {
                        go capShellState.saveSize(ClampSize(sz))
                }
                return 0
        case wmDestroy:
                pPostQuitMessage.Call(0)
                return 0
        }
        r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
        return r
}

// drainOpens shows + focuses + navigates the window for the LATEST queued
// request (rapid double-presses collapse — one window, the last target).
func drainOpens(hwnd uintptr) {
        capShellState.mu.Lock()
        reqs := capShellState.pending
        capShellState.pending = nil
        capShellState.mu.Unlock()
        if len(reqs) == 0 {
                return
        }
        req := reqs[len(reqs)-1]

        // THE FOCUS LAW, part 1: capture the previous app BEFORE showing ours.
        prev, _, _ := pGetForegroundWindow.Call()
        capShellState.prevFocus = prev

        // CENTERED on the primary work area at the current size — the
        // position is never persisted; re-assert topmost while placing.
        sz := clampToWorkArea(windowClientSize(hwnd))
        x, y := centerInWorkArea(sz)
        _, _, _ = pSetWindowPos.Call(hwnd, hwndTopmost,
                uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(sz.W)), uintptr(int32(sz.H)), swpNoActivate)

        // A fresh box every open: the page re-navigates (nothing carried over).
        if capShellState.chromium != nil {
                capShellState.chromium.Navigate(capBase + PageURL(req.target, req.kind))
        }
        _, _, _ = pShowWindow.Call(hwnd, swShow)
        _, _, _ = pSetForegroundWindow.Call(hwnd)
}

// capBase is the loopback base URL for the navigate (set by Run before the
// pump starts; read on the window thread only).
var capBase string

// Run creates the hidden window + its WebView2 and pumps until Stop.
// Blocks; call in a goroutine (the tray's own law).
func (s *winShell) Run() error {
        runtime.LockOSThread()
        defer runtime.UnlockOSThread()

        // THE COM LAW (the live CI catch): the WebView2 environment creation
        // requires an initialized COM apartment on the creating thread. Without
        // this call the runtime refuses the creation ("CoInitialize has not
        // been called") and the half-created COM bridge poisoned the SECOND
        // boot of the update-path round — the main window's own environment
        // then never completed. COINIT_APARTMENTTHREADED is the documented
        // requirement for the thread that hosts the controller; S_FALSE (the
        // apartment already exists) and RPC_E_CHANGED_MODE are both tolerated.
        if hr, _, _ := pCoInitializeEx.Call(0, coinitApartmentThreaded); hr != 0 && hr != 1 {
                return fmt.Errorf("capture: CoInitializeEx: hr=0x%x", hr)
        }

        sz := ClampSize(s.loadSize())
        capBase = s.base
        capShellState.mu.Lock()
        capShellState.saveSize = s.saveSize
        capShellState.mu.Unlock()

        hInst, _, _ := pGetModuleHandleW.Call(0)
        className, _ := syscall.UTF16PtrFromString(captureClassName)
        title, _ := syscall.UTF16PtrFromString("Hibana — capture")
        cls := capWndClassEx{
                Size:      uint32(unsafe.Sizeof(capWndClassEx{})),
                WndProc:   syscall.NewCallback(wndProc),
                Instance:  hInst,
                ClassName: className,
                Style:     0x0002 | 0x0001, // CS_HREDRAW|CS_VREDRAW
        }
        _, _, _ = pRegisterClassExW.Call(uintptr(unsafe.Pointer(&cls)))

        // The window starts HIDDEN (the pre-creation law: the hotkey path must
        // never pay the environment spin-up).
        hwnd, _, createErr := pCreateWindowExW.Call(
                wsExTopmost|wsExToolWdw,
                uintptr(unsafe.Pointer(className)),
                uintptr(unsafe.Pointer(title)),
                wsPopup|wsThickFram,
                uintptr(int32(0)), uintptr(int32(0)), uintptr(int32(sz.W)), uintptr(int32(sz.H)),
                0, 0, hInst, 0)
        if hwnd == 0 {
                return fmt.Errorf("capture: CreateWindowExW: %v", createErr)
        }
        capShellState.hwnd = hwnd
        capHwnd.Store(hwnd)
        tid, _, _ := pGetCurrentThreadId.Call()
        capThreadID.Store(tid)
        close(s.started)

        // The WebView2 host: the wails window stack's own bindings, with the
        // capture window's OWN user data folder.
        ch := edge.NewChromium()
        ch.DataPath = s.dataPath
        ch.MessageCallback = func(message string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
                if message == CloseMessage {
                        _, _, _ = pPostMessageW.Call(hwnd, wmClose, 0, 0)
                }
        }
        if !ch.Embed(hwnd) {
                return fmt.Errorf("capture: the WebView2 controller never initialized (data path %s)", s.dataPath)
        }
        capShellState.chromium = ch
        ch.Resize()

        defer func() {
                capHwnd.Store(0)
                capThreadID.Store(0)
                capShellState.mu.Lock()
                defer capShellState.mu.Unlock()
                capShellState.hwnd = 0
                capShellState.chromium = nil
                capShellState.prevFocus = 0
                capShellState.pending = nil
        }()

        for {
                var m capMsg
                r, _, err := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
                if r == 0 {
                        return nil // WM_QUIT
                }
                if r == ^uintptr(0) {
                        return fmt.Errorf("capture: GetMessage failed: %v", err)
                }
                _, _, _ = pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
                _, _, _ = pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
        }
}

// Open shows the capture window on a target (any goroutine — the request
// is marshalled to the window thread through the wake message).
func (s *winShell) Open(t Target, k Kind) {
        <-s.started
        capShellState.mu.Lock()
        capShellState.pending = append(capShellState.pending, openRequest{target: t, kind: k})
        capShellState.mu.Unlock()
        if hwnd := capHwnd.Load(); hwnd != 0 {
                _, _, _ = pPostMessageW.Call(hwnd, wmOpenCmd, 0, 0)
        }
}

// Stop ends the window thread (any goroutine; idempotent). WM_QUIT is a
// thread message — PostThreadMessageW is the only correct carrier.
func (s *winShell) Stop() {
        s.stopOnce.Do(func() {
                if tid := capThreadID.Load(); tid != 0 {
                        _, _, _ = pPostThreadMessageW.Call(tid, wmQuit, 0, 0)
                }
        })
}

// IsOpen reports whether the capture window exists AND is visible — the
// S28 Windows smoke's native fact (the hotkey round must show the window;
// the page's own beacon proves the WebView inside it ran). A hidden or
// stopped window answers false.
func IsOpen() bool {
        hwnd := capHwnd.Load()
        if hwnd == 0 {
                return false
        }
        if ok, _, _ := pIsWindow.Call(hwnd); ok == 0 {
                return false
        }
        v, _, _ := pIsWindowVisible.Call(hwnd)
        return v != 0
}

// ------------------------------------------------------------ the helpers

// windowClientSize reads the window's current client size.
func windowClientSize(hwnd uintptr) Size {
        var r capRect
        if hwnd == 0 {
                return DefaultSize()
        }
        if ok, _, _ := pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
                return DefaultSize()
        }
        return Size{W: int(r.Right - r.Left), H: int(r.Bottom - r.Top)}
}

// workArea reads the primary monitor's work area.
func workArea() capRect {
        var r capRect
        _, _, _ = pSystemParametersW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0)
        return r
}

// clampToWorkArea caps a size inside the primary work area (a remembered
// size bigger than the screen springs back — the display changed case).
func clampToWorkArea(s Size) Size {
        wa := workArea()
        maxW, maxH := int(wa.Right-wa.Left), int(wa.Bottom-wa.Top)
        if s.W > maxW {
                s.W = maxW
        }
        if s.H > maxH {
                s.H = maxH
        }
        return ClampSize(s)
}

// centerInWorkArea answers the top-left point that centers sz.
func centerInWorkArea(sz Size) (int, int) {
        wa := workArea()
        x := int(wa.Left) + (int(wa.Right-wa.Left)-sz.W)/2
        y := int(wa.Top) + (int(wa.Bottom-wa.Top)-sz.H)/2
        if x < int(wa.Left) {
                x = int(wa.Left)
        }
        if y < int(wa.Top) {
                y = int(wa.Top)
        }
        return x, y
}
