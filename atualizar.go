//go:build windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/guilhermerodrigodesene-netizen/destrava/perfis"
)

// Endereços fixos do repositório. Só os testes trocam estes valores.
var (
	enderecoAPI      = "https://api.github.com/repos/"
	enderecoArquivos = "https://github.com/"
)

type lancamento struct {
	versao, url, sha string
}

// ultimaVersao consulta o último lançamento no GitHub.
func ultimaVersao() (*lancamento, error) {
	b, err := baixar(enderecoAPI+Repositorio+"/releases/latest", 1<<20)
	if err != nil {
		return nil, err
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Nome   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	l := &lancamento{versao: strings.TrimPrefix(r.Tag, "v")}
	for _, a := range r.Assets {
		if a.Nome == "Destrava.exe" {
			l.url, l.sha = a.URL, strings.TrimPrefix(a.Digest, "sha256:")
		}
	}
	return l, nil
}

// instalar baixa a versão nova, confere e troca o próprio .exe. O programa
// aberto segue funcionando; a versão nova vale na próxima abertura.
func (a *API) instalar() error {
	a.instalaMu.Lock()
	defer a.instalaMu.Unlock()
	l, err := ultimaVersao()
	if err != nil {
		return errors.New("não consegui falar com o GitHub. Veja sua internet e tente de novo")
	}
	if !perfis.MaisNovo(Versao, l.versao) || l.versao == a.instalada {
		return nil
	}
	if !strings.HasPrefix(l.url, enderecoArquivos+Repositorio+"/releases/download/") || len(l.sha) != 64 {
		return errors.New("a versão nova está incompleta no GitHub, então nada foi trocado")
	}
	eu, err := os.Executable()
	if err != nil {
		return err
	}
	novo, velho := eu+".novo", eu+".antigo"
	defer os.Remove(novo)
	if err := baixarPara(l.url, novo, l.sha); err != nil {
		return err
	}
	_ = os.Remove(velho)
	if err := os.Rename(eu, velho); err != nil {
		return fmt.Errorf("o Windows não deixou trocar o programa nesta pasta: %w", err)
	}
	if err := os.Rename(novo, eu); err != nil {
		if e := os.Rename(velho, eu); e != nil {
			return fmt.Errorf("a troca falhou; renomeie %s para %s", filepath.Base(velho), filepath.Base(eu))
		}
		return err
	}
	a.instalada = l.versao
	return nil
}

func baixarPara(url, destino, sha string) error {
	c := &http.Client{Timeout: 5 * time.Minute}
	r, err := c.Get(url)
	if err != nil {
		return errors.New("o download parou no meio. Tente de novo")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("o GitHub respondeu com erro %d", r.StatusCode)
	}
	f, err := os.Create(destino)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, 200<<20))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return errors.New("o download parou no meio. Tente de novo")
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), sha) {
		return errors.New("o arquivo baixado não confere com o original, então foi descartado")
	}
	return nil
}

func limparAntigo() {
	if eu, err := os.Executable(); err == nil {
		_ = os.Remove(eu + ".antigo")
	}
}
