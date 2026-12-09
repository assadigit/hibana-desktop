//go:build windows

// dpapi_windows.go — the real DPAPI seam (crypt32). The current-user scope
// (no entropy secret of our own: the OS derives the key from the user's
// credentials — the §13 ask, "no key material in our code"), UI forbidden
// (the wrap must never pop a credential dialog from a background save).
//
// The COM law (RECON §30) does not apply here: CryptProtectData does not
// need COM (it is a plain crypt32 call, no apartment — unlike the WebView2
// environment creation that forced CoInitializeEx). Recorded so nobody
// cargo-cults an apartment init into this file.
package dpapi

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	crypt32              = syscall.NewLazyDLL("crypt32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	pCryptProtectData    = crypt32.NewProc("CryptProtectData")
	pCryptUnprotectData  = crypt32.NewProc("CryptUnprotectData")
	pLocalFree           = kernel32.NewProc("LocalFree")
	cryptprotectUiForbid = uintptr(0x1) // CRYPTPROTECT_UI_FORBIDDEN
)

// dataBlob is the win32 DATA_BLOB (dpapi.h): a length + a byte pointer.
type dataBlob struct {
	cbData uint32
	pbData *byte
}

func init() {
	protectFn = protectDPAPI
	unprotectFn = unprotectDPAPI
}

// protectDPAPI wraps plain with the current user's DPAPI scope.
func protectDPAPI(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return nil, fmt.Errorf("dpapi: nothing to protect")
	}
	in := dataBlob{cbData: uint32(len(plain)), pbData: &plain[0]}
	var out dataBlob
	r, _, _ := pCryptProtectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, // no description string
		0, // no optional entropy
		0, // reserved
		0, // no prompt struct
		cryptprotectUiForbid,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("dpapi: CryptProtectData failed (win32 error %d)", syscall.GetLastError())
	}
	defer pLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	return blobBytes(out), nil
}

// unprotectDPAPI opens a DPAPI blob back to the plaintext secret.
func unprotectDPAPI(blob []byte) ([]byte, error) {
	if len(blob) == 0 {
		return nil, fmt.Errorf("dpapi: nothing to unprotect")
	}
	in := dataBlob{cbData: uint32(len(blob)), pbData: &blob[0]}
	var out dataBlob
	r, _, _ := pCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, // no description out
		0, // no optional entropy
		0, // reserved
		0, // no prompt struct
		cryptprotectUiForbid,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("dpapi: CryptUnprotectData failed (win32 error %d)", syscall.GetLastError())
	}
	defer pLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	return blobBytes(out), nil
}

// blobBytes copies a win32-allocated blob out before its LocalFree.
func blobBytes(b dataBlob) []byte {
	out := make([]byte, b.cbData)
	if b.cbData > 0 {
		copy(out, unsafe.Slice(b.pbData, b.cbData))
	}
	return out
}
