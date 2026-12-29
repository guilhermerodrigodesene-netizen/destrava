//go:build windows

package motor

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

type estadoServico struct {
	Inicio   uint32 `json:"inicio"`
	Atrasado bool   `json:"atrasado,omitempty"`
	Rodando  bool   `json:"rodando,omitempty"`
}

type servico struct{ nome string }

func abrirServico(nome string, acesso uint32) (*mgr.Service, func(), error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, nil, err
	}
	p, err := windows.UTF16PtrFromString(nome)
	if err != nil {
		windows.CloseServiceHandle(scm)
		return nil, nil, err
	}
	h, err := windows.OpenService(scm, p, acesso)
	if err != nil {
		windows.CloseServiceHandle(scm)
		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return nil, nil, ErrIndisponivel
		}
		return nil, nil, err
	}
	s := &mgr.Service{Name: nome, Handle: h}
	return s, func() { s.Close(); windows.CloseServiceHandle(scm) }, nil
}

func existeServico(nome string) bool {
	_, fechar, err := abrirServico(nome, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false
	}
	fechar()
	return true
}

func (s servico) Ler() (Estado, error) {
	h, fechar, err := abrirServico(s.nome, windows.SERVICE_QUERY_CONFIG|windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return nil, err
	}
	defer fechar()
	c, err := h.Config()
	if err != nil {
		return nil, err
	}
	q, err := h.Query()
	if err != nil {
		return nil, err
	}
	return js(estadoServico{c.StartType, c.DelayedAutoStart, q.State == svc.Running}), nil
}

func (s servico) Gravar(e Estado) error {
	var a estadoServico
	if err := json.Unmarshal(e, &a); err != nil {
		return err
	}
	if a.Inicio < 2 || a.Inicio > 4 {
		return fmt.Errorf("tipo de início inválido para %s", s.nome)
	}
	h, fechar, err := abrirServico(s.nome, windows.SERVICE_CHANGE_CONFIG|windows.SERVICE_QUERY_STATUS|windows.SERVICE_START|windows.SERVICE_STOP)
	if err != nil {
		return err
	}
	defer fechar()
	const manter = windows.SERVICE_NO_CHANGE
	if err := windows.ChangeServiceConfig(h.Handle, manter, a.Inicio, manter, nil, nil, nil, nil, nil, nil, nil); err != nil {
		return err
	}
	if a.Inicio == windows.SERVICE_AUTO_START {
		d := windows.SERVICE_DELAYED_AUTO_START_INFO{}
		if a.Atrasado {
			d.IsDelayedAutoStartUp = 1
		}
		_ = windows.ChangeServiceConfig2(h.Handle, windows.SERVICE_CONFIG_DELAYED_AUTO_START_INFO, (*byte)(unsafe.Pointer(&d)))
	}
	q, err := h.Query()
	if err != nil {
		return err
	}
	switch {
	case a.Rodando && q.State == svc.Stopped:
		// Alguns serviços só sobem quando algo os chama; não é falha.
		_ = h.Start()
	case !a.Rodando && q.State == svc.Running:
		if _, err := h.Control(svc.Stop); err != nil {
			return nil // o Windows não deixa parar agora; vale ao reiniciar
		}
		for i := 0; i < 30; i++ {
			if q, err := h.Query(); err != nil || q.State == svc.Stopped {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	return nil
}

func (s servico) Igual(atual, alvo Estado) bool {
	var a, b estadoServico
	return json.Unmarshal(atual, &a) == nil && json.Unmarshal(alvo, &b) == nil && a.Inicio == b.Inicio
}

func (s servico) texto() string {
	e, err := s.Ler()
	if err != nil {
		return ""
	}
	var a estadoServico
	_ = json.Unmarshal(e, &a)
	t := map[uint32]string{2: "Inicia com o Windows", 3: "Inicia sob demanda", 4: "Desativado"}[a.Inicio]
	if a.Rodando {
		t += ", rodando agora"
	}
	return t
}
