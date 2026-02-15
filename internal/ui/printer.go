package ui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
)

type Printer struct {
	out      io.Writer
	hasColor bool
}

func NewPrinter(out io.Writer) *Printer {
	hasColor := isatty.IsTerminal(os.Stdout.Fd())
	return &Printer{out: out, hasColor: hasColor}
}

func (p *Printer) colorize(color, s string) string {
	if !p.hasColor {
		return s
	}
	return color + s + colorReset
}

func (p *Printer) Title(text string) {
	fmt.Fprintln(p.out, p.colorize(colorCyan, strings.Repeat("=", 50)))
	fmt.Fprintln(p.out, p.colorize(colorCyan, text))
	fmt.Fprintln(p.out, p.colorize(colorCyan, strings.Repeat("=", 50)))
	fmt.Fprintln(p.out)
}

func (p *Printer) Section(title string) {
	fmt.Fprintln(p.out, p.colorize(colorPurple, "▸ "+title))
	fmt.Fprintln(p.out)
}

func (p *Printer) Info(label, value string) {
	fmt.Fprintf(p.out, "  %s %s: %s\n",
		p.colorize(colorBlue, "ℹ️"),
		p.colorize(colorWhite, label),
		p.colorize(colorGreen, value),
	)
}

func (p *Printer) Greeting(text string) {
	fmt.Fprintf(p.out, "  %s %s\n",
		p.colorize(colorYellow, "💬"),
		p.colorize(colorYellow, text),
	)
}

func (p *Printer) Countdown(days, hours int) {
	emoji := "🧧"
	if days == 0 {
		emoji = "🎆"
	}
	fmt.Fprintf(p.out, "  %s %s 剩余 %s%d天%d小时%s\n",
		p.colorize(colorRed, emoji),
		p.colorize(colorWhite, "春节倒计时"),
		p.colorize(colorRed, ""),
		days,
		hours,
		colorReset,
	)
}

func (p *Printer) Success(text string) {
	fmt.Fprintf(p.out, "\n%s %s\n\n",
		p.colorize(colorGreen, "✅"),
		p.colorize(colorGreen, text),
	)
}

func (p *Printer) Tip(text string) {
	fmt.Fprintf(p.out, "\n%s %s\n",
		p.colorize(colorCyan, "💡"),
		p.colorize(colorCyan, text),
	)
}

func (p *Printer) ClearScreen() {
	fmt.Fprint(p.out, "\033[2J\033[H")
}