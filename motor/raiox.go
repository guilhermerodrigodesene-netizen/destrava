//go:build windows

package motor

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Exame é um item do Raio-X: o que o programa viu e o que a pessoa pode fazer.
type Exame struct {
	Titulo   string `json:"titulo"`
	Situacao string `json:"situacao"` // bom, atencao, info
	Achou    string `json:"achou"`
	Faca     string `json:"faca,omitempty"`
}

type dadosNVML struct {
	bar1MB, vramMB    uint64
	faixas, faixasMax uint32
	temperatura       uint32
}

// lerNVML usa a biblioteca de monitoramento que vem com o driver da NVIDIA.
func lerNVML() (*dadosNVML, bool) {
	h, err := windows.LoadLibraryEx("nvml.dll", 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil, false
	}
	f := func(nome string) uintptr { p, _ := windows.GetProcAddress(h, nome); return p }
	ini, dev, mem, bar, fim := f("nvmlInit_v2"), f("nvmlDeviceGetHandleByIndex_v2"), f("nvmlDeviceGetMemoryInfo"), f("nvmlDeviceGetBAR1MemoryInfo"), f("nvmlShutdown")
	if ini == 0 || dev == 0 || mem == 0 || bar == 0 || fim == 0 {
		return nil, false
	}
	if c, _, _ := syscall.SyscallN(ini); uint32(c) != 0 {
		return nil, false
	}
	defer syscall.SyscallN(fim)
	d := new(uintptr)
	if c, _, _ := syscall.SyscallN(dev, 0, uintptr(unsafe.Pointer(d))); uint32(c) != 0 {
		return nil, false
	}
	m, b := new([3]uint64), new([3]uint64) // total, livre, usado
	c1, _, _ := syscall.SyscallN(mem, *d, uintptr(unsafe.Pointer(m)))
	c2, _, _ := syscall.SyscallN(bar, *d, uintptr(unsafe.Pointer(b)))
	if uint32(c1) != 0 || uint32(c2) != 0 {
		return nil, false
	}
	r := &dadosNVML{bar1MB: b[0] >> 20, vramMB: m[0] >> 20}
	num := func(nome string, extra ...uintptr) uint32 {
		p := f(nome)
		if p == 0 {
			return 0
		}
		n := new(uint32)
		if c, _, _ := syscall.SyscallN(p, append(append([]uintptr{*d}, extra...), uintptr(unsafe.Pointer(n)))...); uint32(c) != 0 {
			return 0
		}
		return *n
	}
	r.faixas, r.faixasMax = num("nvmlDeviceGetCurrPcieLinkWidth"), num("nvmlDeviceGetMaxPcieLinkWidth")
	r.temperatura = num("nvmlDeviceGetTemperature", 0)
	return r, true
}

// sam lê o Smart Access Memory (o Resizable BAR da AMD).
func sam() (ligado, existe bool) {
	x, err := abrirAMD()
	if err != nil || x.ajuste.p == 0 {
		return false, false
	}
	amdMu.Lock()
	defer amdMu.Unlock()
	var o objeto
	if !passou(x.ajuste.chamar(posSAM, x.gpu.p, uintptr(unsafe.Pointer(&o.p)))) || o.p == 0 {
		return false, false
	}
	defer o.soltar()
	var tem, on byte
	if !passou(o.chamar(3, uintptr(unsafe.Pointer(&tem)))) || tem == 0 || !passou(o.chamar(4, uintptr(unsafe.Pointer(&on)))) {
		return false, false
	}
	return on != 0, true
}

// placaDaTela diz qual placa está ligada ao monitor principal.
func placaDaTela() string {
	for i := uint32(0); i < 16; i++ {
		var d dispositivo
		d.Tam = uint32(unsafe.Sizeof(d))
		if r, _, _ := enumDispositivo.Call(0, uintptr(i), uintptr(unsafe.Pointer(&d)), 0); r == 0 {
			break
		}
		if d.Estado&4 != 0 {
			return windows.UTF16ToString(d.ID[:])
		}
	}
	return ""
}

