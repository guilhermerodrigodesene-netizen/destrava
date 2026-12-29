//go:build windows

package motor

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/guilhermerodrigodesene-netizen/destrava/perfis"
	"golang.org/x/sys/windows/registry"
)

const chaveDX = `Software\Microsoft\DirectX\UserGpuPreferences`

// textoDX lê e grava só um campo dentro do texto "A=1;B=0;" do DirectX,
// preservando os outros.
type textoDX struct{ campo string }

func camposDX() []string {
	var l []string
	for _, c := range strings.Split(regTexto(registry.CURRENT_USER, chaveDX, "DirectXUserGlobalSettings"), ";") {
		if c = strings.TrimSpace(c); c != "" {
			l = append(l, c)
		}
	}
	return l
}

func (t textoDX) Ler() (Estado, error) {
	for _, c := range camposDX() {
		if v, ok := strings.CutPrefix(c, t.campo+"="); ok {
			return js(v), nil
		}
	}
	return js(""), nil
}

func (t textoDX) Gravar(e Estado) error {
	var v string
	if err := json.Unmarshal(e, &v); err != nil {
		return err
	}
	var l []string
	for _, c := range camposDX() {
		if !strings.HasPrefix(c, t.campo+"=") {
			l = append(l, c)
		}
	}
	if v != "" {
		l = append(l, t.campo+"="+v)
	}
	r := &reg{raiz: registry.CURRENT_USER, caminho: chaveDX, nome: "DirectXUserGlobalSettings"}
	if len(l) == 0 {
		return r.Gravar(semValor)
	}
	return r.Gravar(sz(strings.Join(l, ";") + ";"))
}

func (textoDX) Igual(a, b Estado) bool { return string(a) == string(b) }

func hkcu(caminho, nome string, ausente Estado) *reg {
	return &reg{raiz: registry.CURRENT_USER, caminho: caminho, nome: nome, ausente: ausente}
}
func hklm(caminho, nome string, ausente Estado) *reg {
	return &reg{raiz: registry.LOCAL_MACHINE, caminho: caminho, nome: nome, ausente: ausente}
}

func itemReg(r *reg, alvo, padrao Estado) Item {
	raiz := "hkcu/"
	if r.raiz == registry.LOCAL_MACHINE {
		raiz = "hklm/"
	}
	return novoItem(raiz+r.caminho+"/"+r.nome, r, alvo, padrao)
}

func ligado(b bool, sim, nao string) string {
	if b {
		return sim
	}
	return nao
}

func nvTexto(id, padrao uint32, nomes map[uint32]string) func() string {
	return func() string {
		v, ok := ajusteNv{id, padrao}.valor()
		if !ok {
			return ""
		}
		if n, ok := nomes[v]; ok {
			return n
		}
		return fmt.Sprint(v)
	}
}

