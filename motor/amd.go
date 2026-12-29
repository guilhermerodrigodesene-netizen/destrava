//go:build windows

package motor

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Acesso à ADLX, a biblioteca oficial da AMD (amdadlx64.dll, instalada junto com
// o driver). A ordem das funções segue os cabeçalhos em C do ADLX SDK 2.0.
// Drivers mais velhos recusam versões novas; por isso a tentativa em ordem.
var adlxVersoes = []uint64{2<<48 | 125, 1<<48 | 4<<32, 1 << 48}

const posSAM = 18 // GetSmartAccessMemory em IADLXGPUTuningServices1

type objeto struct{ p uintptr }

// A diretiva mantém vivos (e parados na memória) os ponteiros passados como uintptr.
//
//go:uintptrescapes
func (o objeto) chamar(i int, args ...uintptr) uint32 {
	tabela := *(*uintptr)(unsafe.Pointer(o.p))
	f := *(*uintptr)(unsafe.Pointer(tabela + uintptr(i)*8))
	r, _, _ := syscall.SyscallN(f, append([]uintptr{o.p}, args...)...)
	return uint32(r)
}

func (o objeto) soltar() { o.chamar(1) }

type adlx struct {
	srv    objeto
	srv1   objeto // pode faltar em drivers antigos
	srv3   objeto // drivers de 2026
	tela   objeto // serviços de monitor
	ajuste objeto // serviços de desempenho, para ler o Smart Access Memory
	gpu    objeto
}

var (
	amdUma  sync.Once
	amd     *adlx
	amdErro error
	amdMu   sync.Mutex
)

func passou(c uint32) bool { return c <= 2 } // OK, já ligado, já iniciado

func abrirAMD() (*adlx, error) {
	amdUma.Do(func() { amd, amdErro = iniciarAMD() })
	return amd, amdErro
}

func iniciarAMD() (*adlx, error) {
	h, err := windows.LoadLibraryEx("amdadlx64.dll", 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil, ErrIndisponivel
	}
	var sis objeto
	var mapa uintptr
	f2, _ := windows.GetProcAddress(h, "ADLXInitialize2")
	f1, _ := windows.GetProcAddress(h, "ADLXInitialize")
	if f1 == 0 && f2 == 0 {
		return nil, ErrIndisponivel
	}
	var c uintptr
	for _, v := range adlxVersoes {
		if f2 != 0 {
			c, _, _ = syscall.SyscallN(f2, uintptr(v), uintptr(unsafe.Pointer(&sis.p)), uintptr(unsafe.Pointer(&mapa)))
		} else {
			c, _, _ = syscall.SyscallN(f1, uintptr(v), uintptr(unsafe.Pointer(&sis.p)))
		}
		if passou(uint32(c)) && sis.p != 0 {
			break
		}
	}
	if !passou(uint32(c)) {
		return nil, fmt.Errorf("o driver da AMD não aceitou a conexão (código %d)", uint32(c))
	}
	if sis.p == 0 {
		return nil, ErrIndisponivel
	}
	a := &adlx{}
	if !passou(sis.chamar(7, uintptr(unsafe.Pointer(&a.srv.p)))) || a.srv.p == 0 {
		return nil, ErrIndisponivel
	}
	for nome, destino := range map[string]*uintptr{"IADLX3DSettingsServices1": &a.srv1.p, "IADLX3DSettingsServices3": &a.srv3.p} {
		iid, _ := windows.UTF16PtrFromString(nome)
		var p uintptr
		if passou(a.srv.chamar(2, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&p)))) {
			*destino = p
		}
	}
	if !passou(sis.chamar(3, uintptr(unsafe.Pointer(&a.tela.p)))) {
		a.tela.p = 0
	}
	var afinar objeto
	if passou(sis.chamar(8, uintptr(unsafe.Pointer(&afinar.p)))) && afinar.p != 0 {
		iid, _ := windows.UTF16PtrFromString("IADLXGPUTuningServices1")
		if !passou(afinar.chamar(2, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&a.ajuste.p)))) {
			a.ajuste.p = 0
		}
		afinar.soltar()
	}
	var lista objeto
	if !passou(sis.chamar(1, uintptr(unsafe.Pointer(&lista.p)))) || lista.p == 0 {
		return nil, ErrIndisponivel
	}
	defer lista.soltar()
	// Em notebook há duas placas; vale a de maior memória.
	var maior uint32
	for i, n := uint32(0), lista.chamar(3); i < n; i++ {
		var g objeto
		if !passou(lista.chamar(11, uintptr(i), uintptr(unsafe.Pointer(&g.p)))) || g.p == 0 {
			continue
		}
		var mb uint32
		g.chamar(11, uintptr(unsafe.Pointer(&mb))) // TotalVRAM
		if a.gpu.p == 0 || mb > maior {
			if a.gpu.p != 0 {
				a.gpu.soltar()
			}
			a.gpu, maior = g, mb
		} else {
			g.soltar()
		}
	}
	if a.gpu.p == 0 {
		return nil, ErrIndisponivel
	}
	return a, nil
}