// discoComum diz se a unidade do Windows é um HD com partes móveis.
func discoComum() (hd, ok bool) {
	u := os.Getenv("SystemDrive")
	if u == "" {
		u = "C:"
	}
	p, _ := windows.UTF16PtrFromString(`\\.\` + u)
	h, err := windows.CreateFile(p, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return false, false
	}
	defer windows.CloseHandle(h)
	q := struct {
		Prop, Tipo uint32
		_          [4]byte
	}{Prop: 7} // StorageDeviceSeekPenaltyProperty
	var r struct {
		Versao, Tam uint32
		Penalidade  byte
		_           [3]byte
	}
	var n uint32
	const consulta = 0x2D1400
	if windows.DeviceIoControl(h, consulta, (*byte)(unsafe.Pointer(&q)), 12, (*byte)(unsafe.Pointer(&r)), uint32(unsafe.Sizeof(r)), &n, nil) != nil || n < 9 {
		return false, false
	}
	return r.Penalidade != 0, true
}

func RaioX(s Sistema) []Exame {
	l := []Exame{}
	add := func(bom bool, titulo, achou, faca string) {
		e := Exame{Titulo: titulo, Situacao: "bom", Achou: achou}
		if !bom {
			e.Situacao, e.Faca = "atencao", faca
		}
		l = append(l, e)
	}
	if m := s.Monitor; m != nil && m.Hz > 0 {
		add(m.HzMax <= m.Hz, "Frequência do monitor", fmt.Sprintf("Rodando a %d Hz, de %d possíveis nesta resolução.", m.Hz, m.HzMax), "Use o ajuste \"Frequência do monitor\" na aba Otimizar.")
	}
	if p := s.Placa; p != nil && !s.Notebook && (p.Marca == "nvidia" || p.Marca == "amd") {
		if id := placaDaTela(); strings.Contains(strings.ToUpper(id), "VEN_") {
			add(marcaDe(id) == p.Marca, "Cabo do monitor", map[bool]string{true: "O monitor está ligado na placa de vídeo certa.", false: "O monitor principal parece ligado no vídeo da placa-mãe."}[marcaDe(id) == p.Marca],
				fmt.Sprintf("Passe o cabo para uma das saídas da %s. Ligado na placa-mãe, o jogo perde muito FPS.", p.Nome))
		}
		if p.Marca == "nvidia" {
			if d, ok := lerNVML(); ok {
				if d.vramMB > 0 && d.bar1MB > 0 {
					add(d.bar1MB*10 >= d.vramMB*9, "Resizable BAR", map[bool]string{true: "Ligado. O processador enxerga toda a memória da placa.", false: "Desligado. O processador só enxerga a memória da placa aos pedaços."}[d.bar1MB*10 >= d.vramMB*9],
						"Na BIOS da placa-mãe, ligue \"Above 4G Decoding\" e \"Re-Size BAR\". Exige RTX 30 ou mais nova.")
				}
				if d.faixas > 0 && d.faixasMax > 0 {
					add(d.faixas >= d.faixasMax, "Encaixe da placa de vídeo", fmt.Sprintf("Usando %d de %d faixas do PCI Express.", d.faixas, d.faixasMax),
						"Desligue o PC e confira se a placa está bem encaixada e no primeiro encaixe, o mais perto do processador.")
				}
				if d.temperatura > 0 {
					add(d.temperatura < 85, "Temperatura da placa agora", fmt.Sprintf("%d °C.", d.temperatura), "Limpe a poeira e confira se as ventoinhas giram. Muito quente, a placa reduz a velocidade.")
				}
			}
		} else if on, ok := sam(); ok {
			add(on, "Smart Access Memory", map[bool]string{true: "Ligado. O processador enxerga toda a memória da placa.", false: "Desligado."}[on],
				"Ligue no AMD Adrenalin, em Desempenho. Se não aparecer, ligue \"Above 4G Decoding\" e \"Re-Size BAR\" na BIOS.")
		}
	}
	if s.RAMGB > 0 {
		add(s.RAMGB >= 16, "Quantidade de memória RAM", fmt.Sprintf("%d GB.", s.RAMGB), "Jogos atuais pedem 16 GB. Até trocar, feche o navegador antes de jogar.")
	}
	if m := s.Memoria; m.Pentes > 0 && !strings.HasPrefix(m.Tipo, "LP") {
		add(m.Pentes >= 2, "Pentes de memória", map[bool]string{true: fmt.Sprintf("%d pentes instalados.", m.Pentes), false: "Só um pente instalado."}[m.Pentes >= 2],
			"Um segundo pente igual dobra a largura de banda. É um dos melhores ganhos por preço.")
	}
	if m := s.Memoria; m.Mhz > 0 && m.Maximo > 0 && !strings.HasPrefix(m.Tipo, "LP") {
		add(m.Maximo*100 <= m.Mhz*108, "Velocidade da memória RAM", fmt.Sprintf("%s a %d MHz, de %d anunciados.", m.Tipo, m.Mhz, m.Maximo), "Ligue o XMP ou o EXPO na BIOS da placa-mãe.")
	}
	if hd, ok := discoComum(); ok {
		add(!hd, "Disco do Windows", map[bool]string{true: "HD comum.", false: "SSD."}[hd], "Passar o Windows e os jogos para um SSD é a maior melhora de carregamento que existe.")
	}
	u := os.Getenv("SystemDrive")
	if u == "" {
		u = "C:"
	}
	raiz, _ := windows.UTF16PtrFromString(u + `\`)
	var livre, total uint64
	if windows.GetDiskFreeSpaceEx(raiz, &livre, &total, nil) == nil && total > 0 {
		add(livre*100/total >= 15, "Espaço livre no disco do Windows", fmt.Sprintf("%d GB livres (%d%%).", livre>>30, livre*100/total), "Abaixo de 15%, o SSD fica lento. Desinstale jogos parados ou limpe os arquivos temporários nas configurações do Windows.")
	}
	var g struct {
		Tam, Carga                               uint32
		Fis, FisLivre, Pag, PagLivre, V, VL, Ext uint64
	}
	g.Tam = uint32(unsafe.Sizeof(g))
	if r, _, _ := kernel32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&g))); r != 0 {
		add(g.Pag > g.Fis+(256<<20), "Memória virtual", map[bool]string{true: "Ligada.", false: "Desligada."}[g.Pag > g.Fis+(256<<20)], "Volte para \"tamanho gerenciado pelo sistema\". Sem ela, jogos pesados fecham sozinhos.")
	}
	if v, ok := regDword(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\FileSystem`, "DisableDeleteNotification"); ok {
		add(v&1 == 0, "Manutenção do SSD (TRIM)", map[bool]string{true: "Ligada.", false: "Desligada."}[v&1 == 0], "Algum programa desligou o TRIM. Sem ele, o SSD perde velocidade com o tempo.")
	}
	if v, ok := regDword(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\SecureBoot\State`, "UEFISecureBootEnabled"); ok {
		add(v == 1, "Inicialização Segura", map[bool]string{true: "Ligada.", false: "Desligada."}[v == 1], "Valorant, FACEIT, Battlefield e Call of Duty podem exigir. Não muda o FPS; ligue na BIOS se algum jogo pedir.")
	}
	dias := windows.DurationSinceBoot().Hours() / 24
	add(dias < 7, "Tempo sem reiniciar", map[bool]string{true: "Menos de uma semana.", false: fmt.Sprintf("%.0f dias.", dias)}[dias < 7], "Reinicie o PC. Use \"Reiniciar\": com a inicialização rápida, \"Desligar\" não limpa tudo.")
	return l
}