func ajustesNvidia(m map[string]string, vrr bool, hz int, placa string) []*Ajuste {
	var l []*Ajuste
	rtx := geracaoRTX(placa)
	if m["dlss"] == "melhor" && rtx > 0 {
		modelo, perfil, novo := uint32(dlssRecomendado), uint32(1), "Recomendado"
		ex := "Troca o DLSS antigo de cada jogo pelo mais novo do driver. Usa o modelo M no Desempenho, o L no Ultra desempenho e o K nos outros."
		if rtx < 40 {
			modelo, perfil, novo = dlssK, 2, "Predefinição K"
			ex = "Troca o DLSS antigo de cada jogo pelo modelo K. Os modelos L e M são mais novos, mas pesam demais nas RTX 20 e 30."
		}
		a := &Ajuste{ID: "nv-dlss", Titulo: "DLSS: predefinições de modelo", Ganho: "alto", Explica: ex + " O modo (Qualidade, Equilibrado) continua sendo escolhido no jogo.",
			Texto: func() string {
				l, _ := ajusteNv{idDLSS, 0}.valor()
				v, ok := ajusteNv{idDLSSModelo, 0}.valor()
				switch {
				case !ok:
					return ""
				case l == 0 || v == 0:
					return "O jogo decide"
				case v == dlssRecomendado:
					return "Recomendado"
				case v <= 26:
					return "Predefinição " + string(rune('A'+v-1))
				}
				return "Personalizado"
			}, Novo: novo,
			Itens: []Item{nvItem(idDLSS, 0, 1), nvItem(idDLSSModelo, 0, modelo), opcional(nvItem(idDLSSPerfil, 0, perfil)),
				opcional(nvItem(idRaios, 0, 1)), opcional(nvItem(idRaiosModelo, 0, dlssRecomendado))}}
		l = append(l, a)
		if rtx >= 40 {
			l = append(l, &Ajuste{ID: "nv-geracao", Titulo: "DLSS: modelo da geração de quadros", Ganho: "medio", Novo: "Predefinição B",
				Explica: "Só vale quando você liga a geração de quadros no jogo. O modelo B tem a imagem mais limpa; o programa não liga a geração sozinho.",
				Texto: func() string {
					l, _ := ajusteNv{idGeracao, 0}.valor()
					v, ok := ajusteNv{idGeracaoModelo, 0}.valor()
					switch {
					case !ok:
						return ""
					case l == 0 || v == 0:
						return "O jogo decide"
					case v <= 26:
						return "Predefinição " + string(rune('A'+v-1))
					}
					return "Recomendado"
				}, Itens: []Item{nvItem(idGeracao, 0, 1), nvItem(idGeracaoModelo, 0, geracaoB)}})
		}
	}
	desliga := func(chave, id, titulo, explica string, ids ...uint32) {
		if m[chave] != "desligado" || rtx == 0 {
			return
		}
		a := &Ajuste{ID: id, Titulo: titulo, Ganho: "medio", Explica: explica, Novo: "Desligada",
			Texto: nvTexto(ids[0], 0, map[uint32]string{0: "Desligada", 1: "Ligada"})}
		for _, i := range ids {
			a.Itens = append(a.Itens, nvItem(i, 0, 0))
		}
		l = append(l, a)
	}
	desliga("mov_suave", "nv-movsuave", "Movimentação suave", "Cria quadros falsos em qualquer jogo. O FPS sobe no contador, mas o comando fica mais lento e aparecem borrões.", idMovSuave)
	limite := uint32(perfis.LimiteFPS(hz))
	usaVRR := vrr && limite > 0

	if v := m["latencia"]; v != "" {
		alvo := map[string][3]uint32{"padrao": {0, 0, 0}, "ligada": {1, 1, 0}, "ultra": {1, 2, 1}}[v]
		nomes := map[uint32]string{0: "Desligado", 1: "Ligado", 2: "Ultra"}
		l = append(l, &Ajuste{ID: "nv-latencia", Titulo: "Modo de latência baixa", Ganho: "medio",
			Explica: "Diminui a fila de quadros prontos, então o clique aparece mais rápido na tela. Se o jogo tiver Reflex, vale o Reflex. O Ultra pode causar engasgos.",
			Texto:   nvTexto(idLatenciaPainel, 0, nomes), Novo: nomes[alvo[1]],
			Itens: []Item{nvItem(idQuadrosNaFila, 0, alvo[0]), nvItem(idLatenciaPainel, 0, alvo[1]), nvItem(idLatenciaUltra, 0, alvo[2])}})
	}
	vs, vsNovo := uint32(vsyncJogo), "O jogo decide"
	switch m["vsync"] {
	case "desligado":
		vs, vsNovo = vsyncDesligado, "Desligado"
	case "auto":
		if usaVRR {
			vs, vsNovo = vsyncLigado, "Ligado no driver"
		} else {
			vs, vsNovo = vsyncDesligado, "Desligado"
		}
	}
	if m["vsync"] != "" {
		ex := "Sem G-Sync, o V-Sync adiciona atraso. Desligado, a tela pode mostrar algum corte na imagem."
		if usaVRR {
			ex = "Com G-Sync, o V-Sync do driver só cobre os cortes na borda da imagem. Desligue o V-Sync dentro do jogo."
		}
		l = append(l, &Ajuste{ID: "nv-vsync", Titulo: "Sincronização vertical", Ganho: "medio", Explica: ex,
			Texto: nvTexto(idVsync, vsyncJogo, map[uint32]string{vsyncJogo: "O jogo decide", vsyncDesligado: "Desligado", vsyncLigado: "Ligado no driver"}),
			Novo:  vsNovo, Itens: []Item{nvItem(idVsync, vsyncJogo, vs)}})
	}
	if v := m["limite_fps"]; v != "" {
		alvo, novo := uint32(0), "Sem limite"
		if v == "auto" && usaVRR {
			alvo, novo = limite, fmt.Sprintf("%d FPS", limite)
		}
		l = append(l, &Ajuste{ID: "nv-limite", Titulo: "Taxa máxima de quadros", Ganho: "medio",
			Explica: ligado(alvo > 0, fmt.Sprintf("Mantém o jogo dentro da faixa do G-Sync no seu monitor de %d Hz.", hz), "Sem G-Sync, não há motivo para o driver segurar o FPS."),
			Texto: func() string {
				v, ok := ajusteNv{idLimiteFPS, 0}.valor()
				if !ok {
					return ""
				}
				return ligado(v == 0, "Sem limite", fmt.Sprintf("%d FPS", v))
			}, Novo: novo, Itens: []Item{nvItem(idLimiteFPS, 0, alvo)}})
	}
	if v := m["textura"]; v != "" {
		nomes := map[uint32]string{0: "Qualidade", texDesempenho: "Desempenho", texAltoDesempenho: "Alto desempenho", texAltaQualidade: "Alta qualidade"}
		alvo := map[string]uint32{"qualidade": 0, "desempenho": texDesempenho, "alto_desempenho": texAltoDesempenho, "alta_qualidade": texAltaQualidade}[v]
		amostra := uint32(0)
		if v == "alto_desempenho" || v == "desempenho" {
			amostra = 1
		}
		l = append(l, &Ajuste{ID: "nv-textura", Titulo: "Filtragem de textura", Ganho: "baixo",
			Explica: map[string]string{
				"qualidade":       "Mantém a nitidez normal. Nas placas atuais, reduzir isso quase não rende FPS.",
				"alta_qualidade":  "Deixa mais nítidos o chão e as paredes distantes, gastando muito pouco FPS.",
				"desempenho":      "Tira um pouco da nitidez do chão e das paredes distantes para ganhar alguns quadros.",
				"alto_desempenho": "Tira um pouco da nitidez do chão e das paredes distantes para ganhar alguns quadros."}[v],
			Texto: nvTexto(idTextura, 0, nomes), Novo: nomes[alvo],
			Itens: []Item{nvItem(idTextura, 0, alvo), nvItem(idAmostraAniso, 0, amostra)}})
	}
	if v := m["energia"]; v != "" {
		alvo, novo := uint32(energiaNormal), "Normal"
		if v == "maxima" {
			alvo, novo = energiaMaxima, "Desempenho máximo"
		}
		l = append(l, &Ajuste{ID: "nv-energia", Titulo: "Modo de gerenciamento da energia", Ganho: "baixo",
			Explica: "O normal já sobe a placa ao máximo durante o jogo. Fixar no máximo só esquenta e gasta mais com o PC parado.",
			Texto:   nvTexto(idEnergia, energiaNormal, map[uint32]string{0: "Adaptável", 1: "Desempenho máximo", 2: "O driver decide", 3: "Constante", 4: "Mínimo", 5: "Normal"}), Novo: novo,
			Itens: []Item{nvItem(idEnergia, energiaNormal, alvo)}})
	}
	if m["cache_disco"] == "ilimitado" && livreNoDisco() >= 60 {
		l = append(l, &Ajuste{ID: "nv-cache", Titulo: "Cache do criador de sombras", Ganho: "medio",
			Explica: "Guarda os efeitos já calculados no disco e evita engasgos ao voltar para um jogo. Ligue também o compilador automático nessa mesma opção do NVIDIA App.",
			Texto: func() string {
				v, ok := ajusteNv{idCacheDisco, cachePadraoNvidia}.valor()
				switch {
				case !ok:
					return ""
				case v == cacheIlimitado:
					return "Sem limite"
				case v == 0:
					return "Desligado"
				case v < 1024:
					return fmt.Sprintf("%d MB", v)
				}
				return fmt.Sprintf("%d GB", v/1024)
			}, Novo: "Sem limite", Itens: []Item{nvItem(idCacheDisco, cachePadraoNvidia, cacheIlimitado)}})
	}
	if m["forcados"] == "jogo" {
		a := &Ajuste{ID: "nv-forcados", Titulo: "Suavização e filtro anisotrópico forçados", Ganho: "baixo", Novo: "O jogo decide",
			Explica: "Forçar pelo painel borra textos e menus, e não funciona na maioria dos jogos atuais.",
			Itens:   []Item{nvItem(idFXAA, 0, 0), nvItem(idAA, 0, 0), nvItem(idAnisoModo, 0, 0)}}
		a.Texto = func() string { f, _ := a.Feito(); return ligado(f, "O jogo decide", "Forçados pelo painel") }
		l = append(l, a)
	}
	desliga("filtros_rtx", "nv-filtros", "RTX Dynamic Vibrance e RTX HDR", "São filtros de cor feitos pela placa durante o jogo e custam FPS. Desmarque se você gosta do efeito.", idVibracao, idRTXHDR)
	for _, a := range l {
		a.Grupo = "Painel da NVIDIA, configurações globais"
	}
	return l
}

