package perfis

import (
	"encoding/binary"
	"testing"
)

func pente(tam, max, uso int, tipo byte) []byte {
	e := make([]byte, 0x22)
	e[0], e[1], e[0x12] = 17, 0x22, tipo
	binary.LittleEndian.PutUint16(e[0x0C:], uint16(tam))
	binary.LittleEndian.PutUint16(e[0x15:], uint16(max))
	binary.LittleEndian.PutUint16(e[0x20:], uint16(uso))
	return append(e, "Fabricante\x00Modelo\x00\x00"...)
}

func TestMemoria(t *testing.T) {
	b := make([]byte, 8)
	b = append(b, 0, 4, 0, 0, 0, 0) // outra estrutura, sem textos
	b = append(b, pente(8192, 3200, 2133, 0x1A)...)
	b = append(b, pente(0, 0, 0, 2)...) // encaixe vazio
	b = append(b, pente(8192, 3200, 2133, 0x1A)...)
	if m := LerSMBIOS(b); m != (Memoria{2, "DDR4", 2133, 3200}) {
		t.Fatalf("%+v", m)
	}
	for i := range b { // tabela cortada não pode derrubar o programa
		LerSMBIOS(b[:i])
	}
}
