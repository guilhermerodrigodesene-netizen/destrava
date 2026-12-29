//go:build windows

package motor

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const (
	gSeguranca = "Segurança que custa FPS"
	gFundo     = "O que roda em segundo plano"
	gConforto  = "Mouse, teclado e visual"
	gServicos  = "Serviços que você pode desligar"
)

func simples(id, grupo, titulo, ganho, explica string, itens ...Item) *Ajuste {
	return &Ajuste{ID: id, Grupo: grupo, Titulo: titulo, Ganho: ganho, Explica: explica, Itens: itens}
}

func aplicarMouse() error {
	var v [3]int32
	for i, n := range []string{"MouseThreshold1", "MouseThreshold2", "MouseSpeed"} {
		for _, c := range regTexto(registry.CURRENT_USER, `Control Panel\Mouse`, n) {
			if c < '0' || c > '9' {
				break
			}
			v[i] = v[i]*10 + int32(c-'0')
		}
	}
	paramSistema.Call(4, 0, uintptr(unsafe.Pointer(&v[0])), 2) // SPI_SETMOUSE
	return nil
}

func mouse(nome, padrao string) Item {
	r := hkcu(`Control Panel\Mouse`, nome, sz(padrao))
	r.depois = aplicarMouse
	return itemReg(r, sz("0"), sz(padrao))
}

type servicoDesc struct{ nome, titulo, ganho, explica, aviso string }

var servicos = []servicoDesc{
	{"WSearch", "Indexação da pesquisa", "medio", "Varre o disco para acelerar a busca. Pode pesar no meio do jogo.", "A busca do menu Iniciar e do Outlook fica mais lenta."},
	{"SysMain", "SysMain (pré-carregamento)", "baixo", "Adianta programas na memória. Com SSD e pouca memória, desligar pode ajudar.", "Se o Windows está num HD comum, deixe ligado."},
	{"DiagTrack", "Telemetria do Windows", "baixo", "Envia dados de uso para a Microsoft.", ""},
	{"Spooler", "Impressão", "baixo", "Só serve para imprimir.", "Sem ele, nenhuma impressora funciona, nem a de PDF."},
	{"MapsBroker", "Mapas baixados", "baixo", "Atualiza mapas offline.", ""},
	{"Fax", "Fax", "baixo", "Envio de fax pelo PC.", ""},
	{"WerSvc", "Relatório de erros", "baixo", "Envia relatórios quando um programa trava.", ""},
	{"RetailDemo", "Demonstração de loja", "baixo", "Usado em PCs de vitrine.", ""},
	{"WMPNetworkSvc", "Compartilhamento do Media Player", "baixo", "Envia suas músicas e vídeos para outros aparelhos da casa.", ""},
	{"PhoneSvc", "Serviço de telefone", "baixo", "Apoio a chamadas pelo PC.", "Pode afetar as chamadas do Vincular ao Celular."},
	{"lfsvc", "Localização", "baixo", "Informa onde você está aos aplicativos.", "Previsão do tempo e fuso automático param de achar sua cidade."},
	{"TrkWks", "Rastreamento de atalhos", "baixo", "Conserta atalhos de arquivos movidos na rede.", ""},
	{"XboxGipSvc", "Acessórios do Xbox", "baixo", "Atualiza controles do Xbox.", "Se você usa controle do Xbox, deixe ligado."},
}

