//go:build windows

// Package motor lê e altera as configurações do driver e do Windows.
//
// Tudo o que o programa muda é um Controle: algo que sabe ler o próprio estado
// e gravar um estado de volta. É isso que permite desfazer qualquer ajuste.
package motor

import (
	"encoding/json"
	"errors"
)

// Estado é a fotografia de um controle, guardada em JSON na cópia de segurança.
type Estado = json.RawMessage

var ErrIndisponivel = errors.New("não disponível neste PC")

type Controle interface {
	Ler() (Estado, error)
	Gravar(Estado) error
	// Igual diz se o estado atual já equivale ao desejado.
	Igual(atual, alvo Estado) bool
}

type Item struct {
	Chave    string
	Controle Controle
	Alvo     Estado // valor otimizado
	Padrao   Estado // valor de fábrica, usado quando não há cópia de segurança
	Opcional bool   // se este driver não tiver a opção, segue sem ela
}

type Ajuste struct {
	ID       string
	Grupo    string
	Titulo   string
	Explica  string
	Ganho    string // alto, medio, baixo, preferencia
	Aviso    string
	Reinicia bool
	Texto    func() string // descreve o estado atual
	Novo     string        // descreve o estado otimizado
	Travado  func() string // motivo para não deixar ligar
	Itens    []Item
}

func js(v any) Estado { b, _ := json.Marshal(v); return b }

// Feito diz se o ajuste já está aplicado, não importa quem aplicou.
func (a *Ajuste) Feito() (bool, error) {
	if len(a.Itens) == 0 {
		return false, ErrIndisponivel
	}
	for _, i := range a.Itens {
		e, err := i.Controle.Ler()
		if err != nil && i.Opcional {
			continue
		}
		if err != nil {
			return false, err
		}
		if !i.Opcional && !i.Controle.Igual(e, i.Alvo) {
			return false, nil
		}
	}
	return true, nil
}

func novoItem(chave string, c Controle, alvo, padrao Estado) Item {
	return Item{Chave: chave, Controle: c, Alvo: alvo, Padrao: padrao}
}
