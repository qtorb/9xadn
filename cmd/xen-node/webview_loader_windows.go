//go:build windows && !js

package main

// WebView2Loader.dll es carrega des de la còpia incrustada abans que
// go-webview2 cerqui una DLL al costat de l'exe o al directori actual.

import (
	"sync"
	"unsafe"

	"github.com/jchv/go-webview2/webviewloader"
	"github.com/jchv/go-winloader"
	"golang.org/x/sys/windows"
)

var (
	loaderUnCop sync.Once
	loaderErr   error
	loaderMod   winloader.Module
)

func carregaLoaderDeConfianca() error {
	loaderUnCop.Do(func() {
		kernel32 := windows.NewLazySystemDLL("kernel32.dll")
		r, _, e := kernel32.NewProc("SetDefaultDllDirectories").Call(0x00000800) // LOAD_LIBRARY_SEARCH_SYSTEM32
		if r == 0 {
			loaderErr = e
			if loaderErr == nil {
				loaderErr = windows.ERROR_INVALID_FUNCTION
			}
			return
		}
		loaderMod, loaderErr = winloader.LoadFromMemory(webviewloader.WebView2Loader)
		if loaderErr == nil && !loaderJaCarregat() {
			loaderErr = windows.ERROR_MOD_NOT_FOUND
		}
	})
	return loaderErr
}

func loaderJaCarregat() bool {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	nom, err := windows.UTF16PtrFromString("WebView2Loader.dll")
	if err != nil {
		return false
	}
	h, _, _ := kernel32.NewProc("GetModuleHandleW").Call(uintptr(unsafe.Pointer(nom)))
	return h != 0
}