// Avancados lista as opções da aba Avançado que existem neste PC.
func Avancados(s Sistema) []*Ajuste {
	const explorer = `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	const cdm = `Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager`

	vbs := simples("adv-integridade", gSeguranca, "Desligar a Integridade de Memória", "alto",
		"Ela protege o núcleo do Windows contra programas maliciosos. É a opção que mais costuma render FPS, sobretudo em processadores mais antigos.",
		itemReg(hklm(`SYSTEM\CurrentControlSet\Control\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity`, "Enabled",
			dw(map[bool]uint32{true: 1, false: 0}[integridadeRodando()])), dw(0), dw(1)))
	vbs.Reinicia = true
	vbs.Aviso = "Deixa o PC menos protegido. Valorant, LoL, FACEIT e jogos da EA podem exigir que ela fique ligada."
	vbs.Travado = func() string {
		if l := AntiCheats(); len(l) > 0 {
			return fmt.Sprintf("Bloqueado: você tem %s, que pode exigir essa proteção ligada.", strings.Join(l, ", "))
		}
		return ""
	}

	l := []*Ajuste{vbs,
		simples("adv-entrega", gFundo, "Parar de enviar atualizações a outros PCs", "medio",
			"O Windows usa sua internet para mandar atualizações a outros computadores. Isso pode aumentar o ping.",
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Windows\DeliveryOptimization`, "DODownloadMode", nil), dw(0), semValor)),
		simples("adv-edge", gFundo, "Impedir o Edge de rodar escondido", "medio",
			"O navegador da Microsoft inicia junto com o PC e continua na memória depois de fechado.",
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Edge`, "StartupBoostEnabled", nil), dw(0), semValor),
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Edge`, "BackgroundModeEnabled", nil), dw(0), semValor)),
		simples("adv-sugestoes", gFundo, "Bloquear aplicativos sugeridos", "baixo",
			"Instala joguinhos e aplicativos patrocinados sem perguntar.",
			itemReg(hkcu(cdm, "SilentInstalledAppsEnabled", dw(1)), dw(0), dw(1)),
			itemReg(hkcu(cdm, "SystemPaneSuggestionsEnabled", dw(1)), dw(0), dw(1))),
		simples("adv-barraxbox", gFundo, "Tirar a Barra de Jogo do botão do controle", "baixo",
			"O botão central do controle para de abrir a Barra de Jogo no meio da partida.",
			itemReg(hkcu(`Software\Microsoft\GameBar`, "UseNexusForGameBarEnabled", dw(1)), dw(0), dw(1))),
	}
	const explorerPol = `Software\Policies\Microsoft\Windows\Explorer`
	l = append(l,
		simples("adv-copilot", gFundo, "Desligar o Copilot do Windows", "baixo",
			"Tira o assistente da barra de tarefas e impede que ele fique carregado.",
			itemReg(hkcu(`Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot", nil), dw(1), semValor),
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot", nil), dw(1), semValor)),
		simples("adv-busca", gFundo, "Tirar resultados da internet do menu Iniciar", "baixo",
			"A busca mostra só o que está no seu PC e abre mais rápido.",
			itemReg(hkcu(explorerPol, "DisableSearchBoxSuggestions", nil), dw(1), semValor)),
		simples("adv-reinicio", gFundo, "Impedir reinício automático por atualização", "preferencia",
			"O Windows continua se atualizando, mas não reinicia sozinho enquanto você está usando o PC.",
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`, "NoAutoRebootWithLoggedOnUsers", nil), dw(1), semValor),
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`, "AUOptions", nil), dw(4), semValor)),
		simples("adv-rapida", gFundo, "Desligar a inicialização rápida", "baixo",
			"\"Desligar\" passa a limpar tudo de verdade. Resolve erros de driver que só somem ao reiniciar; com SSD o PC liga quase igual.",
			itemReg(hklm(`SYSTEM\CurrentControlSet\Control\Session Manager\Power`, "HiberbootEnabled", dw(1)), dw(0), dw(1))))
	if s.Build >= 26100 {
		l = append(l, simples("adv-explorador", gFundo, "Não deixar o Explorador pré-carregado", "baixo",
			"Libera um pouco de memória. A primeira pasta demora um instante a mais para abrir.",
			itemReg(hkcu(explorer, "ShouldPrelaunchFileExplorer", dw(1)), dw(0), semValor)))
	}
	if s.Build >= 22000 {
		w := simples("adv-widgets", gFundo, "Desligar os widgets", "medio",
			"Painel de notícias e clima que fica carregado o tempo todo.",
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Dsh`, "AllowNewsAndInterests", nil), dw(0), semValor))
		w.Reinicia = true
		l = append(l, w)
	}
	if s.Build >= 26100 {
		l = append(l, simples("adv-recall", gFundo, "Desligar o Recall", "medio",
			"Fotografa sua tela para a busca com IA. Só existe em alguns PCs.",
			itemReg(hklm(`SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis", nil), dw(1), semValor)))
	}
	if s.Build < 22000 {
		l = append(l, simples("adv-appsfundo", gFundo, "Parar aplicativos da loja em segundo plano", "medio",
			"Aplicativos da Microsoft Store só trabalham quando estão abertos.",
			itemReg(hkcu(`Software\Microsoft\Windows\CurrentVersion\BackgroundAccessApplications`, "GlobalUserDisabled", dw(0)), dw(1), dw(0))))
	}

	m := simples("adv-mouse", gConforto, "Tirar a aceleração do mouse", "preferencia",
		"Sem ela, o mesmo movimento da mão sempre vira a mesma distância na mira.",
		mouse("MouseSpeed", "1"), mouse("MouseThreshold1", "6"), mouse("MouseThreshold2", "10"))
	m.Aviso = "O cursor vai parecer diferente nos primeiros dias."
	t := simples("adv-teclas", gConforto, "Tirar o aviso das teclas de aderência", "preferencia",
		"Aquela janela que aparece ao apertar Shift cinco vezes.",
		itemReg(hkcu(`Control Panel\Accessibility\StickyKeys`, "Flags", sz("510")), sz("506"), sz("510")))
	t.Reinicia = true
	l = append(l, m, t,
		simples("adv-transparencia", gConforto, "Desligar a transparência das janelas", "baixo",
			"Efeito de vidro na barra e nos menus. Ajuda em placas integradas.",
			itemReg(hkcu(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "EnableTransparency", dw(1)), dw(0), dw(1))),
		simples("adv-animacoes", gConforto, "Desligar as animações da barra de tarefas", "baixo",
			"Os ícones aparecem na hora, sem movimento.",
			itemReg(hkcu(explorer, "TaskbarAnimations", dw(1)), dw(0), dw(1))))

	for _, d := range servicos {
		c := servico{d.nome}
		if !existeServico(d.nome) {
			continue
		}
		padrao := estadoServico{Inicio: 3}
		switch d.nome {
		case "SysMain", "DiagTrack", "Spooler", "TrkWks":
			padrao = estadoServico{Inicio: 2, Rodando: true}
		case "WSearch":
			padrao = estadoServico{Inicio: 2, Atrasado: true, Rodando: true}
		case "MapsBroker":
			padrao = estadoServico{Inicio: 2, Atrasado: true}
		}
		a := simples("srv-"+d.nome, gServicos, d.titulo, d.ganho, d.explica,
			novoItem("servico/"+d.nome, c, js(estadoServico{Inicio: 4}), js(padrao)))
		a.Aviso, a.Texto = d.aviso, c.texto
		l = append(l, a)
	}
	return l
}
