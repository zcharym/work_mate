package keyboard

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procPeekMessage      = user32.NewProc("PeekMessageW")
	procWaitMessage      = user32.NewProc("WaitMessage")
)

const (
	WM_HOTKEY = 0x0312

	// Modifier keys
	MOD_ALT     = 0x0001
	MOD_CONTROL = 0x0002
	MOD_SHIFT   = 0x0004
	MOD_WIN     = 0x0008

	// Virtual key codes
	VK_F1  = 0x70
	VK_F2  = 0x71
	VK_F3  = 0x72
	VK_F4  = 0x73
	VK_F5  = 0x74
	VK_F6  = 0x75
	VK_F7  = 0x76
	VK_F8  = 0x77
	VK_F9  = 0x78
	VK_F10 = 0x79
	VK_F11 = 0x7A
	VK_F12 = 0x7B

	// Number keys
	VK_0 = 0x30
	VK_1 = 0x31
	VK_2 = 0x32
	VK_3 = 0x33
	VK_4 = 0x34
	VK_5 = 0x35
	VK_6 = 0x36
	VK_7 = 0x37
	VK_8 = 0x38
	VK_9 = 0x39
)

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type POINT struct {
	X, Y int32
}

// Handler manages global keyboard shortcuts
type Handler struct {
	hotkeys    map[uint16]hotkeyInfo
	callbacks  map[uint16]func()
	nextID     int
	listening  bool
	stopChan   chan struct{}
	messageChan chan MSG
}

type hotkeyInfo struct {
	modifiers uint32
	vk        uint32
}

// NewHandler creates a new keyboard handler
func NewHandler() *Handler {
	return &Handler{
		hotkeys:    make(map[uint16]hotkeyInfo),
		callbacks:  make(map[uint16]func()),
		nextID:     1,
		stopChan:   make(chan struct{}),
		messageChan: make(chan MSG, 10),
	}
}

// RegisterHotKey registers a global hotkey
func (h *Handler) RegisterHotKey(modifiers uint32, vk uint32, callback func()) error {
	id := uint16(h.nextID)
	h.nextID++

	ret, _, err := procRegisterHotKey.Call(
		0,
		uintptr(id),
		uintptr(modifiers),
		uintptr(vk),
	)

	if ret == 0 {
		return fmt.Errorf("failed to register hotkey: %v", err)
	}

	h.hotkeys[id] = hotkeyInfo{modifiers: modifiers, vk: vk}
	h.callbacks[id] = callback

	return nil
}

// UnregisterAll unregisters all hotkeys
func (h *Handler) UnregisterAll() error {
	var lastErr error
	for id := range h.hotkeys {
		ret, _, _ := procUnregisterHotKey.Call(0, uintptr(id))
		if ret == 0 {
			lastErr = fmt.Errorf("failed to unregister hotkey %d", id)
		}
	}

	h.hotkeys = make(map[uint16]hotkeyInfo)
	h.callbacks = make(map[uint16]func())

	return lastErr
}

// StartListening starts listening for hotkey events
func (h *Handler) StartListening() error {
	if h.listening {
		return fmt.Errorf("already listening for hotkeys")
	}

	h.listening = true

	// Start message processing goroutine
	go h.processMessages()

	// Start Windows message loop
	go h.messageLoop()

	return nil
}

// Stop stops listening for hotkey events
func (h *Handler) Stop() {
	if !h.listening {
		return
	}

	h.listening = false
	close(h.stopChan)
	h.UnregisterAll()
}

// messageLoop runs the Windows message loop
func (h *Handler) messageLoop() {
	var msg MSG

	for h.listening {
		// Use PeekMessage to check for messages without blocking
		ret, _, _ := procPeekMessage.Call(
			uintptr(unsafe.Pointer(&msg)),
			0,
			0,
			0,
			0, // PM_NOREMOVE
		)

		if ret != 0 {
			// Get the message
			ret, _, _ = procGetMessage.Call(
				uintptr(unsafe.Pointer(&msg)),
				0,
				0,
				0,
			)

			if ret > 0 {
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
				procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))

				// Check if it's a hotkey message
				if msg.Message == WM_HOTKEY {
					select {
					case h.messageChan <- msg:
					default:
						// Channel full, skip
					}
				}
			}
		} else {
			// No messages, wait a bit
			procWaitMessage.Call()
		}
	}
}

// processMessages processes incoming messages
func (h *Handler) processMessages() {
	for {
		select {
		case msg := <-h.messageChan:
			id := uint16(msg.WParam)
			if callback, ok := h.callbacks[id]; ok {
				go callback()
			}
		case <-h.stopChan:
			return
		}
	}
}

// Helper functions for common hotkey combinations

// RegisterAltShiftNumber registers Alt+Shift+Number hotkey
func (h *Handler) RegisterAltShiftNumber(number uint32, callback func()) error {
	if number < 0 || number > 9 {
		return fmt.Errorf("number must be between 0 and 9")
	}

	vk := uint32(VK_0 + number)
	return h.RegisterHotKey(MOD_ALT|MOD_SHIFT, vk, callback)
}

// RegisterCtrlShiftNumber registers Ctrl+Shift+Number hotkey
func (h *Handler) RegisterCtrlShiftNumber(number uint32, callback func()) error {
	if number < 0 || number > 9 {
		return fmt.Errorf("number must be between 0 and 9")
	}

	vk := uint32(VK_0 + number)
	return h.RegisterHotKey(MOD_CONTROL|MOD_SHIFT, vk, callback)
}

// RegisterAltShiftFKey registers Alt+Shift+F-key hotkey
func (h *Handler) RegisterAltShiftFKey(fkey uint32, callback func()) error {
	if fkey < 1 || fkey > 12 {
		return fmt.Errorf("F-key must be between F1 and F12")
	}

	vk := uint32(VK_F1 + (fkey - 1))
	return h.RegisterHotKey(MOD_ALT|MOD_SHIFT, vk, callback)
}
