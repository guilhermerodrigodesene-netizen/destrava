//go:build windows

package motor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Registro guarda como cada coisa estava antes da primeira mudança.
type Registro struct {
	ID     string            `json:"id"`
	Titulo string            `json:"titulo"`
	Quando time.Time         `json:"quando"`
	Itens  map[string]Estado `json:"itens"`
}

type Copia struct {
	mu      sync.Mutex
	arquivo string
	Lista   map[string]*Registro `json:"lista"`
}

func AbrirCopia(pasta string) (*Copia, error) {
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		return nil, err
	}
	c := &Copia{arquivo: filepath.Join(pasta, "copia-de-seguranca.json"), Lista: map[string]*Registro{}}
	b, err := os.ReadFile(c.arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, c); err != nil {
		// Nunca apaga uma cópia que não conseguiu ler.
		novo := c.arquivo + ".ilegivel-" + time.Now().Format("20060102-150405")
		if err := os.Rename(c.arquivo, novo); err != nil {
			return nil, err
		}
		c.Lista = map[string]*Registro{}
	}
	if c.Lista == nil {
		c.Lista = map[string]*Registro{}
	}
	return c, nil
}

func (c *Copia) salvar() error {
	b, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		return err
	}
	t := c.arquivo + ".novo"
	f, err := os.Create(t)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(t, c.arquivo)
}

// Aplicar guarda o estado atual em disco e só então muda alguma coisa. Se um
// dos itens falhar, volta os que já tinham mudado.
func (c *Copia) Aplicar(a *Ajuste) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if a.Travado != nil {
		if m := a.Travado(); m != "" {
			return errors.New(m)
		}
	}
	antes := make([]Estado, len(a.Itens))
	for i, it := range a.Itens {
		e, err := it.Controle.Ler()
		if err != nil && !it.Opcional {
			return err
		}
		antes[i] = e
	}
	r := c.Lista[a.ID]
	novo := r == nil
	if novo {
		r = &Registro{ID: a.ID, Titulo: a.Titulo, Itens: map[string]Estado{}}
		c.Lista[a.ID] = r
	}
	mudou := false
	for i, it := range a.Itens {
		if _, ok := r.Itens[it.Chave]; !ok && antes[i] != nil {
			r.Itens[it.Chave] = antes[i]
			mudou = true
		}
	}
	r.Quando = time.Now()
	if mudou || novo {
		if err := c.salvar(); err != nil {
			if novo {
				delete(c.Lista, a.ID)
			}
			return fmt.Errorf("não consegui guardar a cópia de segurança, então nada foi alterado: %w", err)
		}
	}
	for i, it := range a.Itens {
		if antes[i] == nil || it.Controle.Igual(antes[i], it.Alvo) {
			continue
		}
		if err := it.Controle.Gravar(it.Alvo); err != nil && !it.Opcional {
			for j := i; j >= 0; j-- {
				if antes[j] != nil {
					_ = a.Itens[j].Controle.Gravar(antes[j])
				}
			}
			if novo {
				delete(c.Lista, a.ID)
				_ = c.salvar()
			}
			return err
		}
	}
	return c.salvar()
}

// Reverter volta ao estado guardado. Sem cópia (a pessoa já tinha feito o
// ajuste por fora), volta ao padrão do Windows.
func (c *Copia) Reverter(a *Ajuste) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.Lista[a.ID]
	var erros []error
	for _, it := range a.Itens {
		e := it.Padrao
		if r != nil {
			// Se já estava otimizado antes, voltar ao "antes" não mudaria nada.
			if g, ok := r.Itens[it.Chave]; ok && !it.Controle.Igual(g, it.Alvo) {
				e = g
			}
		}
		if err := it.Controle.Gravar(e); err != nil && !it.Opcional {
			erros = append(erros, err)
		}
	}
	if len(erros) > 0 {
		return errors.Join(erros...)
	}
	delete(c.Lista, a.ID)
	return c.salvar()
}

// Desfazer restaura exatamente o que estava guardado.
func (c *Copia) Desfazer(id string, achar func(chave string) Controle) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.Lista[id]
	if r == nil {
		return nil
	}
	var erros []error
	for k, e := range r.Itens {
		ct := achar(k)
		if ct == nil {
			erros = append(erros, fmt.Errorf("%s: não encontrei mais este item no PC", r.Titulo))
			continue
		}
		if err := ct.Gravar(e); err != nil {
			erros = append(erros, fmt.Errorf("%s: %w", r.Titulo, err))
		}
	}
	if len(erros) > 0 {
		return errors.Join(erros...)
	}
	delete(c.Lista, id)
	return c.salvar()
}

func (c *Copia) Historico() []Registro {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := []Registro{}
	for _, r := range c.Lista {
		l = append(l, Registro{ID: r.ID, Titulo: r.Titulo, Quando: r.Quando})
	}
	sort.Slice(l, func(i, j int) bool { return l[i].Quando.After(l[j].Quando) })
	return l
}

// Localizar encontra o controle de uma chave da cópia de segurança. Itens do
// registro só valem se fizerem parte da lista do programa: assim um arquivo
// adulterado não consegue mandar gravar em outro lugar do Windows.
func Localizar(conhecidos []*Ajuste) func(string) Controle {
	m := map[string]Controle{}
	for _, a := range conhecidos {
		for _, i := range a.Itens {
			m[i.Chave] = i.Controle
		}
	}
	for _, p := range ProgramasNoInicio() {
		m[p.item.Chave] = p.item.Controle
	}
	return func(k string) Controle {
		if c, ok := m[k]; ok {
			return c
		}
		if k == "energia" {
			return energia{}
		}
		if d, ok := strings.CutPrefix(k, "tela/"); ok {
			return frequencia{d}
		}
		if k == "plano" {
			return trocaPlano{}
		}
		if k == "amd/freesync" {
			return freeSync{}
		}
		if strings.HasPrefix(k, "inicio/") {
			return nada{} // o programa foi desinstalado
		}
		return nil
	}
}

type nada struct{}

func (nada) Ler() (Estado, error)   { return semValor, nil }
func (nada) Gravar(Estado) error    { return nil }
func (nada) Igual(_, _ Estado) bool { return true }

// AjusteDoInicio transforma um programa da inicialização em ajuste.
func AjusteDoInicio(id string) *Ajuste {
	for _, p := range ProgramasNoInicio() {
		if p.ID == id && !p.Travado {
			return &Ajuste{ID: p.ID, Titulo: fmt.Sprintf("%s não abre com o Windows", p.Nome), Itens: []Item{p.item}}
		}
	}
	return nil
}
