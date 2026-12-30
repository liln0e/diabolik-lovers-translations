package main

import (
	"strings"
	"syscall"
	"unsafe"
)

const hayVC = true

// versionVC lee la versión instalada donde la apunta el instalador de Microsoft.
var versionVC = func() string {
	var k syscall.Handle
	p, _ := syscall.UTF16PtrFromString(`SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\X64`)
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, p, 0, syscall.KEY_READ|syscall.KEY_WOW64_64KEY, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	var esta, tipo, n uint32 = 0, 0, 4
	q, _ := syscall.UTF16PtrFromString("Installed")
	if syscall.RegQueryValueEx(k, q, nil, &tipo, (*byte)(unsafe.Pointer(&esta)), &n) != nil || esta != 1 {
		return ""
	}
	b := make([]uint16, 64)
	n = uint32(len(b) * 2)
	q, _ = syscall.UTF16PtrFromString("Version")
	if syscall.RegQueryValueEx(k, q, nil, &tipo, (*byte)(unsafe.Pointer(&b[0])), &n) != nil {
		return ""
	}
	return strings.TrimPrefix(syscall.UTF16ToString(b), "v")
}

type ejecucion struct { // SHELLEXECUTEINFOW
	tam, opciones             uint32
	ventana                   uintptr
	verbo, archivo, args, dir *uint16
	muestra                   int32
	inst, lista               uintptr
	clase                     *uint16
	clave                     uintptr
	tecla                     uint32
	icono                     uintptr
	proceso                   syscall.Handle
}

// instalarVC abre el instalador, con su barra de progreso, y espera a que acabe.
var instalarVC = func(exe string) (uint32, error) {
	p := func(s string) *uint16 { q, _ := syscall.UTF16PtrFromString(s); return q }
	e := ejecucion{opciones: 0x40, verbo: p("runas"), archivo: p(exe), args: p("/install /passive /norestart"), muestra: 1}
	e.tam = uint32(unsafe.Sizeof(e))
	if r, _, err := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&e))); r == 0 {
		if err == syscall.Errno(1223) { // la persona ha dicho que no
			return 0, errSinPermiso
		}
		return 0, err
	}
	if e.proceso == 0 {
		return 0, syscall.EINVAL
	}
	defer syscall.CloseHandle(e.proceso)
	if _, err := syscall.WaitForSingleObject(e.proceso, syscall.INFINITE); err != nil {
		return 0, err
	}
	var c uint32
	err := syscall.GetExitCodeProcess(e.proceso, &c)
	return c, err
}
