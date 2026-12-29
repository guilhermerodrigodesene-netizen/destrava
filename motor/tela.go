//go:build windows

package motor

import (
	"encoding/json"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	enumDispositivo = user32.NewProc("EnumDisplayDevicesW")
	enumAjuste      = user32.NewProc("EnumDisplaySettingsExW")
	mudarAjuste     = user32.NewProc("ChangeDisplaySettingsExW")
	paramSistema    = user32.NewProc("SystemParametersInfoW")
)

type modoTela struct {
	Nome                               [32]uint16
	VersaoEsp, VersaoDrv, Tam, Extra   uint16
	Campos                             uint32
	Pos                                [16]byte
	Cor, Duplex, ResY, TT, Collate     int16
	Form                               [32]uint16
	LogPix                             uint16
	Bits, Largura, Altura, Flags, Freq uint32
	Resto                              [8]uint32
}

type dispositivo struct {
	Tam    uint32
	Nome   [32]uint16
	Texto  [128]uint16
	Estado uint32
	ID     [128]uint16
	Chave  [128]uint16
}

type Monitor struct {
	Dispositivo string `json:"dispositivo"`
	Largura     uint32 `json:"largura"`
	Altura      uint32 `json:"altura"`
	Hz          uint32 `json:"hz"`
	HzMax       uint32 `json:"hzMax"`
	Principal   bool   `json:"principal"`
}

func lerModo(nome string, i uint32) (modoTela, bool) {
	var m modoTela
	m.Tam = uint16(unsafe.Sizeof(m))
	p, _ := windows.UTF16PtrFromString(nome)
	r, _, _ := enumAjuste.Call(uintptr(unsafe.Pointer(p)), uintptr(i), uintptr(unsafe.Pointer(&m)), 0)
	return m, r != 0
}

const modoAtual = 0xFFFFFFFF

func Monitores() []Monitor {
	var l []Monitor
	for i := uint32(0); i < 16; i++ {
		var d dispositivo
		d.Tam = uint32(unsafe.Sizeof(d))
		if r, _, _ := enumDispositivo.Call(0, uintptr(i), uintptr(unsafe.Pointer(&d)), 0); r == 0 {
			break
		}
		if d.Estado&1 == 0 { // fora da área de trabalho
			continue
		}
		nome := windows.UTF16ToString(d.Nome[:])
		a, ok := lerModo(nome, modoAtual)
		if !ok || a.Freq < 2 {
			continue
		}
		m := Monitor{nome, a.Largura, a.Altura, a.Freq, a.Freq, d.Estado&4 != 0}
		for j := uint32(0); j < 4000; j++ {
			c, ok := lerModo(nome, j)
			if !ok {
				break
			}
			if c.Largura == a.Largura && c.Altura == a.Altura && c.Bits == a.Bits && c.Flags&2 == 0 && c.Freq > m.HzMax {
				m.HzMax = c.Freq
			}
		}
		l = append(l, m)
	}
	return l
}

func principal() *Monitor {
	l := Monitores()
	for i := range l {
		if l[i].Principal {
			return &l[i]
		}
	}
	return nil
}

type frequencia struct{ dispositivo string }

type estadoTela struct {
	Hz uint32 `json:"hz"`
}

func (f frequencia) Ler() (Estado, error) {
	m, ok := lerModo(f.dispositivo, modoAtual)
	if !ok {
		return nil, ErrIndisponivel
	}
	return js(estadoTela{m.Freq}), nil
}

func (f frequencia) Gravar(e Estado) error {
	var v estadoTela
	if err := json.Unmarshal(e, &v); err != nil {
		return err
	}
	m, ok := lerModo(f.dispositivo, modoAtual)
	if !ok {
		return ErrIndisponivel
	}
	if m.Freq == v.Hz {
		return nil
	}
	m.Freq = v.Hz
	m.Campos = 0x80000 | 0x100000 | 0x400000 // largura, altura e frequência
	p, _ := windows.UTF16PtrFromString(f.dispositivo)
	aplicar := func(flags uintptr) int32 {
		r, _, _ := mudarAjuste.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&m)), 0, flags, 0)
		return int32(r)
	}
	if c := aplicar(2); c != 0 { // só testa
		return fmt.Errorf("o monitor não aceitou %d Hz", v.Hz)
	}
	if c := aplicar(1); c != 0 {
		return fmt.Errorf("não consegui mudar para %d Hz (código %d)", v.Hz, c)
	}
	return nil
}

func (f frequencia) Igual(a, b Estado) bool {
	var x, y estadoTela
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && x.Hz == y.Hz
}
