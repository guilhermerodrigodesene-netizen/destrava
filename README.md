# Destrava

Programa para Windows que identifica sua placa de vídeo (NVIDIA ou Radeon) e ajusta o driver e o Windows para jogos.

![Tela do Destrava](docs/tela.png)

## Baixar

1. Abra a página de [versões](../../releases/latest) e baixe o `Destrava.exe`.
2. Dê dois cliques. Não precisa instalar.
3. O Windows pede permissão de administrador, porque o programa muda serviços e opções do sistema.

O SmartScreen pode avisar que o aplicativo não é conhecido, já que o `.exe` não tem assinatura digital paga. Clique em **Mais informações** e **Executar assim mesmo**. O arquivo `SHA256.txt` de cada versão serve para conferir se o download é o original.

Funciona no Windows 10 e no 11, 64 bits. A janela usa o WebView2 da Microsoft, que já vem no Windows 11; se faltar, o programa oferece o link.

## O que ele faz

- **Otimizar:** preenche o painel da NVIDIA ou da AMD em três modos (Competitivo, Equilibrado e Qualidade). Mostra cada valor atual e o novo antes de mudar.
- **Raio-X do PC:** acha problemas de cabo, encaixe, BIOS, memória e disco que derrubam o FPS.
- **Energia:** troca o plano do Windows e impede placa, USB e disco de economizar energia.
- **Avançado:** serviços, programas que abrem com o Windows e recursos que rodam em segundo plano. O que já está feito no PC aparece marcado.
- **Desfazer:** guarda como estava antes de cada mudança e volta uma ou todas.
- **Atualizações:** baixa a versão nova do GitHub, confere o arquivo e troca sozinho.
- **Medir:** mostra quais programas estão pesando agora e deixa fechar por ali.

A lista completa, com o motivo de cada escolha, está em [docs/ajustes.md](docs/ajustes.md).

## O que ele não faz

Não faz overclock, não troca o driver, não altera arquivos de jogos e não desliga Defender, firewall nem Windows Update. Se houver Vanguard, FACEIT ou EA Javelin instalado, ele não deixa desligar a Integridade de Memória.

## Situação dos testes

| Parte | Como foi testada |
| --- | --- |
| Registro, serviços, inicialização e desfazer | Testes automáticos |
| Ajustes da NVIDIA e da Radeon | Drivers simulados, feitos com os cabeçalhos oficiais da NVAPI e da ADLX |
| GeForce RTX 4070 | V-Sync, limite de FPS e filtragem de textura confirmados na versão 1.0.0 |
| Radeon de verdade | Ainda não. Conte o resultado nas *issues* |

## Atualizar a cada driver

Só um arquivo muda: [`perfis/perfis.json`](perfis/perfis.json). O passo a passo está em [docs/novo-driver.md](docs/novo-driver.md). Quem já tem o programa recebe o arquivo novo ao abrir.

## Privacidade e segurança

O programa não coleta nem envia dados. Ele só acessa o GitHub, para buscar os perfis e a versão nova, e abre o site do Nerd Raiz quando você clica no banner. Cada `.exe` publicado é gerado pelo próprio GitHub a partir deste código, e qualquer pessoa pode conferir.

## Compilar

No Linux, com Go e `gcc-mingw-w64-x86-64`: `./compilar.sh 1.0.0`. No GitHub, crie uma *tag* `v1.0.0` e a versão é publicada sozinha.

## Licença

Código sob a licença MIT. O nome e o logo Nerd Raiz pertencem ao [Nerd Raiz](https://nerdraiz.com.br). As fontes Russo One e Sora usam a licença OFL. NVIDIA, GeForce, AMD e Radeon são marcas de seus donos, que não têm ligação com este projeto.
