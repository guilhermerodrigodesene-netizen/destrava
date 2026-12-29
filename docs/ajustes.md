# Por que cada ajuste

## Painel da NVIDIA (configurações globais)

| Opção do NVIDIA App | Competitivo | Equilibrado | Qualidade | Motivo |
| --- | --- | --- | --- | --- |
| DLSS: predefinições de modelo | Recomendado (RTX 40 e 50) ou K (RTX 20 e 30) | igual | igual | A [NVIDIA](https://www.nvidia.com/en-us/geforce/news/dlss-4-5-super-resolution-available-now/) usa M no Desempenho, L no Ultra desempenho e K no resto. L e M pesam mais nas RTX 20 e 30. |
| DLSS: geração de quadros | Modelo B (RTX 40 e 50) | igual | igual | Imagem mais limpa. O programa não liga a geração. |
| DLSS: modo | Não mexe | Não mexe | Não mexe | Cada jogo pede um modo diferente. |
| Movimentação suave | Desligada | igual | igual | Aumenta o atraso do comando. |
| Latência baixa | Ligado | igual | igual | O Ultra pode causar engasgos em alguns jogos ([Blur Busters](https://forums.blurbusters.com/viewtopic.php?p=55508)). O Reflex do jogo tem prioridade. |
| Cache do criador de sombras | Sem limite | igual | igual | Só com 60 GB livres. |
| Gerenciamento da energia | Normal | igual | igual | O máximo fixo aumentou o consumo parado de 61 W para 103 W em um [teste de 2019](https://www.thefpsreview.com/2019/12/04/nvidia-geforce-driver-power-mode-settings-compared/5). |
| RTX Dynamic Vibrance e RTX HDR | Desligados | Desligados | Não mexe | São filtros que custam FPS. |
| Sincronização vertical | Desligada, ou ligada no driver com G-Sync | igual | igual | Com G-Sync, cobre os cortes na borda da imagem. |
| Taxa máxima de quadros | Sem limite, ou pouco abaixo do monitor com G-Sync | igual | igual | Mantém o jogo dentro da faixa do G-Sync. |
| Filtragem de textura | Alto desempenho | Qualidade | Alta qualidade | Diferença pequena nas placas atuais. |
| Suavização e anisotrópico | O jogo decide | igual | igual | Forçar pelo painel falha na maioria dos jogos atuais. |

Ficam de fora, por não terem acesso oficial ou por serem gosto: DSR, escala de imagem, cores do monitor e o compilador automático de sombras (ligue no NVIDIA App, em Cache do criador de sombras).

## AMD Adrenalin (configurações globais)

| Opção | Valor | Motivo |
| --- | --- | --- |
| FreeSync | Ligado, se o monitor aceita | Tira os cortes na imagem sem o atraso do V-Sync. |
| Upscaling do FSR e geração de quadros do FSR | Ligados | Trocam a versão antiga do jogo pela mais nova. Indicação do [TechSpot](https://www.techspot.com/guides/3144-amd-software/). |
| Anti-Lag | Só no Competitivo | Pode reduzir o FPS em jogos limitados pelo processador. |
| Chill, Boost, Enhanced Sync, Super Resolution | Desligados | Seguram o FPS, embaçam a imagem ou causam engasgos. |
| Fluid Motion Frames | Desligado no Competitivo | Aumenta o atraso do comando. |
| Mosaico (tesselação) | Otimizada pela AMD | |
| Antiálise, anisotrópica, morfológica | O jogo decide | |
| V-Sync e limite de FPS | Conforme o FreeSync | |

O programa não mexe em voltagem, frequência nem ventoinha. O valor bom muda de placa para placa, mesmo no mesmo modelo, e um número copiado pode travar o PC.

## Windows

| Ajuste | Motivo |
| --- | --- |
| Frequência do monitor | O Windows nem sempre usa a maior taxa do monitor. |
| Modo de energia | "Melhor desempenho" dentro do plano Equilibrado. |
| Modo de Jogo | Segura tarefas de fundo. O ganho aparece mais nas quedas de FPS do que na média. |
| Gravação em segundo plano | Usa a placa o tempo todo. |
| Agendamento por hardware | Necessário para a geração de quadros do DLSS. |
| Jogos em janela | [Recurso da Microsoft](https://support.microsoft.com/pt-br/windows/3f006843-2c7e-4ed0-9a5e-f9389e535952) para DirectX 10 e 11. |

## Energia

| Plano | Quando |
| --- | --- |
| Equilibrado | Notebooks e Ryzen 9 com X3D, em que o plano ajuda a escolher os núcleos com mais cache. |
| Alto desempenho | PCs de mesa. O processador não reduz o ritmo; o FPS médio muda pouco e as quedas melhoram. |
| Desempenho máximo | Igual ao anterior, sem desligar HDs comuns ([comparação](https://techfuelhq.com/gaming/ultimate-performance-power-plan-2026/)). |

Os testes divergem: há quem meça ganho claro em jogos que dependem do processador e quem não meça nada. Vale comparar no seu jogo.

## Raio-X

Confere monitor, cabo, Resizable BAR ou Smart Access Memory, faixas do PCI Express, temperatura, memória, disco, memória virtual, TRIM e Inicialização Segura. Só lê; não muda nada.

## Avançado

A Integridade de Memória é a opção com maior impacto e a única que reduz a proteção do PC. A própria [Microsoft](https://support.microsoft.com/en-us/topic/a255f612-2949-4373-a566-ff6f3f474613) reconhece a troca entre segurança e desempenho.

Desligar serviços rende pouco. Em um [teste com CS2](https://gaming.oakmonttechnologies.com/guides/windows-gaming-settings), pausar programas pesados levou a média de 96 para 151 FPS, enquanto o pacote de ajustes não mudou o resultado. Por isso a tela principal mostra o que está pesando.
