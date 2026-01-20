package printer

import (
	"fmt"
	"io"
)

type Printer struct {
}

func NewPrinter() Printer {
	return Printer{}
}

func (p *Printer) Print(w io.Writer, msg string) {
	fmt.Fprintln(w, msg)
}
