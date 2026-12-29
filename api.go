//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/guilhermerodrigodesene-netizen/destrava/motor"
	"github.com/guilhermerodrigodesene-netizen/destrava/perfis"
	"golang.org/x/sys/windows/registry"
)

// Preenchidos na compilação (ver .github/workflows/compilar.yml).
var (
	Versao      = "0.0.0"
	Repositorio = "guilhermerodrigodesene-netizen/destrava"
)

type config struct {
	Modo   string `json:"modo"`
	VRR    bool   `json:"vrr"`
	Idioma string `json:"idioma,omitempty"` // vazio é português do Brasil
	Manual bool   `json:"manual,omitempty"` // não atualizar sozinho
}

type API struct {
	mu     sync.Mutex
	pasta  string
	copia  *motor.Copia
	perfil *perfis.Arquivo
	sis    motor.Sistema
	cfg    config
	nova   string

	instalaMu sync.Mutex
	instalada string // versão já trocada no disco

	telaMu    sync.Mutex
	telaVolta *time.Timer
	telaAntes func()
}

func NovaAPI() (*API, error) {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	a := &API{pasta: filepath.Join(base, "Destrava"), cfg: config{Modo: "equilibrado"}}
	var err error
	if a.copia, err = motor.AbrirCopia(a.pasta); err != nil {
		return nil, fmt.Errorf("não consegui abrir a cópia de segurança: %w", err)
	}
	if a.perfil, err = perfis.Ler(perfis.Embutido); err != nil {
		return nil, err
	}
	if b, err := os.ReadFile(a.arquivoPerfis()); err == nil {
		if p, err := perfis.Ler(b); err == nil && perfis.MaisNovo(a.perfil.Versao, p.Versao) {
			a.perfil = p
		}
	}
	novo := false
	if b, err := os.ReadFile(filepath.Join(a.pasta, "config.json")); err == nil {
		_ = json.Unmarshal(b, &a.cfg)
	} else {
		novo = true
	}
	if _, ok := a.perfil.Modos[a.cfg.Modo]; !ok {
		a.cfg.Modo = "equilibrado"
	}
	a.sis = motor.Detectar()
	if p := a.sis.Placa; novo && p != nil { // primeira vez: descobre sozinho
		a.cfg.VRR = p.Marca == "nvidia" && motor.GSyncLigado() || p.Marca == "amd" && motor.FreeSyncDisponivel()
	}
	return a, nil
}

func (a *API) arquivoPerfis() string { return filepath.Join(a.pasta, "perfis-baixados.json") }

type passo struct {
	ID       string `json:"id"`
	Grupo    string `json:"grupo"`
	Titulo   string `json:"titulo"`
	Explica  string `json:"explica"`
	Ganho    string `json:"ganho"`
	Aviso    string `json:"aviso,omitempty"`
	Atual    string `json:"atual"`
	Novo     string `json:"novo"`
	Feito    bool   `json:"feito"`
	Reinicia bool   `json:"reinicia"`
	Travado  string `json:"travado,omitempty"`
}

func descrever(l []*motor.Ajuste) []passo {
	r := []passo{}
	for _, x := range l {
		feito, err := x.Feito()
		if err != nil { // recurso que esta placa ou este Windows não tem
			continue
		}
		p := passo{ID: x.ID, Grupo: x.Grupo, Titulo: x.Titulo, Explica: x.Explica, Ganho: x.Ganho, Aviso: x.Aviso, Novo: x.Novo, Feito: feito, Reinicia: x.Reinicia}
		if x.Texto != nil {
			p.Atual = x.Texto()
		}
		if x.Travado != nil && !feito {
			p.Travado = x.Travado()
		}
		r = append(r, p)
	}
	return r
}

func (a *API) ajustes(modo string, vrr bool) ([]*motor.Ajuste, error) {
	m, ok := a.perfil.Modos[modo]
	if !ok {
		return nil, errors.New("modo desconhecido")
	}
	return motor.Otimizacoes(m, a.sis, vrr), nil
}

func (a *API) conhecidos() []*motor.Ajuste {
	var l []*motor.Ajuste
	for _, m := range a.perfil.Modos {
		l = append(l, motor.Otimizacoes(m, a.sis, true)...)
	}
	return append(append(l, motor.Avancados(a.sis)...), motor.AjustesDeEnergia(a.sis)...)
}

type resultado struct {
	ID   string `json:"id"`
	Erro string `json:"erro,omitempty"`
}

type entrada struct {
	Modo  string   `json:"modo"`
	VRR   bool     `json:"vrr"`
	IDs   []string `json:"ids"`
	ID    string   `json:"id"`
	Ligar bool     `json:"ligar"`
	Link  string   `json:"link"`
}

