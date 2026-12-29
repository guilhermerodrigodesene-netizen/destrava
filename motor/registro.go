//go:build windows

package motor

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type valorReg struct {
	Existe bool   `json:"existe"`
	Tipo   uint32 `json:"tipo,omitempty"`
	Dados  []byte `json:"dados,omitempty"`
}

type reg struct {
	raiz    registry.Key
	caminho string
	nome    string
	// ausente é o estado equivalente quando o valor não existe.
	ausente Estado
	igual   func(atual, alvo valorReg) bool
	depois  func() error
}

func dw(n uint32) Estado {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, n)
	return js(valorReg{true, registry.DWORD, b})
}

func sz(s string) Estado {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, append(utf16.Encode([]rune(s)), 0))
	return js(valorReg{true, registry.SZ, b.Bytes()})
}

var semValor = js(valorReg{})

func lerReg(raiz registry.Key, caminho, nome string) (valorReg, error) {
	k, err := registry.OpenKey(raiz, caminho, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return valorReg{}, nil
	}
	if err != nil {
		return valorReg{}, err
	}
	defer k.Close()
	n, tipo, err := k.GetValue(nome, nil)
	if errors.Is(err, registry.ErrNotExist) {
		return valorReg{}, nil
	}
	if err != nil {
		return valorReg{}, err
	}
	b := make([]byte, n)
	if n > 0 {
		n, tipo, err = k.GetValue(nome, b)
		if err != nil {
			return valorReg{}, err
		}
	}
	return valorReg{true, tipo, b[:n]}, nil
}

func (r *reg) Ler() (Estado, error) {
	v, err := lerReg(r.raiz, r.caminho, r.nome)
	if err != nil {
		return nil, err
	}
	return js(v), nil
}

var regSetValueEx = windows.NewLazySystemDLL("advapi32.dll").NewProc("RegSetValueExW")

func (r *reg) Gravar(e Estado) error {
	var v valorReg
	if err := json.Unmarshal(e, &v); err != nil {
		return err
	}
	if !v.Existe {
		k, err := registry.OpenKey(r.raiz, r.caminho, registry.SET_VALUE|registry.WOW64_64KEY)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer k.Close()
		if err := k.DeleteValue(r.nome); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
	} else {
		k, _, err := registry.CreateKey(r.raiz, r.caminho, registry.SET_VALUE|registry.WOW64_64KEY)
		if err != nil {
			return err
		}
		defer k.Close()
		nome, err := windows.UTF16PtrFromString(r.nome)
		if err != nil {
			return err
		}
		var p unsafe.Pointer
		if len(v.Dados) > 0 {
			p = unsafe.Pointer(&v.Dados[0])
		}
		if c, _, _ := regSetValueEx.Call(uintptr(k), uintptr(unsafe.Pointer(nome)), 0, uintptr(v.Tipo), uintptr(p), uintptr(len(v.Dados))); c != 0 {
			return fmt.Errorf("não consegui gravar %s: %w", r.nome, windows.Errno(c))
		}
	}
	if r.depois != nil {
		return r.depois()
	}
	return nil
}

func (r *reg) Igual(atual, alvo Estado) bool {
	var a, b valorReg
	if json.Unmarshal(atual, &a) != nil || json.Unmarshal(alvo, &b) != nil {
		return false
	}
	if !a.Existe && r.ausente != nil {
		_ = json.Unmarshal(r.ausente, &a)
	}
	if r.igual != nil {
		return r.igual(a, b)
	}
	return a.Existe == b.Existe && a.Tipo == b.Tipo && bytes.Equal(a.Dados, b.Dados)
}

func regDword(raiz registry.Key, caminho, nome string) (uint32, bool) {
	v, err := lerReg(raiz, caminho, nome)
	if err != nil || !v.Existe || len(v.Dados) < 4 {
		return 0, false
	}
	return binary.LittleEndian.Uint32(v.Dados), true
}

func regTexto(raiz registry.Key, caminho, nome string) string {
	k, err := registry.OpenKey(raiz, caminho, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, _ := k.GetStringValue(nome)
	return s
}
