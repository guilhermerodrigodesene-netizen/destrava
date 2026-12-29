// Montar junta a interface, as fontes e o logo num HTML só, que vai dentro do .exe.
// Rode na raiz: go run ./ferramentas/montar
package main

import (
	"encoding/base64"
	"log"
	"os"
	"strings"
)

func main() {
	b, err := os.ReadFile("ui/index.html")
	if err != nil {
		log.Fatal(err)
	}
	h := string(b)
	for a, tipo := range map[string]string{"fontes/russo.woff2": "font/woff2", "fontes/sora.woff2": "font/woff2", "nerdraiz.webp": "image/webp"} {
		d, err := os.ReadFile("ui/" + a)
		if err != nil {
			log.Fatal(err)
		}
		if !strings.Contains(h, a) {
			log.Fatalf("%s não é usado no index.html", a)
		}
		h = strings.ReplaceAll(h, a, "data:"+tipo+";base64,"+base64.StdEncoding.EncodeToString(d))
	}
	if len(h) > 1<<21-1024 {
		log.Fatal("interface maior que o limite de 2 MB do WebView2")
	}
	if err := os.WriteFile("ui/pronta.html", []byte(h), 0o644); err != nil {
		log.Fatal(err)
	}
}