// Chamar atende os pedidos da interface. Só existem estes.
func (a *API) Chamar(metodo string, dados []byte) (any, error) {
	var e entrada
	if len(dados) > 0 {
		if err := json.Unmarshal(dados, &e); err != nil {
			return nil, err
		}
	}
	switch metodo {
	case "vivo":
		return nil, nil
	case "processos":
		return motor.MaisPesados(), nil
	case "fechar":
		return motor.Fechar(e.ID, e.Ligar)
	case "raiox":
		s := motor.Detectar()
		s.Placa = a.sis.Placa
		return motor.RaioX(s), nil
	case "atualizar":
		return a.atualizar(), nil
	case "instalar":
		return nil, a.instalar()
	case "manterTela":
		a.telaMu.Lock()
		defer a.telaMu.Unlock()
		return a.telaVolta != nil && a.telaVolta.Stop(), nil
	case "pontoRestauracao":
		return nil, pontoDeRestauracao()
	case "abrir":
		return nil, a.abrir(e.Link)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	switch metodo {
	case "inicio":
		return a.inicio(), nil
	case "plano":
		l, err := a.ajustes(e.Modo, e.VRR)
		if err != nil {
			return nil, err
		}
		a.cfg.Modo, a.cfg.VRR = e.Modo, e.VRR
		a.salvarConfig()
		return descrever(l), nil
	case "aplicar":
		return a.aplicar(e)
	case "avancado":
		return map[string]any{"ajustes": descrever(motor.Avancados(a.sis)), "programas": motor.ProgramasNoInicio()}, nil
	case "energia":
		p, m := motor.Planos(a.sis)
		return map[string]any{"planos": p, "motivo": m, "ajustes": descrever(motor.AjustesDeEnergia(a.sis))}, nil
	case "plano-energia":
		x := motor.AjusteDoPlano(e.ID)
		if x == nil {
			return nil, errors.New("plano desconhecido")
		}
		return nil, a.copia.Aplicar(x)
	case "alternar":
		for _, x := range append(motor.Avancados(a.sis), motor.AjustesDeEnergia(a.sis)...) {
			if x.ID == e.ID {
				if e.Ligar {
					return nil, a.copia.Aplicar(x)
				}
				return nil, a.copia.Reverter(x)
			}
		}
		return nil, errors.New("opção desconhecida")
	case "alternarInicio":
		x := motor.AjusteDoInicio(e.ID)
		if x == nil {
			return nil, errors.New("esse programa não está mais na inicialização")
		}
		if e.Ligar {
			return nil, a.copia.Reverter(x)
		}
		return nil, a.copia.Aplicar(x)
	case "idioma":
		if _, ok := paginasDeDrivers[e.ID]; !ok {
			return nil, errors.New("idioma desconhecido")
		}
		a.cfg.Idioma = e.ID
		a.salvarConfig()
		return nil, nil
	case "automatico":
		a.cfg.Manual = !e.Ligar
		a.salvarConfig()
		return nil, nil
	case "historico":
		return a.copia.Historico(), nil
	case "desfazer":
		achar := motor.Localizar(a.conhecidos())
		ids := []string{e.ID}
		if e.ID == "" {
			ids = nil
			for _, h := range a.copia.Historico() {
				ids = append(ids, h.ID)
			}
		}
		r := []resultado{}
		for _, id := range ids {
			x := resultado{ID: id}
			if err := a.copia.Desfazer(id, achar); err != nil {
				x.Erro = err.Error()
			}
			r = append(r, x)
		}
		a.sis.Monitor = motor.Detectar().Monitor
		return r, nil
	}
	return nil, errors.New("pedido desconhecido")
}

func (a *API) inicio() any {
	r := map[string]any{
		"versao": Versao, "perfis": a.perfil.Versao, "sistema": a.sis, "modo": a.cfg.Modo, "vrr": a.cfg.VRR, "idioma": a.cfg.Idioma,
		"banner": a.perfil.Banner, "nova": a.nova, "instalada": a.instalada, "automatico": !a.cfg.Manual, "antiCheats": motor.AntiCheats(),
	}
	if p := a.sis.Placa; p != nil {
		if d, ok := a.perfil.Drivers[p.Marca]; ok {
			info := map[string]any{"ultimo": d.Ultimo, "data": d.Data, "aviso": d.AvisoPara(p.Driver)}
			info["antigo"] = p.Driver != "" && perfis.Comparar(p.Driver, d.Ultimo) < 0
			r["driver"] = info
		}
	}
	return r
}

func (a *API) aplicar(e entrada) (any, error) {
	l, err := a.ajustes(e.Modo, e.VRR)
	if err != nil {
		return nil, err
	}
	querer := map[string]bool{}
	for _, id := range e.IDs {
		querer[id] = true
	}
	r := []resultado{}
	var telas []*motor.Ajuste
	reiniciar := false
	for _, x := range l {
		if !querer[x.ID] {
			continue
		}
		if f, err := x.Feito(); err == nil && f {
			continue
		}
		p := resultado{ID: x.ID}
		if err := a.copia.Aplicar(x); err != nil {
			p.Erro = err.Error()
		} else {
			reiniciar = reiniciar || x.Reinicia
			if len(x.ID) > 5 && x.ID[:5] == "tela-" {
				telas = append(telas, x)
			}
		}
		r = append(r, p)
	}
	if len(telas) > 0 {
		// Se ninguém confirmar que está vendo a imagem, volta sozinho.
		a.telaMu.Lock()
		if a.telaVolta != nil {
			a.telaVolta.Stop()
		}
		a.telaAntes = func() {
			for _, x := range telas {
				_ = a.copia.Reverter(x)
			}
		}
		a.telaVolta = time.AfterFunc(16*time.Second, a.telaAntes)
		a.telaMu.Unlock()
		a.sis.Monitor = motor.Detectar().Monitor
	}
	return map[string]any{"resultados": r, "confirmarTela": len(telas) > 0, "reiniciar": reiniciar}, nil
}

// encerrar espera o que está em andamento e, se a pessoa fechou sem confirmar a
// imagem do monitor, volta a frequência anterior.
func (a *API) encerrar() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.telaMu.Lock()
	defer a.telaMu.Unlock()
	if a.telaVolta != nil && a.telaVolta.Stop() {
		a.telaAntes()
	}
}

