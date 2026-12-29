//go:build windows

package motor

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	planoAlto   = "{8C5E7FDA-E8BF-4A96-9A85-A6E23A8C635C}"
	planoMaximo = "{E9A42B02-D5DF-448D-AA00-03F14749EB61}"
)

var (
	nomePlano     = powrprof.NewProc("PowerReadFriendlyName")
	duplicarPlano = powrprof.NewProc("PowerDuplicateScheme")
	lerAC         = powrprof.NewProc("PowerReadACValueIndex")
	gravarAC      = powrprof.NewProc("PowerWriteACValueIndex")
)

func planoExiste(g windows.GUID) bool {
	var n uint32
	c, _, _ := nomePlano.Call(0, uintptr(unsafe.Pointer(&g)), 0, 0, 0, uintptr(unsafe.Pointer(&n)))
	return (c == 0 || c == uintptr(windows.ERROR_MORE_DATA)) && n > 0
}

func planoAtual() (windows.GUID, error) {
	var p *windows.GUID
	if c, _, _ := lerPlano.Call(0, uintptr(unsafe.Pointer(&p))); c != 0 || p == nil {
		return windows.GUID{}, ErrIndisponivel
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(p)))
	return *p, nil
}

// trocaPlano guarda e troca só o plano ativo.
type trocaPlano struct{}

func (trocaPlano) Ler() (Estado, error) {
	g, err := planoAtual()
	if err != nil {
		return nil, err
	}
	return js(g.String()), nil
}

func (trocaPlano) Gravar(e Estado) error {
	var s string
	if err := json.Unmarshal(e, &s); err != nil {
		return err
	}
	g, err := windows.GUIDFromString(s)
	if err != nil {
		return err
	}
	if !planoExiste(g) {
		// O Windows esconde estes dois em muitos PCs; duplicar o modelo os traz de volta.
		if g != guid(planoAlto) && g != guid(planoMaximo) {
			return errors.New("o plano de energia anterior não existe mais")
		}
		destino := new(windows.GUID)
		*destino = g
		origem := g
		if c, _, _ := duplicarPlano.Call(0, uintptr(unsafe.Pointer(&origem)), uintptr(unsafe.Pointer(&destino))); c != 0 && !planoExiste(g) {
			return errors.New("este PC não oferece esse plano. Em muitos notebooks o fabricante só libera o Equilibrado")
		}
	}
	if c, _, _ := gravarPlano.Call(0, uintptr(unsafe.Pointer(&g))); c != 0 {
		return fmt.Errorf("não consegui trocar o plano de energia (código %d)", c)
	}
	return nil
}

func (trocaPlano) Igual(a, b Estado) bool { return strings.EqualFold(string(a), string(b)) }

var x3dDuplo = regexp.MustCompile(`(?i)ryzen 9 \d{4}X3D`)

type Plano struct {
	ID          string `json:"id"`
	Nome        string `json:"nome"`
	Explica     string `json:"explica"`
	Ativo       bool   `json:"ativo"`
	Recomendado bool   `json:"recomendado"`
}

// Planos lista os três planos que fazem sentido para jogos.
func Planos(s Sistema) ([]Plano, string) {
	atual, err := planoAtual()
	if err != nil {
		return nil, ""
	}
	motivo := "Num PC de mesa, o Alto desempenho deixa o processador sempre pronto. O FPS médio muda pouco; o que melhora são as quedas."
	melhor := "alto"
	switch {
	case x3dDuplo.MatchString(s.CPU):
		melhor, motivo = "equilibrado", fmt.Sprintf("Seu %s precisa do Equilibrado: é ele que manda o jogo para os núcleos com mais cache.", s.CPU)
	case s.Notebook:
		melhor, motivo = "equilibrado", "Em notebook, o Equilibrado evita calor à toa. O Alto desempenho só compensa na tomada e com boa ventilação."
	}
	l := []Plano{
		{ID: "equilibrado", Nome: "Equilibrado", Explica: "Sobe o processador quando o jogo pede e economiza no resto do tempo."},
		{ID: "alto", Nome: "Alto desempenho", Explica: "Processador sempre no ritmo alto. Gasta e esquenta mais, e o PC deixa de dormir sozinho."},
		{ID: "maximo", Nome: "Desempenho máximo", Explica: "Igual ao Alto desempenho, mas também não deixa os HDs comuns desligarem."},
	}
	conhecido := false
	for i := range l {
		l[i].Ativo = atual == guid(guidDoPlano[l[i].ID])
		l[i].Recomendado = l[i].ID == melhor
		conhecido = conhecido || l[i].Ativo
	}
	if !conhecido {
		motivo += " Hoje o PC usa um plano próprio, criado pelo fabricante ou por outro programa."
	}
	return l, motivo
}

