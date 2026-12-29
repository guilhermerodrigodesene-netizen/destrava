//go:build windows

package motor

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Identificadores publicados pela NVIDIA em github.com/NVIDIA/nvapi
// (nvapi_interface.h e NvApiDriverSettings.h).
const (
	nvInitialize      = 0x0150e828
	nvCreateSession   = 0x0694d52e
	nvDestroySession  = 0xdad9cff8
	nvLoadSettings    = 0x375dbd6b
	nvSaveSettings    = 0xfcbc7e14
	nvGlobalProfile   = 0x617bff9f
	nvSetSetting      = 0x577dd202 // públicas: só enxergam as opções documentadas
	nvGetSetting      = 0x73bf8338
	nvDeleteSetting   = 0xe4a26362
	nvSetCompleta     = 0x8a2cf5f5 // completas, usadas pelo painel: enxergam todas
	nvGetCompleta     = 0xea99498d
	nvDelCompleta     = 0xd20d29df
	nvSettingNotFound = -160
	nvidSemPrivilegio = -137
	idEnergia         = 0x1057EB71
	idQuadrosNaFila   = 0x007BA09E
	idLatenciaPainel  = 0x0005F543 // o que o Painel de Controle mostra
	idLatenciaUltra   = 0x10835000
	idTextura         = 0x00CE2691
	idAmostraAniso    = 0x00E73211
	idCacheDisco      = 0x00AC8497
	idVsync           = 0x00A879CF
	idLimiteFPS       = 0x10835002
	idDLSS            = 0x10E41E01 // usar o modelo do driver no lugar do que veio no jogo
	idDLSSModelo      = 0x10E41DF3
	idDLSSPerfil      = 0x00634291 // 1 recomendado, 2 personalizado
	idDLSSModo        = 0x10AFB768
	idRaios           = 0x10E41E02
	idRaiosModelo     = 0x10E41DF7
	idGeracao         = 0x10E41E03
	idGeracaoModelo   = 0x10E41DF1
	idMovSuave        = 0xB0D384C0
	idVibracao        = 0x00980880
	idRTXHDR          = 0x00DD48FB
	idAA              = 0x107EFC5B
	idFXAA            = 0x1074C972
	idAnisoModo       = 0x10D2BB16
	idCompilador      = 0x00EAD189
	idApresentacao    = 0x20D690F8
	idGSync           = 0x1194F158
	dlssRecomendado   = 0x00FFFFFF
	dlssK             = 0x0000000B
	geracaoB          = 0x00000002
	tamanhoAjuste     = 12320
	posID             = 4100
	posTipo           = 4104
	posLocal          = 4108
	posPredefinido    = 4112
	posValor          = 8220
	vsyncJogo         = 0x60925292
	vsyncDesligado    = 0x08416747
	vsyncLigado       = 0x47814940
	texAltaQualidade  = 0xfffffff6
	texDesempenho     = 0x0000000a
	texAltoDesempenho = 0x00000014
	energiaNormal     = 5
	energiaMaxima     = 1
	cacheIlimitado    = 0xffffffff
	cachePadraoNvidia = 0x4000
)

type nvapi struct{ consulta uintptr }

var (
	nvUma  sync.Once
	nv     *nvapi
	nvErro error
	nvMu   sync.Mutex
)

//go:uintptrescapes
func (n *nvapi) chamar(id uint32, args ...uintptr) (int32, error) {
	f, _, _ := syscall.SyscallN(n.consulta, uintptr(id))
	if f == 0 {
		return -1, fmt.Errorf("o driver da NVIDIA não tem a função %08x", id)
	}
	r, _, _ := syscall.SyscallN(f, args...)
	return int32(r), nil
}

// primeira devolve a função completa ou, em drivers antigos, a pública.
func (n *nvapi) primeira(completa, publica uint32) uint32 {
	if f, _, _ := syscall.SyscallN(n.consulta, uintptr(completa)); f != 0 {
		return completa
	}
	return publica
}

// ler preenche o bloco com o valor atual da opção.
func (n *nvapi) ler(s, p uintptr, id uint32, b []byte) (int32, error) {
	extra := new(uint32)
	return n.chamar(n.primeira(nvGetCompleta, nvGetSetting), s, p, uintptr(id), uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(extra)))
}

//go:uintptrescapes
func (n *nvapi) exigir(nome string, id uint32, args ...uintptr) error {
	c, err := n.chamar(id, args...)
	if err != nil {
		return err
	}
	if c == nvidSemPrivilegio {
		return fmt.Errorf("o driver da NVIDIA pediu permissão de administrador")
	}
	if c == nvSettingNotFound {
		return fmt.Errorf("a versão do seu driver não tem esta opção")
	}
	if c != 0 {
		return fmt.Errorf("o driver da NVIDIA recusou o pedido (%s, código %d)", nome, c)
	}
	return nil
}

