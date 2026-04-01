package output

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Printer wraps an io.Writer and provides structured output helpers.
type Printer struct {
	w io.Writer
}

func New(w io.Writer) *Printer {
	return &Printer{w: w}
}

func Default() *Printer {
	return &Printer{w: os.Stdout}
}

// Section prints a bracketed section header, e.g. [VNET].
func (p *Printer) Section(name string) {
	fmt.Fprintf(p.w, "\n[%s]\n", strings.ToUpper(name))
}

func (p *Printer) Printf(format string, args ...any) {
	fmt.Fprintf(p.w, format, args...)
}

func (p *Printer) Println(msg string) {
	fmt.Fprintln(p.w, msg)
}

// Indent writes a formatted line prefixed with (level * 2) spaces.
func (p *Printer) Indent(level int, format string, args ...any) {
	prefix := strings.Repeat("  ", level)
	fmt.Fprintf(p.w, prefix+format+"\n", args...)
}

func (p *Printer) Blank() {
	fmt.Fprintln(p.w)
}
