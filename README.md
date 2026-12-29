<h1 align="center">Destrava</h1>

<p align="center"><a href="../../releases/latest/download/Destrava.exe"><img src="docs/img/capa-pt.png" alt="Destrava: seu PC pode render mais nos jogos" width="100%"></a></p>

<p align="center"><a href="../../releases/latest/download/Destrava.exe"><img src="docs/img/baixar-pt.png" alt="Baixar o Destrava.exe grátis" width="460"></a></p>

<p align="center">
  <img src="https://img.shields.io/github/v/release/guilhermerodrigodesene-netizen/destrava?label=vers%C3%A3o&color=ff7a1a&style=for-the-badge" alt="Versão atual">
  <img src="https://img.shields.io/badge/GeForce_e_Radeon-29b6ff?style=for-the-badge" alt="GeForce e Radeon">
  <img src="https://img.shields.io/badge/6_idiomas-ff5ca8?style=for-the-badge" alt="6 idiomas">
  <img src="https://img.shields.io/badge/c%C3%B3digo_aberto-3ddc97?style=for-the-badge" alt="Código aberto">
</p>

<p align="center"><b>Português do Brasil</b> | <a href="README.en.md">English</a></p>

<p align="center"><img src="docs/img/demo-pt.gif" alt="O programa em ação: escolhe o modo, mostra os ajustes, otimiza e faz o raio-X do PC" width="100%"></p>
<p align="center"><sub>O programa em ação, com um PC de exemplo.</sub></p>

## Em 10 segundos

| Você tem este problema? | O Destrava resolve assim |
| --- | --- |
| **Monitor rápido que parece lento** | Descobre se ele está preso em 60 Hz e sobe para o máximo. |
| **Painel da placa cheio de opção estranha** | Preenche por você e explica cada escolha. |
| **Jogo com quedas de FPS** | Mostra qual programa está pesando e fecha ali mesmo. |
| **PC bom que não rende** | Faz um raio-X de cabo, encaixe, BIOS, memória e disco. |
| **Medo de estragar alguma coisa** | Guarda tudo antes e desfaz quando você quiser. |

## O que ele faz

### Reconhece a sua placa

GeForce ou Radeon, o programa identifica sozinho e abre os ajustes certos para ela. Na mesma tela aparecem driver, monitor, processador, memória e tipo de RAM.

![O programa com uma Radeon RX 7800 XT](docs/img/radeon.png)

Você só escolhe como joga:

| Modo | Para quem |
| --- | --- |
| **Competitivo** | Mira e reação primeiro. Menor atraso e mais FPS, com um pouco menos de nitidez. |
| **Equilibrado** | Quase tudo. Jogo fluido sem mexer na imagem. |
| **Qualidade** | Jogos de história. Texturas mais nítidas. |

### Preenche o painel da placa por você

DLSS, FSR, latência baixa, V-Sync, limite de quadros, filtragem de textura, cache do criador de sombras e mais. Cada linha explica o motivo e mostra o valor atual e o novo **antes** de mudar.

![Lista de ajustes da NVIDIA com valor atual e novo](docs/img/ajustes.png)

### Acerta o Windows

Muita gente joga com um monitor de 165 Hz preso em 60 Hz sem saber. O Destrava encontra isso e também cuida do Modo de Jogo, da gravação em segundo plano e do agendamento de GPU.

![Ajustes do Windows, com o monitor passando de 60 para 165 Hz](docs/img/windows.png)

Se a imagem não voltar depois de trocar a frequência, ele desfaz sozinho em 15 segundos.

### Faz um raio-X do PC

Tem problema que programa nenhum resolve: cabo ligado na placa-mãe, placa mal encaixada, Resizable BAR desligado, memória lenta, disco cheio. O raio-X mostra o que está certo e diz como corrigir o resto.

![Raio-X do PC apontando o Resizable BAR desligado](docs/img/raio-x.png)

### Troca o plano de energia

Equilibrado, Alto desempenho ou Desempenho máximo, que o Windows costuma esconder. O programa indica o melhor para o seu processador.

![Aba Energia com os três planos](docs/img/energia.png)

### Mostra quem está pesando

Fechar um programa pesado costuma render mais que qualquer ajuste. Meça e feche ali mesmo.