func amdItem(nome string, valor, numero int32) Item {
	padrao := estadoAMD{}
	if nome == "vsync" {
		padrao.Valor = 1
	}
	return novoItem("amd/"+nome, ajusteAMD{nome}, js(estadoAMD{valor, numero}), js(padrao))
}

func ajustesAMD(m map[string]string, vrr bool, hz int) []*Ajuste {
	var l []*Ajuste
	limite := int32(perfis.LimiteFPS(hz))
	usaVRR := vrr && limite > 0
	liga := func(chave, titulo, ganho, explica string) {
		v, ok := m[chave]
		if !ok {
			return
		}
		n := int32(0)
		if v == "ligado" {
			n = 1
		}
		l = append(l, &Ajuste{ID: "amd-" + chave, Titulo: titulo, Ganho: ganho, Explica: explica,
			Texto: func() string {
				e, ok := ajusteAMD{chave}.valor()
				if !ok {
					return ""
				}
				return ligado(e.Valor == 1, "Ligado", "Desligado")
			}, Novo: ligado(n == 1, "Ligado", "Desligado"), Itens: []Item{amdItem(chave, n, 0)}})
	}
	if vrr {
		a := &Ajuste{ID: "amd-freesync", Titulo: "AMD FreeSync", Ganho: "alto", Novo: "Ligado",
			Explica: "O monitor acompanha o FPS do jogo. Tira os cortes na imagem sem o atraso do V-Sync.",
			Itens:   []Item{novoItem("amd/freesync", freeSync{}, js(map[string]bool{"*": true}), js(map[string]bool{"*": true}))}}
		a.Texto = func() string { f, _ := a.Feito(); return ligado(f, "Ligado", "Desligado") }
		l = append(l, a)
	}
	// O Chill vem primeiro: o driver não deixa ligar o Anti-Lag com ele ativo.
	liga("chill", "AMD Radeon Chill", "medio", "Segura o FPS quando você mexe pouco, para gastar menos. Em jogo rápido isso atrapalha.")
	liga("antilag", "AMD Radeon Anti-Lag", "medio", ligado(m["antilag"] == "ligado",
		"Mostra seu clique mais cedo quando a placa está no limite. Se um jogo que usa muito processador perder FPS, desligue nele.",
		"Pode tirar FPS de jogos que dependem do processador. No modo Competitivo ele fica ligado."))
	liga("boost", "AMD Radeon Boost", "medio", "Baixa a resolução quando você vira a câmera, e a imagem embaça.")
	liga("enhanced_sync", "Sincronização aprimorada (Enhanced Sync)", "medio", "Costuma causar engasgos. O FreeSync resolve melhor os cortes na imagem.")
	liga("rsr", "Radeon Super Resolution", "medio", "Amplia a imagem inteira, com os menus junto. O FSR de dentro do jogo fica melhor.")
	liga("fsr", "Upscaling do AMD FSR", "alto", "Troca o FSR do jogo pela versão mais nova que sua placa aceita, com imagem melhor.")
	liga("fsr_quadros", "Geração de quadros do AMD FSR", "medio", "Melhora a geração de quadros dos jogos que já têm FSR. Só age quando você liga essa opção no jogo.")
	liga("afmf", "AMD Fluid Motion Frames", "medio", "Mostra mais FPS, mas aumenta o atraso do comando.")
	liga("mlaa", "Antiálise morfológica", "baixo", "Borra textos e menus. A opção do próprio jogo é melhor.")
	if m["anisotropico"] == "jogo" {
		l = append(l, &Ajuste{ID: "amd-anisotropico", Titulo: "Filtragem anisotrópica", Ganho: "baixo",
			Explica: "Forçar pelo driver não funciona na maioria dos jogos atuais. Deixe o jogo decidir.",
			Texto: func() string {
				e, ok := ajusteAMD{"anisotropico"}.valor()
				if !ok {
					return ""
				}
				return ligado(e.Valor == 1, "Forçado pelo driver", "O jogo decide")
			}, Novo: "O jogo decide", Itens: []Item{amdItem("anisotropico", 0, 0)}})
	}
	if m["suavizacao"] == "jogo" {
		l = append(l, &Ajuste{ID: "amd-suavizacao", Titulo: "Antiálise", Ganho: "baixo",
			Explica: "Forçar pelo painel quase não funciona nos jogos atuais e pode borrar a imagem.",
			Texto: func() string {
				e, ok := ajusteAMD{"suavizacao"}.valor()
				if !ok {
					return ""
				}
				return ligado(e.Valor == 0, "O jogo decide", "Forçada pelo driver")
			}, Novo: "O jogo decide", Itens: []Item{amdItem("suavizacao", 0, 0)}})
	}
	if m["tesselacao"] == "amd" {
		l = append(l, &Ajuste{ID: "amd-tesselacao", Titulo: "Modo de mosaico (tesselação)", Ganho: "baixo",
			Explica: "A AMD já corta o excesso de detalhes que não dá para ver. Forçar 8x, como alguns guias mandam, pode piorar a imagem.",
			Texto: func() string {
				e, ok := ajusteAMD{"tesselacao"}.valor()
				if !ok {
					return ""
				}
				return map[int32]string{0: "Otimizada pela AMD", 1: "O jogo decide", 2: "Forçada"}[e.Valor]
			}, Novo: "Otimizada pela AMD", Itens: []Item{amdItem("tesselacao", 0, 0)}})
	}
	if v := m["vsync"]; v != "" {
		nomes := map[int32]string{0: "Sempre desligado", 1: "O jogo decide", 2: "Ligado, salvo se o jogo pedir", 3: "Sempre ligado"}
		alvo := int32(1)
		if v == "desligado" || v == "auto" && !usaVRR {
			alvo = 0
		}
		l = append(l, &Ajuste{ID: "amd-vsync", Titulo: "Aguardar atualização vertical (V-Sync)", Ganho: "medio",
			Explica: ligado(usaVRR, "Com FreeSync, deixe o driver neutro e o V-Sync desligado no jogo.", "Sem FreeSync, o V-Sync adiciona atraso. Desligado, pode aparecer algum corte na imagem."),
			Texto: func() string {
				e, ok := ajusteAMD{"vsync"}.valor()
				if !ok {
					return ""
				}
				return nomes[e.Valor]
			}, Novo: nomes[alvo], Itens: []Item{amdItem("vsync", alvo, 0)}})
	}
	if v := m["limite_fps"]; v != "" {
		it, novo := amdItem("limite_fps", 0, 0), "Sem limite"
		if v == "auto" && usaVRR {
			it, novo = amdItem("limite_fps", 1, limite), fmt.Sprintf("%d FPS", limite)
		}
		l = append(l, &Ajuste{ID: "amd-limite", Titulo: "Controle da taxa de quadros", Ganho: "medio",
			Explica: ligado(novo != "Sem limite", fmt.Sprintf("Mantém o jogo dentro da faixa do FreeSync no seu monitor de %d Hz.", hz), "Sem FreeSync, não há motivo para o driver segurar o FPS."),
			Texto: func() string {
				e, ok := ajusteAMD{"limite_fps"}.valor()
				if !ok {
					return ""
				}
				return ligado(e.Valor == 0, "Sem limite", fmt.Sprintf("%d FPS", e.Numero))
			}, Novo: novo, Itens: []Item{it}})
	}
	for _, a := range l {
		a.Grupo = "AMD Adrenalin, configurações globais"
	}
	return l
}

