//go:build windows

package motor

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	baseRun = `Software\Microsoft\Windows\CurrentVersion\Run`
	baseR32 = `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`
	baseApr = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`
)

type Programa struct {
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	Origem  string `json:"origem"`
	Ligado  bool   `json:"ligado"`
	Travado bool   `json:"travado"`
	item    Item
}

// O Windows marca programa desativado no início com o primeiro byte ímpar; é o
// mesmo registro que o Gerenciador de Tarefas usa.
func inicioLigado(v valorReg) bool { return !v.Existe || len(v.Dados) == 0 || v.Dados[0]&1 == 0 }

func inicioDesligado() Estado {
	b := make([]byte, 12)
	b[0] = 3
	ft := windows.NsecToFiletime(time.Now().UnixNano())
	binary.LittleEndian.PutUint32(b[4:], ft.LowDateTime)
	binary.LittleEndian.PutUint32(b[8:], ft.HighDateTime)
	return js(valorReg{true, registry.BINARY, b})
}

func ProgramasNoInicio() []Programa {
	l := []Programa{}
	juntar := func(raiz registry.Key, apr, nome, origem, rotulo string) {
		r := &reg{raiz: raiz, caminho: baseApr + apr, nome: nome, igual: func(a, b valorReg) bool { return inicioLigado(a) == inicioLigado(b) }}
		e, err := r.Ler()
		if err != nil {
			return
		}
		var v valorReg
		_ = json.Unmarshal(e, &v)
		prefixo := "hkcu/"
		if raiz == registry.LOCAL_MACHINE {
			prefixo = "hklm/"
		}
		id := "inicio/" + prefixo + apr + "/" + nome
		l = append(l, Programa{id, rotulo, origem, inicioLigado(v), strings.EqualFold(nome, "SecurityHealth"),
			novoItem(id, r, inicioDesligado(), semValor)})
	}
	for _, f := range []struct {
		raiz    registry.Key
		caminho string
		apr     string
		origem  string
	}{
		{registry.CURRENT_USER, baseRun, "Run", "Só para você"},
		{registry.LOCAL_MACHINE, baseRun, "Run", "Todos os usuários"},
		{registry.LOCAL_MACHINE, baseR32, "Run32", "Todos os usuários"},
	} {
		k, err := registry.OpenKey(f.raiz, f.caminho, registry.QUERY_VALUE|registry.WOW64_64KEY)
		if err != nil {
			continue
		}
		nomes, _ := k.ReadValueNames(0)
		k.Close()
		for _, n := range nomes {
			if n != "" {
				juntar(f.raiz, f.apr, n, f.origem, n)
			}
		}
	}
	for _, p := range []struct {
		raiz   registry.Key
		pasta  string
		origem string
	}{
		{registry.CURRENT_USER, filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Startup`), "Só para você"},
		{registry.LOCAL_MACHINE, filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs\Startup`), "Todos os usuários"},
	} {
		arqs, _ := os.ReadDir(p.pasta)
		for _, a := range arqs {
			if a.IsDir() || strings.EqualFold(a.Name(), "desktop.ini") {
				continue
			}
			juntar(p.raiz, "StartupFolder", a.Name(), p.origem, strings.TrimSuffix(a.Name(), filepath.Ext(a.Name())))
		}
	}
	sort.SliceStable(l, func(i, j int) bool {
		if l[i].Ligado != l[j].Ligado {
			return l[i].Ligado
		}
		return strings.ToLower(l[i].Nome) < strings.ToLower(l[j].Nome)
	})
	return l
}