![Programas que mais usam o processador](docs/img/pesando.png)

### Desliga o que você não usa

Serviços, programas que abrem com o Windows, widgets, Copilot, telemetria e outros. O que você já fez no PC aparece marcado, mesmo que tenha sido por outro caminho.

![Aba Avançado](docs/img/avancado.png)

### Desfaz

Tudo é guardado antes de mudar. Volte uma coisa só ou todas.

![Aba Desfazer](docs/img/desfazer.png)

### Fala 6 idiomas

Português do Brasil, inglês, espanhol, francês, alemão e italiano. O programa abre em português; o seletor fica no canto de cima.

![O programa em seis idiomas](docs/img/idiomas.png)

### Atualiza sozinho

Quando sai uma versão nova aqui, o programa encontra ao abrir, baixa, confere o arquivo e troca. Dá para desligar.

## Como usar

1. [Baixe o `Destrava.exe`](../../releases/latest/download/Destrava.exe) e dê dois cliques.
2. O Windows pede permissão de administrador, porque o programa muda serviços e opções do sistema.
3. Escolha como você joga, confira a lista e clique em **Otimizar agora**.

**O Windows avisou que o programa não é conhecido?** Isso acontece porque o `.exe` ainda não tem assinatura digital. Clique em **Mais informações** e depois em **Executar assim mesmo**. O código está todo aqui, o `.exe` é gerado pelo próprio GitHub e o `SHA256.txt` de cada versão serve para conferir o download.

## O que ele não faz

- Não faz overclock nem mexe em voltagem.
- Não troca o seu driver.
- Não altera arquivos de jogos.
- Não desliga o Defender, o firewall nem o Windows Update.
- Não promete número de FPS. Quem estava com algo errado sente bastante; quem já tinha tudo certo vai notar pouco.

Se houver Vanguard, FACEIT ou EA Javelin instalado, ele não deixa desligar a Integridade de Memória, que esses anti-cheats podem exigir. A lista completa, com o motivo de cada escolha, está em [docs/ajustes.md](docs/ajustes.md).

## Situação dos testes

| Parte | Como foi testada |
| --- | --- |
| Registro, serviços, inicialização e desfazer | Testes automáticos |
| Ajustes da NVIDIA e da Radeon | Drivers simulados, feitos com os cabeçalhos oficiais da NVAPI e da ADLX |
| GeForce RTX 4070 | V-Sync, limite de FPS e filtragem de textura confirmados na versão 1.0.0 |
| Energia, raio-X e Radeon | Só em simulador. Conte o resultado nas [issues](../../issues) |

## Atualizar a cada driver

Só um arquivo muda: [`perfis/perfis.json`](perfis/perfis.json). O passo a passo está em [docs/novo-driver.md](docs/novo-driver.md). Quem já tem o programa recebe o arquivo novo ao abrir.

## Privacidade e segurança

O programa não coleta nem envia dados. Ele só acessa o GitHub, para buscar os perfis e a versão nova, e abre o site do Nerd Raiz quando você clica no banner. Cada `.exe` publicado é gerado pelo próprio GitHub a partir deste código, e qualquer pessoa pode conferir.

## Traduzir

Os textos ficam em [`ui/idiomas`](ui/idiomas), um arquivo por idioma. O português é o original. Achou uma tradução estranha? Corrija o arquivo e envie um *pull request*; `python3 ferramentas/textos.py` confere se falta algo.

## Compilar

No Linux, com Go e `gcc-mingw-w64-x86-64`: `./compilar.sh 1.3.0`. No GitHub, crie uma *tag* `v1.0.0` e a versão é publicada sozinha.

## Quem faz

<a href="https://nerdraiz.com.br"><img src="docs/img/nerd-raiz.png" alt="Nerd Raiz" width="210"></a>

O Destrava é um projeto do [Nerd Raiz](https://nerdraiz.com.br): games, filmes, séries, esports e promoções.

## Licença

Código sob a licença MIT. O nome e o logo Nerd Raiz pertencem ao [Nerd Raiz](https://nerdraiz.com.br). As fontes Russo One e Sora usam a licença OFL. NVIDIA, GeForce, AMD e Radeon são marcas de seus donos, que não têm ligação com este projeto.