func ajustesWindows(m map[string]string, s Sistema, vrr bool) []*Ajuste {
	var l []*Ajuste
	tem := func(k string) bool { return m[k] != "" }
	situacao := func(a *Ajuste, sim, nao string) func() string {
		return func() string { f, _ := a.Feito(); return ligado(f, sim, nao) }
	}
	if tem("frequencia_tela") {
		for _, mon := range Monitores() {
			mon := mon
			if mon.HzMax <= mon.Hz && !mon.Principal {
				continue
			}
			c := frequencia{mon.Dispositivo}
			l = append(l, &Ajuste{ID: "tela-" + strings.Trim(mon.Dispositivo, `\.`), Titulo: "Frequência do monitor", Ganho: "alto",
				Explica: "O Windows às vezes deixa um monitor rápido em 60 Hz. Se a tela não voltar, o programa desfaz sozinho em 15 segundos.",
				Texto:   func() string { return fmt.Sprintf("%d Hz", mon.Hz) }, Novo: fmt.Sprintf("%d Hz", mon.HzMax),
				Itens: []Item{novoItem("tela/"+mon.Dispositivo, c, js(estadoTela{mon.HzMax}), js(estadoTela{mon.Hz}))}})
		}
	}
	if tem("energia") {
		e, err := energia{}.Ler()
		if err == nil {
			var v estadoEnergia
			_ = json.Unmarshal(e, &v)
			outro := guid(v.Plano) != guid(planoEquilibrado) && guid(v.Plano) != guid(planoEconomia)
			if alto := guid(v.Plano) == guid(planoAlto) || guid(v.Plano) == guid(planoMaximo); alto {
				l = append(l, &Ajuste{ID: "win-energia", Titulo: "Energia do Windows", Ganho: "medio", Novo: "Alto desempenho",
					Explica: "Você já usa um plano de alto desempenho. Para trocar, abra a aba Energia.",
					Itens:   []Item{novoItem("energia", energia{}, e, e)}})
			}
			if !outro { // planos próprios e "alto desempenho" ficam como estão
				a := &Ajuste{ID: "win-energia", Titulo: "Modo de energia do Windows", Ganho: "medio",
					Explica: "Prioriza desempenho sem trocar para o plano \"máximo\", que atrapalha processadores que escolhem os melhores núcleos para o jogo.",
					Novo:    "Melhor desempenho",
					Itens:   []Item{novoItem("energia", energia{}, js(estadoEnergia{planoEquilibrado, modoMelhorDesemp}), js(estadoEnergia{planoEquilibrado, modoPadraoEnergia}))}}
				a.Texto = situacao(a, "Melhor desempenho", ligado(guid(v.Plano) == guid(planoEconomia), "Economia", "Equilibrado"))
				if s.Notebook {
					a.Aviso = "No notebook, use na tomada: fora dela a bateria dura menos."
				}
				l = append(l, a)
			}
		}
	}
	if tem("modo_jogo") {
		a := &Ajuste{ID: "win-modojogo", Titulo: "Modo de Jogo", Ganho: "medio", Novo: "Ligado",
			Explica: "O Windows segura atualizações e tarefas de fundo enquanto você joga.",
			Itens: []Item{itemReg(hkcu(`Software\Microsoft\GameBar`, "AutoGameModeEnabled", dw(1)), dw(1), semValor),
				itemReg(hkcu(`Software\Microsoft\GameBar`, "AllowAutoGameMode", dw(1)), dw(1), semValor)}}
		a.Texto = situacao(a, "Ligado", "Desligado")
		l = append(l, a)
	}
	if tem("gravacao") {
		a := &Ajuste{ID: "win-gravacao", Titulo: "Gravação em segundo plano", Ganho: "medio", Novo: "Desligada",
			Explica: "Gravar o tempo todo consome a placa. Se você salva clipes com a Barra de Jogo do Xbox, desmarque.",
			Itens: []Item{itemReg(hkcu(`Software\Microsoft\Windows\CurrentVersion\GameDVR`, "HistoricalCaptureEnabled", dw(0)), dw(0), semValor),
				itemReg(hkcu(`Software\Microsoft\Windows\CurrentVersion\GameDVR`, "AppCaptureEnabled", dw(1)), dw(0), semValor)}}
		a.Texto = situacao(a, "Desligada", "Liberada")
		l = append(l, a)
	}
	if tem("hags") && s.Placa != nil && (s.Placa.Marca == "nvidia" || s.Placa.Marca == "amd") && s.Build >= 19041 {
		a := &Ajuste{ID: "win-hags", Titulo: "Agendamento de GPU por hardware", Ganho: "baixo", Novo: "Ligado", Reinicia: true,
			Explica: "A placa organiza a própria fila de trabalho. É obrigatório para a geração de quadros do DLSS.",
			Itens:   []Item{itemReg(hklm(`SYSTEM\CurrentControlSet\Control\GraphicsDrivers`, "HwSchMode", nil), dw(2), semValor)}}
		a.Texto = func() string {
			v, ok := regDword(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\GraphicsDrivers`, "HwSchMode")
			return ligado(!ok, "Padrão do Windows", ligado(v == 2, "Ligado", "Desligado"))
		}
		l = append(l, a)
	}
	if tem("janela") && s.Build >= 22000 {
		a := &Ajuste{ID: "win-janela", Titulo: "Otimização para jogos em janela", Ganho: "medio", Novo: "Ligada",
			Explica: "Reduz o atraso em jogos DirectX 10 e 11 em janela ou sem borda.",
			Itens:   []Item{novoItem("dx/SwapEffectUpgradeEnable", textoDX{"SwapEffectUpgradeEnable"}, js("1"), js(""))}}
		a.Texto = situacao(a, "Ligada", "Desligada")
		l = append(l, a)
	}
	if vrr && s.Build >= 19041 {
		a := &Ajuste{ID: "win-vrr", Titulo: "Taxa variável em jogos antigos", Ganho: "medio", Novo: "Ligada",
			Explica: "Estende o G-Sync e o FreeSync a jogos em tela cheia que não têm suporte próprio.",
			Itens:   []Item{novoItem("dx/VRROptimizeEnable", textoDX{"VRROptimizeEnable"}, js("1"), js(""))}}
		a.Texto = situacao(a, "Ligada", "Desligada")
		l = append(l, a)
	}
	for _, a := range l {
		a.Grupo = "Windows"
	}
	return l
}

// Otimizacoes monta a lista do modo escolhido para a placa deste PC.
func Otimizacoes(m perfis.Modo, s Sistema, vrr bool) []*Ajuste {
	hz := 0
	if s.Monitor != nil {
		hz = int(s.Monitor.HzMax)
	}
	var l []*Ajuste
	if s.Placa != nil {
		switch s.Placa.Marca {
		case "nvidia":
			l = ajustesNvidia(m.Nvidia, vrr, hz, s.Placa.Nome)
		case "amd":
			l = ajustesAMD(m.AMD, vrr, hz)
		}
	}
	return append(l, ajustesWindows(m.Windows, s, vrr)...)
}
