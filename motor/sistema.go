//go:build windows

package motor

import (
	"os"
	"strings"
	"unsafe"

	"github.com/guilhermerodrigodesene-netizen/destrava/perfis"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type Placa struct {
	Marca  string `json:"marca"` // nvidia, amd, intel, outra
	Nome   string `json:"nome"`
	Driver string `json:"driver"`
	MB     uint64 `json:"mb"`
}

type Sistema struct {
	Placas   []Placa        `json:"placas"`
	Placa    *Placa         `json:"placa"`
	Monitor  *Monitor       `json:"monitor"`
	Windows  string         `json:"windows"`
	Build    uint32         `json:"build"`
	Notebook bool           `json:"notebook"`
	Tomada   bool           `json:"tomada"`
	CPU      string         `json:"cpu"`
	RAMGB    uint64         `json:"ramGb"`
	Memoria  perfis.Memoria `json:"memoria"`
}

const classeVideo = "{4d36e968-e325-11ce-bfc1-08002be10318}"

func marcaDe(id string) string {
	id = strings.ToUpper(id)
	switch {
	case strings.Contains(id, "VEN_10DE"):
		return "nvidia"
	case strings.Contains(id, "VEN_1002"):
		return "amd"
	case strings.Contains(id, "VEN_8086"):
		return "intel"
	}
	return "outra"
}

// placas lista só o que está instalado agora, sem restos de placas antigas.
func placas() []Placa {
	g := guid("{4D36E968-E325-11CE-BFC1-08002BE10318}")
	h, err := windows.SetupDiGetClassDevsEx(&g, "", 0, windows.DIGCF_PRESENT, 0, "")
	if err != nil {
		return nil
	}
	defer h.Close()
	var l []Placa
	for i := 0; i < 32; i++ {
		d, err := h.EnumDeviceInfo(i)
		if err != nil {
			break
		}
		id, err := h.DeviceInstanceID(d)
		if err != nil || !strings.HasPrefix(strings.ToUpper(id), "PCI\\") {
			continue
		}
		chave, _ := h.DeviceRegistryProperty(d, windows.SPDRP_DRIVER)
		sub, _ := chave.(string)
		p := Placa{Marca: marcaDe(id)}
		if sub != "" {
			c := `SYSTEM\CurrentControlSet\Control\Class\` + sub
			p.Nome = regTexto(registry.LOCAL_MACHINE, c, "DriverDesc")
			v := regTexto(registry.LOCAL_MACHINE, c, "DriverVersion")
			switch p.Marca {
			case "nvidia":
				p.Driver = perfis.VersaoNvidia(v)
			case "amd":
				if p.Driver = regTexto(registry.LOCAL_MACHINE, c, "RadeonSoftwareVersion"); p.Driver == "" {
					p.Driver = v
				}
			default:
				p.Driver = v
			}
			if k, err := registry.OpenKey(registry.LOCAL_MACHINE, c, registry.QUERY_VALUE); err == nil {
				if n, _, err := k.GetIntegerValue("HardwareInformation.qwMemorySize"); err == nil {
					p.MB = n >> 20
				}
				k.Close()
			}
		}
		if p.Nome == "" {
			n, _ := h.DeviceRegistryProperty(d, windows.SPDRP_DEVICEDESC)
			p.Nome, _ = n.(string)
		}
		l = append(l, p)
	}
	return l
}

func escolher(l []Placa) *Placa {
	peso := map[string]int{"nvidia": 3, "amd": 2, "intel": 1}
	var m *Placa
	for i := range l {
		p := &l[i]
		if m == nil || p.MB > m.MB && peso[p.Marca] > 1 || p.MB == m.MB && peso[p.Marca] > peso[m.Marca] || peso[m.Marca] < 2 && peso[p.Marca] > peso[m.Marca] {
			m = p
		}
	}
	return m
}

func Detectar() Sistema {
	v := windows.RtlGetVersion()
	nome := "Windows 10"
	if v.BuildNumber >= 22000 {
		nome = "Windows 11"
	}
	const cv = `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	if d := regTexto(registry.LOCAL_MACHINE, cv, "DisplayVersion"); d != "" {
		nome += " " + d
	}
	s := Sistema{Placas: placas(), Monitor: principal(), Windows: nome, Build: v.BuildNumber}
	s.Placa = escolher(s.Placas)
	s.Notebook, s.Tomada = temBateria()
	s.CPU = strings.Join(strings.Fields(regTexto(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString")), " ")
	var kb uint64
	if r, _, _ := kernel32.NewProc("GetPhysicallyInstalledSystemMemory").Call(uintptr(unsafe.Pointer(&kb))); r != 0 {
		s.RAMGB = kb >> 20
	}
	const rsmb = 0x52534D42
	tabela := kernel32.NewProc("GetSystemFirmwareTable")
	if n, _, _ := tabela.Call(rsmb, 0, 0, 0); n > 8 && n < 1<<20 {
		b := make([]byte, n)
		if r, _, _ := tabela.Call(rsmb, 0, uintptr(unsafe.Pointer(&b[0])), n); r > 0 && r <= n {
			s.Memoria = perfis.LerSMBIOS(b[:r])
		}
	}
	return s
}

func livreNoDisco() uint64 {
	d := os.Getenv("SystemDrive")
	if d == "" {
		d = "C:"
	}
	p, _ := windows.UTF16PtrFromString(d + `\`)
	var n uint64
	if windows.GetDiskFreeSpaceEx(p, &n, nil, nil) != nil {
		return 0
	}
	return n >> 30
}

// AntiCheats devolve os anti-cheats instalados que podem exigir a Integridade
// de Memória ligada.
func AntiCheats() []string {
	var l []string
	for _, a := range []struct {
		nome     string
		servicos []string
	}{
		{"Riot Vanguard (Valorant e LoL)", []string{"vgc", "vgk"}},
		{"FACEIT", []string{"FACEITService", "FACEIT"}},
		{"EA Javelin (Battlefield e EA FC)", []string{"EAAntiCheatService", "EAAntiCheat"}},
	} {
		for _, s := range a.servicos {
			if existeServico(s) {
				l = append(l, a.nome)
				break
			}
		}
	}
	return l
}

// integridadeRodando pergunta ao Windows se a proteção está ativa agora.
func integridadeRodando() bool {
	v := struct{ Tam, Opcoes uint32 }{Tam: 8}
	const infoIntegridade = 103
	if windows.NtQuerySystemInformation(infoIntegridade, unsafe.Pointer(&v), 8, nil) != nil {
		return false
	}
	return v.Opcoes&0x400 != 0
}
