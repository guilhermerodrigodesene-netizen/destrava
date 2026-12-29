# Quando sair um driver novo

1. Leia as notas da versão, principalmente a parte de problemas conhecidos:
   [NVIDIA](https://www.nvidia.com/pt-br/drivers/) ou [AMD](https://www.amd.com/pt/support/download/drivers.html).
2. Em `perfis/perfis.json`, mude `ultimo` e `data` da marca.
3. Se houver problema sério, acrescente um item em `avisos` com a faixa de versões (`de` e `ate`), um texto curto, a versão indicada e o link da fonte. Se o driver novo resolveu um problema antigo, confira se o `ate` do aviso termina antes dele.
4. Aumente `versao` no topo, no formato `AAAA.MM.DD`. Sem isso ninguém recebe a mudança.
5. Rode `go test ./perfis`. O GitHub também roda sozinho.

O programa recusa chaves e valores que não estejam na lista de `perfis/perfis.go`. Para criar um ajuste que ainda não existe, é preciso mudar o código e lançar uma versão nova do `.exe`.

O banner do Nerd Raiz também está nesse arquivo: dá para trocar o texto, o botão e o link. O link só pode apontar para `nerdraiz.com.br`.

Ao criar um texto novo no aviso, acrescente a tradução em `ui/idiomas/*.json`. Sem ela, o aviso aparece em português.
