//go:build windows && teste

// Versão sem janela, usada pelos testes: lê um pedido por linha e responde em JSON.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/guilhermerodrigodesene-netizen/destrava/motor"
)

func main() {
	api, err := NovaAPI()
	if err != nil {
		fmt.Println("ERRO", err)
		os.Exit(1)
	}
	if u := os.Getenv("DESTRAVA_GITHUB"); u != "" {
		enderecoAPI, enderecoArquivos = u+"/api/", u+"/arq/"
	}
	switch os.Getenv("DESTRAVA_PLACA") {
	case "nvidia":
		api.sis.Placa = &motor.Placa{Marca: "nvidia", Nome: "NVIDIA GeForce RTX " + os.Getenv("RTX"), Driver: "621.47", MB: 8192}
		api.sis.Monitor = &motor.Monitor{Hz: 144, HzMax: 144, Principal: true}
	case "amd":
		api.sis.Placa = &motor.Placa{Marca: "amd", Nome: "Radeon de teste", Driver: "26.12.1", MB: 16384}
		api.sis.Monitor = &motor.Monitor{Hz: 144, HzMax: 144, Principal: true}
	}
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		m, d, _ := strings.Cut(strings.TrimSpace(s.Text()), " ")
		r, err := api.Chamar(m, []byte(d))
		t := ""
		if err != nil {
			t = err.Error()
		}
		b, _ := json.Marshal(map[string]any{"metodo": m, "ok": r, "erro": t})
		fmt.Println(string(b))
	}
}
