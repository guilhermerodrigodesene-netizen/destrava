//go:build windows && !teste

// Destrava ajusta a placa de vídeo e o Windows para jogos.
package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed ui/pronta.html
var pagina string

func init() { runtime.LockOSThread() }

const titulo = "Destrava"

var (
	u32 = windows.NewLazySystemDLL("user32.dll")
	dwm = windows.NewLazySystemDLL("dwmapi.dll")
)

func caixa(texto string, tipo uint32) int32 {
	t, _ := windows.UTF16PtrFromString(texto)
	c, _ := windows.UTF16PtrFromString(titulo)
	r, _ := windows.MessageBox(0, t, c, tipo)
	return r
}

func jaAberto() bool {
	n, _ := windows.UTF16PtrFromString("Local\\DestravaAberto")
	h0, err := windows.CreateMutex(nil, false, n)
	if err != windows.ERROR_ALREADY_EXISTS {
		return false
	}
	windows.CloseHandle(h0)
	t, _ := windows.UTF16PtrFromString(titulo)
	if h, _, _ := u32.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(t))); h != 0 {
		u32.NewProc("ShowWindow").Call(h, 9)
		u32.NewProc("SetForegroundWindow").Call(h)
	}
	return true
}

func main() {
	limparAntigo()
	// Ao reabrir depois de atualizar, espera a janela antiga fechar.
	for i := 0; jaAberto(); i++ {
		if len(os.Args) < 2 || os.Args[1] != "--reabrir" || i > 40 {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	if !webview2Instalado() {
		if caixa("Falta um componente gratuito da Microsoft, o WebView2, que desenha a janela do programa.\n\nQuer baixar agora do site da Microsoft? Depois de instalar, abra o Destrava de novo.\n\n----\nA free Microsoft component, WebView2, is missing. Download it now, then open Destrava again?", windows.MB_YESNO|windows.MB_ICONINFORMATION) == 6 {
			_ = abrirNoNavegador("https://go.microsoft.com/fwlink/p/?LinkId=2124703")
		}
		return
	}
	api, err := NovaAPI()
	if err != nil {
		caixa("O Destrava não conseguiu abrir.\nDestrava could not start.\n\n"+err.Error(), windows.MB_ICONERROR)
		return
	}
	os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "FF0B0F24")

	escala := 1.0
	if p := u32.NewProc("GetDpiForSystem"); p.Find() == nil {
		if d, _, _ := p.Call(); d > 0 {
			escala = float64(d) / 96
		}
	}
	metrica := func(i uintptr) float64 {
		v, _, _ := u32.NewProc("GetSystemMetrics").Call(i)
		return float64(v)
	}
	larg, alt := min(1220*escala, metrica(0)*0.96), min(820*escala, metrica(1)*0.9)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "Destrava", "janela"),
		WindowOptions: webview2.WindowOptions{
			Title: titulo, Width: uint(larg), Height: uint(alt), IconId: 1, Center: true,
		},
	})
	if w == nil {
		caixa("O Destrava não conseguiu abrir a janela. Reinstale o WebView2 da Microsoft e tente de novo.\n\nDestrava could not open its window. Reinstall Microsoft WebView2 and try again.", windows.MB_ICONERROR)
		return
	}
	defer w.Destroy()
	h := uintptr(w.Window())
	um, cor := uint32(1), uint32(0x00240F0B) // BGR do fundo
	atributo := dwm.NewProc("DwmSetWindowAttribute")
	atributo.Call(h, 20, uintptr(unsafe.Pointer(&um)), 4)
	atributo.Call(h, 35, uintptr(unsafe.Pointer(&cor)), 4)
	w.SetSize(int(min(980*escala, larg)), int(min(640*escala, alt)), webview2.HintMin)

	_ = w.Bind("_fechar", func() { w.Terminate() })
	_ = w.Bind("_reabrir", func() {
		if eu, err := os.Executable(); err == nil && exec.Command(eu, "--reabrir").Start() == nil {
			w.Terminate()
		}
	})
	_ = w.Bind("_chamar", func(id int, metodo, dados string) {
		go func() {
			r, err := api.Chamar(metodo, []byte(dados))
			erro := ""
			if err != nil {
				erro = err.Error()
			}
			b, e := json.Marshal(r)
			if e != nil {
				b = []byte("null")
			}
			m, _ := json.Marshal(erro)
			w.Dispatch(func() {
				w.Eval("window._responder(" + strconv.Itoa(id) + "," + string(b) + "," + string(m) + ")")
			})
		}()
	})
	w.SetHtml(pagina)
	w.Run()
	u32.NewProc("ShowWindow").Call(h, 0)
	api.encerrar()
}
