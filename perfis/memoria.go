package perfis

import "encoding/binary"

// Memoria resume os pentes instalados.
type Memoria struct {
	Pentes int    `json:"pentes"`
	Tipo   string `json:"tipo"`   // DDR4, DDR5...
	Mhz    int    `json:"mhz"`    // velocidade em uso
	Maximo int    `json:"maximo"` // velocidade anunciada pelo pente
}

// LerSMBIOS procura os pentes de memória na tabela que a placa-mãe entrega ao
// Windows (estruturas do tipo 17 da norma SMBIOS).
func LerSMBIOS(b []byte) Memoria {
	var m Memoria
	if len(b) < 8 {
		return m
	}
	b = b[8:] // cabeçalho do Windows
	for len(b) >= 4 {
		tipo, tam := b[0], int(b[1])
		if tam < 4 || tam > len(b) {
			break
		}
		e := b[:tam]
		if tipo == 17 && tam >= 0x17 && binary.LittleEndian.Uint16(e[0x0C:]) != 0 {
			m.Pentes++
			if n := map[byte]string{0x18: "DDR3", 0x1A: "DDR4", 0x1E: "LPDDR4", 0x22: "DDR5", 0x23: "LPDDR5"}[e[0x12]]; n != "" {
				m.Tipo = n
			}
			max := int(binary.LittleEndian.Uint16(e[0x15:]))
			uso := max
			if tam >= 0x22 {
				uso = int(binary.LittleEndian.Uint16(e[0x20:]))
			}
			if uso > 0 && uso < 0xFFFF && (m.Mhz == 0 || uso < m.Mhz) {
				m.Mhz = uso
			}
			if max > 0 && max < 0xFFFF && (m.Maximo == 0 || max < m.Maximo) {
				m.Maximo = max
			}
		}
		// Depois da estrutura vêm textos terminados por dois zeros.
		i := tam
		for i+1 < len(b) && (b[i] != 0 || b[i+1] != 0) {
			i++
		}
		if i+2 > len(b) {
			break
		}
		b = b[i+2:]
	}
	return m
}
