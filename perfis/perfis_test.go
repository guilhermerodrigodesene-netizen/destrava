package perfis

import (
	"strings"
	"testing"
)

func TestEmbutidoValido(t *testing.T) {
	a, err := Ler(Embutido)
	if err != nil {
		t.Fatal(err)
	}
	if !LinkPermitido(a.Banner.Link) {
		t.Fatal("banner sem link válido")
	}
}

func TestRecusaConteudoForaDaLista(t *testing.T) {
	b := string(Embutido)
	for _, troca := range [][2]string{
		{`"latencia": "ligada"`, `"latencia": "0xFFFF"`},
		{`"latencia": "ligada"`, `"registro": "HKLM"`},
		{`https://nerdraiz.com.br`, `https://nerdraiz.com.br.golpe.com`},
		{`"esquema": 1`, `"esquema": 2`},
	} {
		x := strings.Replace(b, troca[0], troca[1], 1)
		if x == b {
			t.Fatalf("trecho %q não existe mais no perfis.json", troca[0])
		}
		if _, err := Ler([]byte(x)); err == nil {
			t.Errorf("aceitou %q", troca[1])
		}
	}
}

func TestLinks(t *testing.T) {
	for l, ok := range map[string]bool{
		"https://nerdraiz.com.br/#/games":     true,
		"http://nerdraiz.com.br":              false,
		"https://nerdraiz.com.br@golpe.com":   false,
		"https://nerdraiz.com.br:8443":        false,
		"file:///C:/Windows/System32/cmd.exe": false,
	} {
		if LinkPermitido(l) != ok {
			t.Errorf("%s", l)
		}
	}
}

func TestVersaoNvidia(t *testing.T) {
	for w, q := range map[string]string{"32.0.16.2147": "621.47", "31.0.15.3699": "536.99", "1.2": "", "": ""} {
		if g := VersaoNvidia(w); g != q {
			t.Errorf("%s: %s, queria %s", w, g, q)
		}
	}
}

func TestAviso(t *testing.T) {
	d := Driver{Avisos: []Aviso{{De: "621.01", Ate: "621.47"}}}
	for v, tem := range map[string]bool{"617.42": false, "621.01": true, "621.47": true, "621.50": false, "": false} {
		if (d.AvisoPara(v) != nil) != tem {
			t.Errorf("%s", v)
		}
	}
	if !MaisNovo("2026.12.29", "2026.12.29.2") || MaisNovo("2026.12.29", "2026.12.3") {
		t.Error("ordem das versões")
	}
}

func TestLimite(t *testing.T) {
	for hz, q := range map[int]int{30: 0, 60: 59, 144: 138, 165: 157, 240: 224} {
		if g := LimiteFPS(hz); g != q {
			t.Errorf("%d Hz: %d, queria %d", hz, g, q)
		}
	}
}