func abrirNvidia() (*nvapi, error) {
	nvUma.Do(func() {
		h, err := windows.LoadLibraryEx("nvapi64.dll", 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
		if err != nil {
			nvErro = ErrIndisponivel
			return
		}
		p, err := windows.GetProcAddress(h, "nvapi_QueryInterface")
		if err != nil {
			nvErro = ErrIndisponivel
			return
		}
		n := &nvapi{p}
		if err := n.exigir("Initialize", nvInitialize); err != nil {
			nvErro = err
			return
		}
		nv = n
	})
	return nv, nvErro
}

// sessao abre o perfil global, o mesmo que o Painel de Controle NVIDIA edita.
func (n *nvapi) sessao(f func(s, p uintptr) error) error {
	nvMu.Lock()
	defer nvMu.Unlock()
	var s, p uintptr
	if err := n.exigir("CreateSession", nvCreateSession, uintptr(unsafe.Pointer(&s))); err != nil {
		return err
	}
	defer n.chamar(nvDestroySession, s)
	if err := n.exigir("LoadSettings", nvLoadSettings, s); err != nil {
		return err
	}
	if err := n.exigir("GetCurrentGlobalProfile", nvGlobalProfile, s, uintptr(unsafe.Pointer(&p))); err != nil {
		return err
	}
	return f(s, p)
}

type estadoNv struct {
	Definido bool   `json:"definido"` // alguém escolheu este valor no perfil global
	Valor    uint32 `json:"valor"`
}

type ajusteNv struct {
	id     uint32
	padrao uint32 // valor de fábrica quando o driver não informa nada
}

func novoBloco(id uint32) []byte {
	b := make([]byte, tamanhoAjuste)
	binary.LittleEndian.PutUint32(b, tamanhoAjuste|1<<16)
	binary.LittleEndian.PutUint32(b[posID:], id)
	return b
}

func (a ajusteNv) Ler() (Estado, error) {
	n, err := abrirNvidia()
	if err != nil {
		return nil, err
	}
	e := estadoNv{Valor: a.padrao}
	err = n.sessao(func(s, p uintptr) error {
		b := novoBloco(a.id)
		c, err := n.ler(s, p, a.id, b)
		if err != nil {
			return err
		}
		if c == nvSettingNotFound {
			return nil
		}
		if c != 0 {
			return fmt.Errorf("não consegui ler o ajuste %08x da NVIDIA (código %d)", a.id, c)
		}
		if binary.LittleEndian.Uint32(b[posTipo:]) != 0 {
			return fmt.Errorf("o ajuste %08x da NVIDIA mudou de formato", a.id)
		}
		e.Valor = binary.LittleEndian.Uint32(b[posValor:])
		e.Definido = binary.LittleEndian.Uint32(b[posLocal:]) == 0 && binary.LittleEndian.Uint32(b[posPredefinido:]) == 0
		return nil
	})
	if err != nil {
		return nil, err
	}
	return js(e), nil
}

func (a ajusteNv) Gravar(e Estado) error {
	var v estadoNv
	if err := json.Unmarshal(e, &v); err != nil {
		return err
	}
	n, err := abrirNvidia()
	if err != nil {
		return err
	}
	return n.sessao(func(s, p uintptr) error {
		if !v.Definido {
			c, err := n.chamar(n.primeira(nvDelCompleta, nvDeleteSetting), s, p, uintptr(a.id))
			if err != nil {
				return err
			}
			if c != 0 && c != nvSettingNotFound {
				return fmt.Errorf("não consegui voltar o ajuste %08x da NVIDIA (código %d)", a.id, c)
			}
		} else {
			b := novoBloco(a.id)
			binary.LittleEndian.PutUint32(b[posValor:], v.Valor)
			if err := n.exigir("SetSetting", n.primeira(nvSetCompleta, nvSetSetting), s, p, uintptr(unsafe.Pointer(&b[0])), 0, 0); err != nil {
				return err
			}
		}
		return n.exigir("SaveSettings", nvSaveSettings, s)
	})
}

func (a ajusteNv) Igual(atual, alvo Estado) bool {
	var x, y estadoNv
	return json.Unmarshal(atual, &x) == nil && json.Unmarshal(alvo, &y) == nil && x.Valor == y.Valor
}

func (a ajusteNv) valor() (uint32, bool) {
	e, err := a.Ler()
	if err != nil {
		return 0, false
	}
	var v estadoNv
	_ = json.Unmarshal(e, &v)
	return v.Valor, true
}

func nvItem(id, padrao, alvo uint32) Item {
	return novoItem(fmt.Sprintf("nvidia/%08x", id), ajusteNv{id, padrao}, js(estadoNv{true, alvo}), js(estadoNv{}))
}

// GSyncLigado lê do driver se o G-Sync está ativo.
func GSyncLigado() bool {
	v, ok := ajusteNv{idGSync, 1}.valor()
	return ok && v > 0 && existeNv(idGSync)
}

// existeNv diz se o driver conhece a opção (e não só o valor padrão nosso).
func existeNv(id uint32) bool {
	n, err := abrirNvidia()
	if err != nil {
		return false
	}
	ok := false
	_ = n.sessao(func(s, p uintptr) error {
		b := novoBloco(id)
		c, err := n.ler(s, p, id, b)
		ok = err == nil && c == 0
		return nil
	})
	return ok
}

var numeroRTX = regexp.MustCompile(`RTX\s*(\d0)\d0`)

// geracaoRTX devolve 20, 30, 40, 50... ou 0 quando a placa não é RTX.
func geracaoRTX(nome string) int {
	m := numeroRTX.FindStringSubmatch(nome)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func opcional(i Item) Item { i.Opcional = true; return i }
