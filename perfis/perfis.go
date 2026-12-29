// Package perfis lê e valida o arquivo perfis.json, que diz o que cada modo
// ajusta e quais versões de driver têm problema conhecido.
//
// O arquivo pode vir da internet, por isso ele nunca escolhe livremente o que
// gravar no PC: só aceita as chaves e os valores listados em permitidos.
package perfis

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

//go:embed perfis.json
var Embutido []byte

const Esquema = 1

type Aviso struct {
	De       string `json:"de"`
	Ate      string `json:"ate"`
	Texto    string `json:"texto"`
	Sugestao string `json:"sugestao,omitempty"`
	Fonte    string `json:"fonte,omitempty"`
}

type Driver struct {
	Ultimo string  `json:"ultimo"`
	Data   string  `json:"data"`
	Avisos []Aviso `json:"avisos"`
}

type Modo struct {
	Nvidia  map[string]string `json:"nvidia"`
	AMD     map[string]string `json:"amd"`
	Windows map[string]string `json:"windows"`
}

type Banner struct {
	Texto string `json:"texto"`
	Botao string `json:"botao"`
	Link  string `json:"link"`
}

type Arquivo struct {
	Esquema int               `json:"esquema"`
	Versao  string            `json:"versao"`
	Drivers map[string]Driver `json:"drivers"`
	Modos   map[string]Modo   `json:"modos"`
	Banner  Banner            `json:"banner"`
}

var permitidos = map[string]map[string][]string{
	"nvidia": {
		"latencia":    {"padrao", "ligada", "ultra"},
		"energia":     {"normal", "maxima"},
		"textura":     {"qualidade", "desempenho", "alto_desempenho", "alta_qualidade"},
		"vsync":       {"jogo", "desligado", "auto"},
		"limite_fps":  {"desligado", "auto"},
		"cache_disco": {"padrao", "ilimitado"},
		"dlss":        {"melhor", "jogo"},
		"mov_suave":   {"desligado"},
		"filtros_rtx": {"desligado"},
		"forcados":    {"jogo"},
	},
	"amd": {
		"antilag":       {"ligado", "desligado"},
		"chill":         {"ligado", "desligado"},
		"boost":         {"ligado", "desligado"},
		"enhanced_sync": {"ligado", "desligado"},
		"rsr":           {"ligado", "desligado"},
		"fsr":           {"ligado", "desligado"},
		"fsr_quadros":   {"ligado", "desligado"},
		"suavizacao":    {"jogo"},
		"afmf":          {"ligado", "desligado"},
		"mlaa":          {"desligado"},
		"anisotropico":  {"jogo"},
		"tesselacao":    {"amd"},
		"vsync":         {"jogo", "desligado", "auto"},
		"limite_fps":    {"desligado", "auto"},
	},
	"windows": {
		"modo_jogo":       {"ligado"},
		"gravacao":        {"desligado"},
		"hags":            {"ligado"},
		"janela":          {"ligado"},
		"frequencia_tela": {"maxima"},
		"energia":         {"desempenho"},
	},
}

var nomesDeModo = []string{"competitivo", "equilibrado", "qualidade"}

func contem(l []string, v string) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

// LinkPermitido limita os endereços que o programa aceita abrir no navegador.
func LinkPermitido(l string) bool {
	u, err := url.Parse(l)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "nerdraiz.com.br" || h == "www.nerdraiz.com.br"
}

func Ler(b []byte) (*Arquivo, error) {
	if len(b) > 512*1024 {
		return nil, errors.New("arquivo de perfis grande demais")
	}
	var a Arquivo
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, fmt.Errorf("arquivo de perfis inválido: %w", err)
	}
	if a.Esquema != Esquema {
		return nil, fmt.Errorf("formato de perfis %d não é suportado por esta versão", a.Esquema)
	}
	if a.Versao == "" {
		return nil, errors.New("arquivo de perfis sem versão")
	}
	for _, n := range nomesDeModo {
		m, ok := a.Modos[n]
		if !ok {
			return nil, fmt.Errorf("falta o modo %q", n)
		}
		for area, valores := range map[string]map[string]string{"nvidia": m.Nvidia, "amd": m.AMD, "windows": m.Windows} {
			for k, v := range valores {
				aceitos, existe := permitidos[area][k]
				if !existe {
					return nil, fmt.Errorf("%s: ajuste %q desconhecido em %s", n, k, area)
				}
				if !contem(aceitos, v) {
					return nil, fmt.Errorf("%s: valor %q não permitido para %s/%s", n, v, area, k)
				}
			}
		}
	}
	if len(a.Modos) != len(nomesDeModo) {
		return nil, errors.New("há modos desconhecidos no arquivo de perfis")
	}
	if a.Banner.Link != "" && !LinkPermitido(a.Banner.Link) {
		return nil, errors.New("link do banner fora do site permitido")
	}
	return &a, nil
}

// MaisNovo diz se a versão (AAAA.MM.DD[.N]) de b é maior que a de a.
func MaisNovo(a, b string) bool { return Comparar(b, a) > 0 }

// Comparar compara versões numéricas separadas por ponto.
func Comparar(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// AvisoPara devolve o problema conhecido que vale para a versão instalada.
func (d Driver) AvisoPara(versao string) *Aviso {
	if versao == "" {
		return nil
	}
	for i := range d.Avisos {
		a := &d.Avisos[i]
		if Comparar(versao, a.De) >= 0 && Comparar(versao, a.Ate) <= 0 {
			return a
		}
	}
	return nil
}

// VersaoNvidia converte a versão do Windows (32.0.16.2147) na versão que a
// NVIDIA mostra ao público (621.47): são os cinco últimos dígitos.
func VersaoNvidia(windows string) string {
	d := strings.ReplaceAll(windows, ".", "")
	if len(d) < 5 {
		return ""
	}
	d = d[len(d)-5:]
	if _, err := strconv.Atoi(d); err != nil {
		return ""
	}
	return strings.TrimLeft(d[:3], "0") + "." + d[3:]
}

// LimiteFPS devolve o limite um pouco abaixo da frequência do monitor, para o
// jogo não sair da faixa do G-Sync/FreeSync.
func LimiteFPS(hz int) int {
	if hz < 48 {
		return 0
	}
	return hz - (hz*hz+3599)/3600
}
