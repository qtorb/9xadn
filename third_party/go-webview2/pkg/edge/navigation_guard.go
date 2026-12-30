//go:build windows

package edge

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// NavigationGuard returns true to cancel the navigation.
type NavigationGuard func(uri string) bool

// NewWindowGuard is called for target=_blank and window.open. The new window is not created.
type NewWindowGuard func(uri string)

type iCoreWebView2NavigationStartingEventArgsVtbl struct {
	_IUnknownVtbl
	GetUri             ComProc
	GetIsUserInitiated ComProc
	GetIsRedirected    ComProc
	GetRequestHeaders  ComProc
	GetCancel          ComProc
	PutCancel          ComProc
	GetNavigationId    ComProc
}

type iCoreWebView2NavigationStartingEventArgs struct {
	vtbl *iCoreWebView2NavigationStartingEventArgsVtbl
}

func (i *iCoreWebView2NavigationStartingEventArgs) uri() string {
	var raw *uint16
	_, _, _ = i.vtbl.GetUri.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&raw)))
	if raw == nil {
		return ""
	}
	s := windows.UTF16PtrToString(raw)
	windows.CoTaskMemFree(unsafe.Pointer(raw))
	return s
}

func (i *iCoreWebView2NavigationStartingEventArgs) cancel() {
	_, _, _ = i.vtbl.PutCancel.Call(uintptr(unsafe.Pointer(i)), 1)
}

type iCoreWebView2NavigationStartingEventHandlerVtbl struct {
	_IUnknownVtbl
	Invoke ComProc
}

type iCoreWebView2NavigationStartingEventHandler struct {
	vtbl *iCoreWebView2NavigationStartingEventHandlerVtbl
	impl *Chromium
}

func navStartQI(this *iCoreWebView2NavigationStartingEventHandler, _, _ uintptr) uintptr { return 0 }
func navStartAddRef(this *iCoreWebView2NavigationStartingEventHandler) uintptr           { return 1 }
func navStartRelease(this *iCoreWebView2NavigationStartingEventHandler) uintptr          { return 1 }
func navStartInvoke(this *iCoreWebView2NavigationStartingEventHandler, sender *ICoreWebView2, args *iCoreWebView2NavigationStartingEventArgs) uintptr {
	if this.impl != nil && this.impl.NavigationGuard != nil && args != nil {
		if this.impl.NavigationGuard(args.uri()) {
			args.cancel()
		}
	}
	return 0
}

var navStartVtbl = iCoreWebView2NavigationStartingEventHandlerVtbl{
	_IUnknownVtbl{
		NewComProc(navStartQI),
		NewComProc(navStartAddRef),
		NewComProc(navStartRelease),
	},
	NewComProc(navStartInvoke),
}

type iCoreWebView2NewWindowRequestedEventArgsVtbl struct {
	_IUnknownVtbl
	GetUri             ComProc
	PutNewWindow       ComProc
	GetNewWindow       ComProc
	PutHandled         ComProc
	GetHandled         ComProc
	GetIsUserInitiated ComProc
	GetWindowFeatures  ComProc
	GetDeferral        ComProc
}

type iCoreWebView2NewWindowRequestedEventArgs struct {
	vtbl *iCoreWebView2NewWindowRequestedEventArgsVtbl
}

func (i *iCoreWebView2NewWindowRequestedEventArgs) uri() string {
	var raw *uint16
	_, _, _ = i.vtbl.GetUri.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&raw)))
	if raw == nil {
		return ""
	}
	s := windows.UTF16PtrToString(raw)
	windows.CoTaskMemFree(unsafe.Pointer(raw))
	return s
}

func (i *iCoreWebView2NewWindowRequestedEventArgs) handled() {
	_, _, _ = i.vtbl.PutHandled.Call(uintptr(unsafe.Pointer(i)), 1)
}

type iCoreWebView2NewWindowRequestedEventHandlerVtbl struct {
	_IUnknownVtbl
	Invoke ComProc
}

type iCoreWebView2NewWindowRequestedEventHandler struct {
	vtbl *iCoreWebView2NewWindowRequestedEventHandlerVtbl
	impl *Chromium
}

func newWinQI(this *iCoreWebView2NewWindowRequestedEventHandler, _, _ uintptr) uintptr { return 0 }
func newWinAddRef(this *iCoreWebView2NewWindowRequestedEventHandler) uintptr           { return 1 }
func newWinRelease(this *iCoreWebView2NewWindowRequestedEventHandler) uintptr          { return 1 }
func newWinInvoke(this *iCoreWebView2NewWindowRequestedEventHandler, sender *ICoreWebView2, args *iCoreWebView2NewWindowRequestedEventArgs) uintptr {
	if args != nil {
		args.handled()
		if this.impl != nil && this.impl.NewWindowGuard != nil {
			this.impl.NewWindowGuard(args.uri())
		}
	}
	return 0
}

var newWinVtbl = iCoreWebView2NewWindowRequestedEventHandlerVtbl{
	_IUnknownVtbl{
		NewComProc(newWinQI),
		NewComProc(newWinAddRef),
		NewComProc(newWinRelease),
	},
	NewComProc(newWinInvoke),
}

func (e *Chromium) registraGuardes() {
	if e.webview == nil {
		return
	}
	var token _EventRegistrationToken
	if e.navStart == nil {
		e.navStart = &iCoreWebView2NavigationStartingEventHandler{vtbl: &navStartVtbl, impl: e}
	}
	_, _, _ = e.webview.vtbl.AddNavigationStarting.Call(
		uintptr(unsafe.Pointer(e.webview)),
		uintptr(unsafe.Pointer(e.navStart)),
		uintptr(unsafe.Pointer(&token)),
	)
	if e.newWin == nil {
		e.newWin = &iCoreWebView2NewWindowRequestedEventHandler{vtbl: &newWinVtbl, impl: e}
	}
	_, _, _ = e.webview.vtbl.AddNewWindowRequested.Call(
		uintptr(unsafe.Pointer(e.webview)),
		uintptr(unsafe.Pointer(e.newWin)),
		uintptr(unsafe.Pointer(&token)),
	)
}

func (i *ICoreWebView2) Source() string {
	var raw *uint16
	_, _, _ = i.vtbl.GetSource.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&raw)))
	if raw == nil {
		return ""
	}
	s := windows.UTF16PtrToString(raw)
	windows.CoTaskMemFree(unsafe.Pointer(raw))
	return s
}
