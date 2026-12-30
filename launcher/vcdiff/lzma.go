package vcdiff

import (
	"bytes"
	"io"

	"github.com/ulikunitz/xz/lzma"
)

// compacta abre una de las tres secciones comprimidas de un parche. xdelta3 usa
// un solo flujo xz por sección, repartido entre todas las ventanas y sin cerrar:
// se salta su cabecera y se leen los bloques LZMA2 según llegan.
type compacta struct {
	entra bytes.Buffer
	lee   *lzma.Reader2
}

func (c *compacta) abrir(b []byte) ([]byte, error) {
	t := &trozo{b: b}
	n, err := numero(t)
	if err != nil || n > 1<<28 {
		return nil, Roto
	}
	b = b[t.p:]
	if c.lee == nil {
		const cabecera = 12
		if len(b) <= cabecera || !bytes.HasPrefix(b, []byte("\xfd7zXZ\x00")) {
			return nil, Roto
		}
		b = b[cabecera:]
		bloque := (int(b[0]) + 1) * 4
		if b[0] == 0 || len(b) < bloque {
			return nil, Roto
		}
		c.entra.Write(b[bloque:])
		if c.lee, err = (lzma.Reader2Config{DictCap: 1 << 26}).NewReader2(&c.entra); err != nil {
			return nil, Roto
		}
	} else {
		c.entra.Write(b)
	}
	sale := make([]byte, n)
	_, err = io.ReadFull(c.lee, sale)
	return sale, err
}
