package emoji

import "fmt"

func Fireworks() string      { return "🎆" }
func Sparkler() string       { return "🎇" }
func RedEnvelope() string    { return "🧧" }
func Lantern() string        { return "🏮" }
func Snake() string          { return "🐍" }
func Sparkles() string       { return "✨" }
func PartyPopper() string    { return "🎉" }
func Explosion() string      { return "💥" }
func Star() string           { return "⭐" }
func TigerFace() string      { return "🐯" }
func Dragon() string         { return "🐉" }

func Format(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}