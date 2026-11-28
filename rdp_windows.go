package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

var (
	waitForMessages  = user32.NewProc("MsgWaitForMultipleObjects")
	user32           = windows.NewLazySystemDLL("user32.dll")
	atl              = windows.NewLazySystemDLL("atl.dll")
	ole32            = windows.NewLazySystemDLL("ole32.dll")
	createWindow     = user32.NewProc("CreateWindowExW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	positionWindow   = user32.NewProc("SetWindowPos")
	peekMessage      = user32.NewProc("PeekMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
)

func wide(s string) *uint16 { return windows.StringToUTF16Ptr(s) }
func windowClass() string   { return fmt.Sprintf("RemoteVIX-%d", os.Getpid()) }

type RDPBounds struct {
	X, Y, Width, Height int
	Visible             bool
}
type desktopSession struct {
	mu     sync.Mutex
	bounds RDPBounds
	stop   chan struct{}
	once   sync.Once
}

func (s *desktopSession) close() { s.once.Do(func() { close(s.stop) }) }
func (a *App) RDPLayout(tab string, b RDPBounds) {
	if v, ok := a.desktops.Load(tab); ok {
		s := v.(*desktopSession)
		s.mu.Lock()
		s.bounds = b
		s.mu.Unlock()
	}
}
func (a *App) startDesktop(tab string, p Profile, secret []byte, width, height int) error {
	parent, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(wide(windowClass()))), 0)
	if parent == 0 {
		return errors.New("Окно RemoteVIX не найдено")
	}
	if width < 1 || height < 1 || tab == "" {
		return errors.New("Не удалось определить область RDP")
	}
	s := &desktopSession{stop: make(chan struct{})}
	if _, exists := a.desktops.LoadOrStore(tab, s); exists {
		return errors.New("Вкладка уже открыта")
	}
	go func() {
		err := s.run(parent, p, secret, width, height)
		a.desktops.CompareAndDelete(tab, s)
		select {
		case <-s.stop:
			return
		default:
		}
		message := "Сеанс RDP завершён"
		if err != nil {
			message = err.Error()
		}
		wr.EventsEmit(a.ctx, "rdp-ended-"+tab, message)
	}()
	return nil
}
func put(obj *ole.IDispatch, name string, value any) error {
	v, err := oleutil.PutProperty(obj, name, value)
	if v != nil {
		v.Clear()
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
func invoke(obj *ole.IDispatch, name string) error {
	v, err := oleutil.CallMethod(obj, name)
	if v != nil {
		v.Clear()
	}
	return err
}
func configureDesktop(obj *ole.IDispatch, p Profile, secret []byte, w, h int) error {
	advanced, err := oleutil.GetProperty(obj, "AdvancedSettings7")
	if err != nil {
		return err
	}
	defer advanced.Clear()
	adv := advanced.ToIDispatch()
	for _, prop := range []struct {
		name  string
		value any
	}{
		{"RDPPort", p.Port}, {"EnableCredSspSupport", true}, {"AuthenticationLevel", 2}, {"SmartSizing", true},
	} {
		if err := put(adv, prop.name, prop.value); err != nil {
			return err
		}
	}
	user := p.User
	if domain, name, ok := strings.Cut(user, "\\"); ok {
		if err := put(obj, "Domain", domain); err != nil {
			return err
		}
		user = name
	}
	for _, prop := range []struct {
		name  string
		value any
	}{
		{"Server", p.Host}, {"UserName", user}, {"DesktopWidth", max(320, min(8192, w))}, {"DesktopHeight", max(240, min(8192, h))}, {"ColorDepth", 32},
	} {
		if err := put(obj, prop.name, prop.value); err != nil {
			return err
		}
	}
	if len(secret) > 0 {
		password, err := unpackPassword(secret)
		if err != nil {
			return err
		}
		return put(adv, "ClearTextPassword", password)
	}
	return nil
}
func (s *desktopSession) run(parent uintptr, p Profile, secret []byte, width, height int) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole32.NewProc("OleInitialize").Call(0)
	if int32(hr) < 0 {
		return fmt.Errorf("OLE: 0x%08x", uint32(hr))
	}
	defer ole32.NewProc("OleUninitialize").Call()
	init := atl.NewProc("AtlAxWinInit")
	if err := init.Find(); err != nil {
		return err
	}
	if ok, _, _ := init.Call(); ok == 0 {
		return errors.New("Не удалось создать контейнер ActiveX")
	}
	// IMsRdpClient9, native Windows ActiveX hosted directly in a WS_CHILD.
	hwnd, _, winErr := createWindow.Call(0, uintptr(unsafe.Pointer(wide("AtlAxWin"))), uintptr(unsafe.Pointer(wide("{8B918B82-7985-4C24-89DF-C33AD2BBFBCD}"))), 0x46000000, 0, 0, uintptr(width), uintptr(height), parent, 0, 0, 0)
	if hwnd == 0 {
		return fmt.Errorf("Создание области RDP: %w", winErr)
	}
	defer destroyWindow.Call(hwnd)
	var unknown *ole.IUnknown
	hr, _, _ = atl.NewProc("AtlAxGetControl").Call(hwnd, uintptr(unsafe.Pointer(&unknown)))
	if int32(hr) < 0 || unknown == nil {
		return fmt.Errorf("Компонент RDP недоступен: 0x%08x", uint32(hr))
	}
	defer unknown.Release()
	obj, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer obj.Release()
	if err = configureDesktop(obj, p, secret, width, height); err != nil {
		return err
	}
	if err = invoke(obj, "Connect"); err != nil {
		return err
	}
	defer invoke(obj, "Disconnect")
	var previous RDPBounds
	check := time.Now().Add(time.Second)
	// MSG includes the reserved lPrivate field on current Windows.
	var msg struct {
		Window         uintptr
		Message        uint32
		WParam, LParam uintptr
		Time           uint32
		X, Y           int32
		Private        uint32
	}
	for {
		select {
		case <-s.stop:
			return nil
		default:
		}
		for i := 0; i < 64; i++ {
			ok, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1)
			if ok == 0 {
				break
			}
			translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
		s.mu.Lock()
		b := s.bounds
		s.mu.Unlock()
		if b != previous {
			flags := uintptr(0x10 | 0x80)
			if b.Visible && b.Width > 0 && b.Height > 0 {
				flags = 0x10 | 0x40
			}
			positionWindow.Call(hwnd, 0, uintptr(b.X), uintptr(b.Y), uintptr(b.Width), uintptr(b.Height), flags)
			previous = b
		}
		if time.Now().After(check) {
			v, e := oleutil.GetProperty(obj, "Connected")
			if e != nil {
				return e
			}
			state := v.Val
			v.Clear()
			if state == 0 {
				reason, e := oleutil.GetProperty(obj, "ExtendedDisconnectReason")
				if e == nil {
					defer reason.Clear()
					return fmt.Errorf("Сеанс RDP завершён (код %d)", reason.Val)
				}
				return nil
			}
			check = time.Now().Add(time.Second)
		}
		waitForMessages.Call(0, 0, 0, 20, 0x04ff)
	}
}
