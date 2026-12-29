//go:build windows

package motor

import (
	"os"
	"runtime"
	"sort"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Peso struct {
	Nome string  `json:"nome"`
	CPU  float64 `json:"cpu"`
	MB   uint64  `json:"mb"`
}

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
		n := strings.TrimSuffix(strings.TrimSuffix(x.nome, ".exe"), ".EXE")
		p := soma[n]
		if p == nil {
			p = &Peso{Nome: n}
			soma[n] = p
		}
		p.MB += x.mb
		if y, ok := a[id]; ok && y.nome == x.nome && x.t >= y.t {
			p.CPU += float64(x.t-y.t) / float64(d.Nanoseconds()/100) / float64(runtime.NumCPU()) * 100
		}
	}
	l := []Peso{}
	for _, p := range soma {
		if p.CPU >= 1 || p.MB >= 600 {
			l = append(l, *p)
		}
	}
	sort.Slice(l, func(i, j int) bool {
		if l[i].CPU != l[j].CPU {
			return l[i].CPU > l[j].CPU
		}
		return l[i].MB > l[j].MB
	})
	if len(l) > 6 {
		l = l[:6]
	}
	return l
}
