// Montar junta a interface, as fontes e o logo num HTML só, que vai dentro do .exe.
// Rode na raiz: go run ./ferramentas/montar
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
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
	var l bytes.Buffer
	l.WriteString("{")
	for i, id := range []string{"en", "es", "fr", "de", "it"} {
		d, err := os.ReadFile("ui/idiomas/" + id + ".json")
		if err != nil {
			log.Fatal(err)
		}
		if i > 0 {
			l.WriteString(",")
		}
		l.WriteString(id + ":")
		if err := json.Compact(&l, bytes.ReplaceAll(d, []byte("</"), []byte("<\\/"))); err != nil {
			log.Fatalf("%s.json: %v", id, err)
		}
	}
	l.WriteString("}")
	h = strings.Replace(h, "/*IDIOMAS*/{}", l.String(), 1)
	if len(h) > 1<<21-1024 {
		log.Fatal("interface maior que o limite de 2 MB do WebView2")
	}
	if err := os.WriteFile("ui/pronta.html", []byte(h), 0o644); err != nil {
		log.Fatal(err)
	}
}