func (a *API) salvarConfig() {
	b, _ := json.Marshal(a.cfg)
	_ = os.WriteFile(filepath.Join(a.pasta, "config.json"), b, 0o644)
}

var cliente = &http.Client{Timeout: 10 * time.Second}

func baixar(u string, limite int64) ([]byte, error) {
	q, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", "Destrava/"+Versao)
	r, err := cliente.Do(q)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("resposta %d", r.StatusCode)
	}
	return io.ReadAll(io.LimitReader(r.Body, limite))
}

// atualizar busca perfis novos e avisa se há versão nova do programa. Sem
// internet, continua valendo o que veio dentro do .exe.
func (a *API) atualizar() any {
	mudou := false
	if b, err := baixar("https://raw.githubusercontent.com/"+Repositorio+"/main/perfis/perfis.json", 513*1024); err == nil {
		if p, err := perfis.Ler(b); err == nil {
			a.mu.Lock()
			if perfis.MaisNovo(a.perfil.Versao, p.Versao) {
				a.perfil, mudou = p, true
				_ = os.WriteFile(a.arquivoPerfis(), b, 0o644)
			}
			a.mu.Unlock()
		}
	}
	l, err := ultimaVersao()
	if err == nil && perfis.MaisNovo(Versao, l.versao) {
		a.mu.Lock()
		a.nova, mudou = l.versao, true
		a.mu.Unlock()
	}
	return map[string]bool{"mudou": mudou, "semResposta": err != nil}
}

// Página de drivers de cada marca, por idioma do programa.
var paginasDeDrivers = map[string][2]string{
	"pt": {"pt-br", "pt"}, "en": {"en-us", "en"}, "es": {"es-es", "es"},
	"fr": {"fr-fr", "fr"}, "de": {"de-de", "de"}, "it": {"it-it", "en"},
}

func (a *API) abrir(nome string) error {
	a.mu.Lock()
	pag, ok := paginasDeDrivers[a.cfg.Idioma]
	if !ok {
		pag = paginasDeDrivers["pt"]
	}
	links := map[string]string{
		"banner":     a.perfil.Banner.Link,
		"limpeza":    "ms-settings:storagesense",
		"drv-nvidia": "https://www.nvidia.com/" + pag[0] + "/drivers/",
		"drv-amd":    "https://www.amd.com/" + pag[1] + "/support/download/drivers.html",
	}
	a.mu.Unlock()
	l := links[nome]
	if l == "" {
		return errors.New("link desconhecido")
	}
	return abrirNoNavegador(l)
}

// O programa roda como administrador; pedindo ao Explorer, o navegador abre com
// as permissões normais da pessoa.
func abrirNoNavegador(l string) error {
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), l).Start()
}

func pontoDeRestauracao() error {
	ps := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
	c := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command",
		"$ErrorActionPreference='Stop'; Checkpoint-Computer -Description 'Antes do Destrava' -RestorePointType MODIFY_SETTINGS -WarningAction Stop")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := c.Run(); err != nil {
		return errors.New("o Windows não criou o ponto. Veja se a Proteção do Sistema está ligada; ele também só aceita um ponto por dia")
	}
	return nil
}

func webview2Instalado() bool {
	const id = `Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	for _, c := range []struct {
		k registry.Key
		p string
	}{{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\` + id}, {registry.LOCAL_MACHINE, `SOFTWARE\` + id}, {registry.CURRENT_USER, `Software\` + id}} {
		k, err := registry.OpenKey(c.k, c.p, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, _ := k.GetStringValue("pv")
		k.Close()
		if v != "" && v != "0.0.0.0" {
			return true
		}
	}
	return false
}