// recursoAMD descreve onde fica cada função dentro da interface do recurso.
type recursoAMD struct {
	servico   int  // posição do Get... em IADLX3DSettingsServices
	suporte   int  // posição de IsSupported, 3 na maioria
	porPlaca  bool // o Get... recebe a placa
	versao    int  // 1 ou 3: só existe na interface mais nova do serviço
	ler       int
	gravar    int
	byte      bool // o valor é liga/desliga (1 byte)
	lerNum    int  // valor numérico opcional (limite de FPS)
	gravarNum int
}

var recursosAMD = map[string]recursoAMD{
	"antilag":       {servico: 3, porPlaca: true, ler: 4, gravar: 5, byte: true},
	"chill":         {servico: 4, porPlaca: true, ler: 4, gravar: 8, byte: true},
	"boost":         {servico: 5, porPlaca: true, ler: 4, gravar: 7, byte: true},
	"enhanced_sync": {servico: 7, porPlaca: true, ler: 4, gravar: 5, byte: true},
	"vsync":         {servico: 8, porPlaca: true, ler: 5, gravar: 6},
	"limite_fps":    {servico: 9, porPlaca: true, ler: 4, gravar: 7, byte: true, lerNum: 6, gravarNum: 8},
	"mlaa":          {servico: 11, porPlaca: true, ler: 4, gravar: 5, byte: true},
	"anisotropico":  {servico: 12, porPlaca: true, ler: 4, gravar: 6, byte: true},
	"tesselacao":    {servico: 13, porPlaca: true, ler: 4, gravar: 6},
	"rsr":           {servico: 14, ler: 4, gravar: 5, byte: true},
	"fsr_quadros":   {servico: 20, porPlaca: true, versao: 3, suporte: 5, ler: 6, gravar: 7, byte: true},
	"suavizacao":    {servico: 10, porPlaca: true, ler: 4, gravar: 7},
	"fsr":           {servico: 19, porPlaca: true, versao: 3, ler: 4, gravar: 5, byte: true},
	"afmf":          {servico: 17, versao: 1, ler: 4, gravar: 5, byte: true},
}

type estadoAMD struct {
	Valor  int32 `json:"valor"`
	Numero int32 `json:"numero,omitempty"`
}

type ajusteAMD struct{ nome string }

func (a ajusteAMD) com(f func(o objeto, r recursoAMD) error) error {
	x, err := abrirAMD()
	if err != nil {
		return err
	}
	amdMu.Lock()
	defer amdMu.Unlock()
	r := recursosAMD[a.nome]
	s := x.srv
	if r.versao > 0 {
		s = x.srv1
		if r.versao == 3 {
			s = x.srv3
		}
		if s.p == 0 {
			return ErrIndisponivel
		}
	}
	var o objeto
	var c uint32
	if r.porPlaca {
		c = s.chamar(r.servico, x.gpu.p, uintptr(unsafe.Pointer(&o.p)))
	} else {
		c = s.chamar(r.servico, uintptr(unsafe.Pointer(&o.p)))
	}
	if !passou(c) || o.p == 0 {
		return ErrIndisponivel
	}
	defer o.soltar()
	var tem byte
	if !passou(o.chamar(max(r.suporte, 3), uintptr(unsafe.Pointer(&tem)))) || tem == 0 {
		return ErrIndisponivel
	}
	return f(o, r)
}

