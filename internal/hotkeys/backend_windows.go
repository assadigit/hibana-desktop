//go:build windows

package hotkeys

// backend_windows.go — the RegisterHotKey seam (the winshell/tray
// discipline: this file only translates; every mapping decision lives in
// hotkeys.go with tests). Pure syscalls over user32, no cgo, no hooks —
// the OS itself posts WM_HOTKEY to the registering thread; nothing here
// ever reads keystrokes.
//
// THE THREAD LAW: WM_HOTKEY arrives on the message queue of the THREAD
// that called RegisterHotKey (RegisterHotKey(hWnd=NULL) semantics). The
// backend therefore owns ONE dedicated loop thread (a goroutine locked
// to its OS thread, the tray's own recipe): Run pumps, Register and
// Unregister queue a command and wake the loop with a private window
// message (PostThreadMessageW), and the loop executes them ON the right
// thread and acks the caller. Registering from any other thread would
// leave the hotkey messages unpumped forever — the class of bug the ack
// channel makes impossible.
//
// Run's goroutine also FIRES the dispatch off-thread (go dispatch(...)):
// the app's handler (opening the capture window) must never block the
// message pump.
import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	u32                 = syscall.NewLazyDLL("user32.dll")
	k32                 = syscall.NewLazyDLL("kernel32.dll")
	pRegisterHotKey     = u32.NewProc("RegisterHotKey")
	pUnregisterHotKey   = u32.NewProc("UnregisterHotKey")
	pGetMessageW        = u32.NewProc("GetMessageW")
	pPostThreadMessageW = u32.NewProc("PostThreadMessageW")
	pTranslateMessage   = u32.NewProc("TranslateMessage")
	pDispatchMessageW   = u32.NewProc("DispatchMessageW")
	pGetCurrentThreadId = k32.NewProc("GetCurrentThreadId")
	pkeybdEvent         = u32.NewProc("keybd_event")
)

// winuser constants — exactly the ones this file uses.
const (
	wmQuit    = 0x0012
	wmHotKey  = 0x0312
	wmUserCmd = 0x0400 + 0x1000 // WM_APP+0x1000: the loop's private wake word

	// ERROR_HOTKEY_ALREADY_REGISTERED (winerror.h) — the never-silent
	// law's conflict class: another app owns the combo.
	errHotkeyAlreadyRegistered = 1409

	keyeventfKeyUp = 0x0002
)

// winMsg — the win32 MSG (GetMessage's out-buffer; the tray's own layout).
type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

// command is one queued registration change, acked by the loop.
type command struct {
	id     int
	mods   uint32
	vk     uint32
	remove bool
	ack    chan error
}

// WinBackend is the RegisterHotKey-backed Backend on Windows (the Backend
// INTERFACE stays in hotkeys.go — this is its Windows implementation). Build it, call
// SetDispatch (the Manager does), then Run in its own goroutine; Register
// and Unregister are safe from any goroutine (they queue + wait for the
// loop). Stop ends the loop and unregisters everything the loop still
// holds (the OS drops thread-registered hotkeys with the thread anyway).
type WinBackend struct {
	dispatch func(id int)

	threadID atomic.Uintptr
	started  chan struct{}
	stopOnce sync.Once
	stopped  chan struct{}

	mu      sync.Mutex
	pending []command
}

// NewBackend builds the Windows backend.
func NewBackend() *WinBackend {
	return &WinBackend{started: make(chan struct{}), stopped: make(chan struct{})}
}

// SetDispatch wires the hotkey-press sink (the Manager's id→action map).
func (b *WinBackend) SetDispatch(fn func(id int)) { b.dispatch = fn }

// Run pumps the message loop until Stop. Blocks; call in a goroutine.
func (b *WinBackend) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	tid, _, _ := pGetCurrentThreadId.Call()
	b.threadID.Store(tid)
	close(b.started)
	defer close(b.stopped)

	// The loop's own registrations die with the thread; track them so the
	// conflict class (a duplicate combo) is detectable inside the loop.
	registered := map[uint64]int{} // (mods<<32)|vk → manager id

	for {
		var m winMsg
		r, _, callErr := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 {
			return nil // WM_QUIT
		}
		if r == ^uintptr(0) {
			return fmt.Errorf("hotkeys: GetMessage failed: %v", callErr)
		}
		switch m.Message {
		case wmHotKey:
			if b.dispatch != nil {
				id := int(m.WParam)
				go b.dispatch(id) // never block the pump
			}
		case wmUserCmd:
			b.drain(registered)
		default:
			_, _, _ = pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
}

// drain executes the queued commands on the loop thread. key is the
// (mods,vk)→id map of live registrations (duplicate detection).
func (b *WinBackend) drain(registered map[uint64]int) {
	b.mu.Lock()
	pending := b.pending
	b.pending = nil
	b.mu.Unlock()

	for _, cmd := range pending {
		if cmd.remove {
			_, _, _ = pUnregisterHotKey.Call(0, uintptr(cmd.id))
			delete(registered, comboKey(cmd.mods, cmd.vk))
			cmd.ack <- nil
			continue
		}
		r1, _, callErr := pRegisterHotKey.Call(0, uintptr(cmd.id), uintptr(cmd.mods), uintptr(cmd.vk))
		if r1 == 0 {
			if code, ok := callErr.(syscall.Errno); ok && uint64(code) == errHotkeyAlreadyRegistered {
				cmd.ack <- &ConflictError{Underlying: fmt.Errorf("RegisterHotKey: another app owns this combo")}
				continue
			}
			cmd.ack <- fmt.Errorf("RegisterHotKey: %v", callErr)
			continue
		}
		registered[comboKey(cmd.mods, cmd.vk)] = cmd.id
		cmd.ack <- nil
	}
}

// comboKey identifies a registration by its PHYSICAL combo — the plain
// modifier mask with MOD_NOREPEAT stripped (it is an auto-repeat behavior
// flag, never part of the keys): two registrations of the same keys
// conflict regardless of their repeat flags, the same verdict the OS
// gives (the fake's twin law, pinned by tests).
func comboKey(mods, vk uint32) uint64 {
	return uint64(mods&uint32(WinModifiers))<<32 | uint64(vk)
}

func (b *WinBackend) enqueue(cmd command) error {
	<-b.started // the loop must exist (Run's thread registration law)
	b.mu.Lock()
	b.pending = append(b.pending, cmd)
	b.mu.Unlock()
	if tid := b.threadID.Load(); tid != 0 {
		_, _, _ = pPostThreadMessageW.Call(tid, wmUserCmd, 0, 0)
	}
	select {
	case err := <-cmd.ack:
		return err
	case <-b.stopped:
		return fmt.Errorf("hotkeys: loop stopped before the command ran")
	}
}

// Register queues a RegisterHotKey on the loop thread and waits for it.
func (b *WinBackend) Register(id int, mods uint32, vk uint32) error {
	return b.enqueue(command{id: id, mods: mods, vk: vk, ack: make(chan error, 1)})
}

// Unregister queues an UnregisterHotKey on the loop thread.
func (b *WinBackend) Unregister(id int) {
	_ = b.enqueue(command{id: id, remove: true, ack: make(chan error, 1)})
}

// Stop posts WM_QUIT to the loop (any goroutine); idempotent.
func (b *WinBackend) Stop() {
	b.stopOnce.Do(func() {
		if tid := b.threadID.Load(); tid != 0 {
			_, _, _ = pPostThreadMessageW.Call(tid, wmQuit, 0, 0)
		}
	})
}
