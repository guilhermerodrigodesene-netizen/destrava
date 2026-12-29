//go:build windows

package motor

import (
	"encoding/json"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	powrprof      = windows.NewLazySystemDLL("powrprof.dll")
	lerPlano      = powrprof.NewProc("PowerGetActiveScheme")
	gravarPlano   = powrprof.NewProc("PowerSetActiveScheme")
	lerModoEn     = powrprof.NewProc("PowerGetActualOverlayScheme")
	gravarModoEn  = powrprof.NewProc("PowerSetActiveOverlayScheme")
	kernel32      = windows.NewLazySystemDLL("kernel32.dll")
	statusEnergia = kernel32.NewProc("GetSystemPowerStatus")
)

const (
	planoEconomia     = "{A1841308-3541-4FAB-BC81-F71556F20B4A}"
	planoEquilibrado  = "{381B4222-F694-41F0-9685-FF5BB260DF2E}"
	modoMelhorDesemp  = "{DED574B5-45A0-4F42-8737-46345C09C238}"
	modoPadraoEnergia = "{00000000-0000-0000-0000-000000000000}"
)

type energia struct{}

type estadoEnergia struct {
	Plano string `json:"plano"`
	Modo  string `json:"modo"`
}

func guid(s string) windows.GUID { g, _ := windows.GUIDFromString(s); return g }

func (energia) Ler() (Estado, error) {
	if lerModoEn.Find() != nil || gravarModoEn.Find() != nil {
		return nil, ErrIndisponivel
	}
	var p *windows.GUID
	if c, _, _ := lerPlano.Call(0, uintptr(unsafe.Pointer(&p))); c != 0 || p == nil {
		return nil, ErrIndisponivel
	}
	plano := p.String()
	windows.LocalFree(windows.Handle(unsafe.Pointer(p)))
	var m windows.GUID
	if c, _, _ := lerModoEn.Call(uintptr(unsafe.Pointer(&m))); c != 0 {
		return nil, ErrIndisponivel
	}
	return js(estadoEnergia{plano, m.String()}), nil
}

func (energia) Gravar(e Estado) error {
	var v estadoEnergia
	if err := json.Unmarshal(e, &v); err != nil {
		return err
	}
	p, m := guid(v.Plano), guid(v.Modo)
	if c, _, _ := gravarPlano.Call(0, uintptr(unsafe.Pointer(&p))); c != 0 {
		return fmt.Errorf("não consegui trocar o plano de energia (código %d)", c)
	}
	if c, _, _ := gravarModoEn.Call(uintptr(unsafe.Pointer(&m))); c != 0 {
		return fmt.Errorf("não consegui trocar o modo de energia (código %d)", c)
	}
	return nil
}

func (energia) Igual(a, b Estado) bool {
	var x, y estadoEnergia
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return guid(x.Plano) == guid(y.Plano) && guid(x.Modo) == guid(y.Modo)
}

func temBateria() (tem, naTomada bool) {
	var s struct {
		AC, Flag, Pct, Sis byte
		Resta, Total       uint32
	}
	statusEnergia.Call(uintptr(unsafe.Pointer(&s)))
	return s.Flag != 255 && s.Flag&128 == 0, s.AC != 0
}