func (a ajusteAMD) Ler() (Estado, error) {
	var e estadoAMD
	err := a.com(func(o objeto, r recursoAMD) error {
		if r.byte {
			var b byte
			if c := o.chamar(r.ler, uintptr(unsafe.Pointer(&b))); !passou(c) {
				return fmt.Errorf("não consegui ler %s no driver da AMD (código %d)", a.nome, c)
			}
			if b != 0 {
				e.Valor = 1
			}
		} else if c := o.chamar(r.ler, uintptr(unsafe.Pointer(&e.Valor))); !passou(c) {
			return fmt.Errorf("não consegui ler %s no driver da AMD (código %d)", a.nome, c)
		}
		if r.lerNum > 0 {
			o.chamar(r.lerNum, uintptr(unsafe.Pointer(&e.Numero)))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return js(e), nil
}

func (a ajusteAMD) Gravar(est Estado) error {
	var e estadoAMD
	if err := json.Unmarshal(est, &e); err != nil {
		return err
	}
	return a.com(func(o objeto, r recursoAMD) error {
		// Devolve o número antigo enquanto o recurso ainda está ligado.
		if r.gravarNum > 0 && e.Numero > 0 && e.Valor == 0 {
			o.chamar(r.gravarNum, uintptr(uint32(e.Numero)))
		}
		if c := o.chamar(r.gravar, uintptr(uint32(e.Valor))); !passou(c) {
			return fmt.Errorf("o driver da AMD recusou %s (código %d)", a.nome, c)
		}
		if r.gravarNum > 0 && e.Numero > 0 && e.Valor == 1 {
			if c := o.chamar(r.gravarNum, uintptr(uint32(e.Numero))); !passou(c) {
				return fmt.Errorf("o driver da AMD recusou o limite de %d FPS (código %d)", e.Numero, c)
			}
		}
		return nil
	})
}

func (a ajusteAMD) Igual(atual, alvo Estado) bool {
	var x, y estadoAMD
	if json.Unmarshal(atual, &x) != nil || json.Unmarshal(alvo, &y) != nil || x.Valor != y.Valor {
		return false
	}
	return y.Numero == 0 || x.Valor == 0 || x.Numero == y.Numero
}

func (a ajusteAMD) valor() (estadoAMD, bool) {
	var v estadoAMD
	e, err := a.Ler()
	if err != nil {
		return v, false
	}
	return v, json.Unmarshal(e, &v) == nil
}

// freeSync liga ou desliga o FreeSync em cada monitor que aceita.
type freeSync struct{}

func (freeSync) cada(f func(id string, o objeto) error) error {
	x, err := abrirAMD()
	if err != nil {
		return err
	}
	if x.tela.p == 0 {
		return ErrIndisponivel
	}
	amdMu.Lock()
	defer amdMu.Unlock()
	var l objeto
	if !passou(x.tela.chamar(4, uintptr(unsafe.Pointer(&l.p)))) || l.p == 0 {
		return ErrIndisponivel
	}
	defer l.soltar()
	for i, n := uint32(0), l.chamar(3); i < n; i++ {
		var d, o objeto
		if !passou(l.chamar(11, uintptr(i), uintptr(unsafe.Pointer(&d.p)))) || d.p == 0 {
			continue
		}
		var id uint64
		d.chamar(13, uintptr(unsafe.Pointer(&id)))
		if passou(x.tela.chamar(9, d.p, uintptr(unsafe.Pointer(&o.p)))) && o.p != 0 {
			var tem byte
			if passou(o.chamar(3, uintptr(unsafe.Pointer(&tem)))) && tem != 0 {
				err = f(strconv.FormatUint(id, 16), o)
			}
			o.soltar()
		}
		d.soltar()
		if err != nil {
			return err
		}
	}
	return nil
}

func (c freeSync) Ler() (Estado, error) {
	m := map[string]bool{}
	err := c.cada(func(id string, o objeto) error {
		var b byte
		if r := o.chamar(4, uintptr(unsafe.Pointer(&b))); !passou(r) {
			return fmt.Errorf("não consegui ler o FreeSync (código %d)", r)
		}
		m[id] = b != 0
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(m) == 0 {
		return nil, ErrIndisponivel
	}
	return js(m), nil
}

// Gravar aceita {"*": true} para todos os monitores.
func (c freeSync) Gravar(e Estado) error {
	m := map[string]bool{}
	if err := json.Unmarshal(e, &m); err != nil {
		return err
	}
	return c.cada(func(id string, o objeto) error {
		v, ok := m[id]
		if !ok {
			if v, ok = m["*"]; !ok {
				return nil
			}
		}
		n := uintptr(0)
		if v {
			n = 1
		}
		if r := o.chamar(5, n); !passou(r) {
			return fmt.Errorf("o driver da AMD não deixou mudar o FreeSync (código %d)", r)
		}
		return nil
	})
}

func (freeSync) Igual(atual, alvo Estado) bool {
	a, b := map[string]bool{}, map[string]bool{}
	if json.Unmarshal(atual, &a) != nil || json.Unmarshal(alvo, &b) != nil {
		return false
	}
	for id, v := range a {
		q, ok := b[id]
		if !ok {
			q = b["*"]
		}
		if v != q {
			return false
		}
	}
	return true
}

// FreeSyncDisponivel diz se algum monitor ligado aceita FreeSync.
func FreeSyncDisponivel() bool { _, err := freeSync{}.Ler(); return err == nil }
