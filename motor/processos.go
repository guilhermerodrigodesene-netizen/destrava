//go:build windows

package motor

import (
	"errors"
	"os"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Peso struct {
	Nome  string  `json:"nome"`
	CPU   float64 `json:"cpu"`
	MB    uint64  `json:"mb"`
	Dica  string  `json:"dica,omitempty"`
	Fecha bool    `json:"fecha"`
}

// Programas que costumam atrapalhar jogos, mesmo usando pouco processador.
var dicas = map[string]string{
	"discord":              "Desligue a sobreposição e a aceleração de hardware nas configurações dele.",
	"icue":                 "Programa de luzes RGB. Consulta sensores o tempo todo e pode causar engasgos.",
	"signalrgb":            "Programa de luzes RGB. Consulta sensores o tempo todo e pode causar engasgos.",
	"openrgb":              "Programa de luzes RGB. Pode causar engasgos.",
	"armourycrate.service": "Programa da ASUS para luzes e ventoinhas. Pode causar engasgos.",
	"armourycrate":         "Programa da ASUS para luzes e ventoinhas. Pode causar engasgos.",
	"msi.centralserver":    "Programa da MSI. Consulta sensores o tempo todo.",
	"razer synapse":        "Programa da Razer. Salve o perfil no mouse e feche.",
	"razerappengine":       "Programa da Razer. Salve o perfil no mouse e feche.",
	"wallpaper64":          "Papel de parede animado. Usa a placa de vídeo; ligue a pausa durante jogos.",
	"wallpaper32":          "Papel de parede animado. Usa a placa de vídeo; ligue a pausa durante jogos.",
	"overwolf":             "Sobreposição de jogos. Entra dentro do jogo e pode derrubar o FPS.",
	"medal":                "Grava seus jogos o tempo todo.",
	"rtss":                 "Contador do Afterburner. Leve, mas alguns anti-cheats reclamam.",
	"obs64":                "Se não estiver gravando, feche.",
	"onedrive":             "Pause a sincronização enquanto joga.",
	"googledrivefs":        "Pause a sincronização enquanto joga.",
	"dropbox":              "Pause a sincronização enquanto joga.",
	"chrome":               "Feche as abas ou o navegador antes de jogar.",
	"msedge":               "Feche as abas ou o navegador antes de jogar.",
	"firefox":              "Feche as abas ou o navegador antes de jogar.",
	"opera":                "Feche as abas ou o navegador antes de jogar.",
	"brave":                "Feche as abas ou o navegador antes de jogar.",
}

// podeFechar evita oferecer partes do Windows, drivers, antivírus e anti-cheats.
func podeFechar(id uint32) bool {
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(p)
	b := make([]uint16, 1024)
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(p, 0, &b[0], &n) != nil {
		return false
	}
	c := strings.ToLower(windows.UTF16ToString(b[:n]))
	for _, x := range []string{strings.ToLower(os.Getenv("SystemRoot")) + `\`, "windows defender", "nvidia corporation", `\amd\`, "realtek", "riot vanguard", "faceit ac", "easyanticheat", "battleye", "anticheat", "kaspersky", "avast", "avg", "bitdefender", "eset", "mcafee", "norton", "malwarebytes", `\claude`} {
		if x != `\` && strings.Contains(c, x) {
			return false
		}
	}
	return true
}

// Fechar encerra um programa pelo nome. Primeiro pede com educação; com forcar,
// encerra na hora e o que não foi salvo se perde.
func Fechar(nome string, forcar bool) (aindaAberto bool, err error) {
	ids := map[uint32]bool{}
	for id, x := range fotografar() {
		if semExe(x.nome) == nome {
			if !podeFechar(id) {
				return true, errors.New("esse programa faz parte do sistema ou da proteção do PC, então não fecho")
			}
			ids[id] = true
		}
	}
	if len(ids) == 0 {
		return false, nil
	}
	if forcar {
		for id := range ids {
			if p, e := windows.OpenProcess(windows.PROCESS_TERMINATE, false, id); e == nil {
				_ = windows.TerminateProcess(p, 0)
				windows.CloseHandle(p)
			}
		}
	} else {
		const fechar = 0x0010 // WM_CLOSE
		postar := user32.NewProc("PostMessageW")
		visivel := user32.NewProc("IsWindowVisible")
		cb := syscall.NewCallback(func(h, _ uintptr) uintptr {
			var id uint32
			_, _ = windows.GetWindowThreadProcessId(windows.HWND(h), &id)
			if v, _, _ := visivel.Call(h); ids[id] && v != 0 {
				postar.Call(h, fechar, 0, 0)
			}
			return 1
		})
		user32.NewProc("EnumWindows").Call(cb, 0)
	}
	for i := 0; i < 12; i++ {
		time.Sleep(250 * time.Millisecond)
		sobra := false
		for id := range fotografar() {
			sobra = sobra || ids[id]
		}
		if !sobra {
			return false, nil
		}
	}
	return true, nil
}

func semExe(n string) string { return strings.TrimSuffix(strings.TrimSuffix(n, ".exe"), ".EXE") }

type tempoProc struct {
	nome string
	t    uint64
	mb   uint64
}

var memProc = kernel32.NewProc("K32GetProcessMemoryInfo")

func fotografar() map[uint32]tempoProc {
	m := map[uint32]tempoProc{}
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return m
	}
	defer windows.CloseHandle(h)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		if e.ProcessID < 5 || e.ProcessID == uint32(os.Getpid()) || e.ParentProcessID == uint32(os.Getpid()) {
			continue
		}
		p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, e.ProcessID)
		if err != nil {
			continue
		}
		var a, b, k, u windows.Filetime
		if windows.GetProcessTimes(p, &a, &b, &k, &u) == nil {
			t := func(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
			var mem struct {
				Tam, Falhas uint32
				V           [8]uintptr
			}
			mem.Tam = uint32(unsafe.Sizeof(mem))
			memProc.Call(uintptr(p), uintptr(unsafe.Pointer(&mem)), uintptr(mem.Tam))
			m[e.ProcessID] = tempoProc{windows.UTF16ToString(e.ExeFile[:]), t(k) + t(u), uint64(mem.V[1]) >> 20}
		}
		windows.CloseHandle(p)
	}
	return m
}

// MaisPesados mede por pouco mais de um segundo quem está usando o processador.
func MaisPesados() []Peso {
	a, ini := fotografar(), time.Now()
	time.Sleep(1200 * time.Millisecond)
	b, d := fotografar(), time.Since(ini)
	soma := map[string]*Peso{}
	for id, x := range b {
		n := semExe(x.nome)
		p := soma[n]
		if p == nil {
			p = &Peso{Nome: n, Dica: dicas[strings.ToLower(n)], Fecha: podeFechar(id)}
			soma[n] = p
		}
		p.MB += x.mb
		if y, ok := a[id]; ok && y.nome == x.nome && x.t >= y.t {
			p.CPU += float64(x.t-y.t) / float64(d.Nanoseconds()/100) / float64(runtime.NumCPU()) * 100
		}
	}
	l := []Peso{}
	for _, p := range soma {
		if p.CPU >= 1 || p.MB >= 600 || p.Dica != "" {
			l = append(l, *p)
		}
	}
	sort.Slice(l, func(i, j int) bool {
		if l[i].CPU != l[j].CPU {
			return l[i].CPU > l[j].CPU
		}
		return l[i].MB > l[j].MB
	})
	if len(l) > 10 {
		l = l[:10]
	}
	return l
}