var guidDoPlano = map[string]string{"equilibrado": planoEquilibrado, "alto": planoAlto, "maximo": planoMaximo}

func AjusteDoPlano(id string) *Ajuste {
	g, ok := guidDoPlano[id]
	if !ok {
		return nil
	}
	return &Ajuste{ID: "plano-energia", Titulo: "Plano de energia do Windows", Itens: []Item{
		novoItem("plano", trocaPlano{}, js(guid(g).String()), js(guid(planoEquilibrado).String()))}}
}

// valorPlano é uma opção dentro do plano ativo, só para uso na tomada.
type valorPlano struct{ grupo, opcao string }

type estadoValor struct {
	Plano string `json:"plano"`
	Valor uint32 `json:"valor"`
}

func (v valorPlano) Ler() (Estado, error) {
	p, err := planoAtual()
	if err != nil {
		return nil, err
	}
	g, o := guid(v.grupo), guid(v.opcao)
	var n uint32
	if c, _, _ := lerAC.Call(0, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&g)), uintptr(unsafe.Pointer(&o)), uintptr(unsafe.Pointer(&n))); c != 0 {
		return nil, ErrIndisponivel
	}
	return js(estadoValor{p.String(), n}), nil
}

func (v valorPlano) Gravar(e Estado) error {
	var x estadoValor
	if err := json.Unmarshal(e, &x); err != nil {
		return err
	}
	atual, err := planoAtual()
	if err != nil {
		return err
	}
	p := atual
	if x.Plano != "" { // volta no plano em que foi mudado
		if p = guid(x.Plano); !planoExiste(p) {
			return nil
		}
	}
	g, o := guid(v.grupo), guid(v.opcao)
	if c, _, _ := gravarAC.Call(0, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&g)), uintptr(unsafe.Pointer(&o)), uintptr(x.Valor)); c != 0 {
		return fmt.Errorf("o Windows não aceitou a opção de energia (código %d)", c)
	}
	gravarPlano.Call(0, uintptr(unsafe.Pointer(&atual))) // reaplica para valer agora
	return nil
}

func (valorPlano) Igual(a, b Estado) bool {
	var x, y estadoValor
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && x.Valor == y.Valor
}

// AjustesDeEnergia são as opções finas da aba Energia.
func AjustesDeEnergia(s Sistema) []*Ajuste {
	op := func(id, titulo, ganho, explica, grupo, opcao string, alvo, padrao uint32) *Ajuste {
		return simples(id, "Opções do plano, com o PC na tomada", titulo, ganho, explica,
			novoItem("valor/"+opcao, valorPlano{grupo, opcao}, js(estadoValor{Valor: alvo}), js(estadoValor{Valor: padrao})))
	}
	l := []*Ajuste{
		op("en-pcie", "Não economizar energia na placa de vídeo", "medio", "Mantém a ligação PCI Express entre a placa e o processador sempre acordada.",
			"{501A4D13-42AF-4429-9FD1-A8218C268E20}", "{EE12F906-D277-404B-B6DA-E5FA1A576DF5}", 0, 1),
		op("en-usb", "Não desligar portas USB paradas", "medio", "Evita que mouse, teclado, headset ou controle demorem a responder depois de um tempo parados.",
			"{2A737441-1930-4402-8D77-B2BEBBA308A3}", "{48E6B7A6-50F5-4782-A5D4-53BB8F07E226}", 0, 1),
		op("en-disco", "Não desligar o disco", "baixo", "Evita a travada de quando um HD comum acorda no meio do jogo. Com SSD não muda nada.",
			"{0012EE47-9041-4B5D-9B77-535FBA8B1442}", "{6738E2C4-E8A5-4A42-B16A-E040E769756E}", 0, 1200),
	}
	if s.Notebook {
		a := simples("en-limite", "Opções do plano, com o PC na tomada", "Não frear programas para economizar", "medio",
			"Impede o Windows de segurar o processador em programas que ele julga menos importantes.",
			itemReg(hklm(`SYSTEM\CurrentControlSet\Control\Power\PowerThrottling`, "PowerThrottlingOff", dw(0)), dw(1), semValor))
		a.Aviso, a.Reinicia = "A bateria dura menos.", true
		l = append(l, a)
	}
	return l
}
