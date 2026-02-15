package greeting

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"

	"github.com/louis-xie-programmer/lunar-greet/internal/config"
)

type Generator struct {
	tmplMgr *TemplateManager
	rand    *rand.Rand
	mu      sync.Mutex
}

func NewGenerator(cfg *config.Config) *Generator {
	tmplMgr := NewTemplateManager(cfg.TemplateFile)

	// 启动热重载监控（简化实现）
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		for range ticker.C {
			_ = tmplMgr.Reload() // 错误静默处理，保留旧模板
		}
	}()

	return &Generator{
		tmplMgr: tmplMgr,
		rand:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *Generator) Generate(ctx context.Context, style string, count int) ([]string, error) {
	tmpls, ok := g.tmplMgr.GetStyle(style)
	if !ok {
		return nil, errors.New("unsupported style: " + style + " (supported: " +
			g.SupportedStylesString() + ")")
	}

	results := make(chan string, count)
	var wg sync.WaitGroup

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			case results <- g.randomPick(tmpls):
			}
		}()
	}

	go func() { wg.Wait(); close(results) }()

	var greetings []string
	for msg := range results {
		select {
		case <-ctx.Done():
			return greetings, ctx.Err()
		default:
			greetings = append(greetings, msg)
		}
	}
	return greetings, nil
}

func (g *Generator) randomPick(list []string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return list[g.rand.Intn(len(list))]
}

func (g *Generator) SupportedStyles() []string {
	return g.tmplMgr.Styles()
}

func (g *Generator) SupportedStylesString() string {
	styles := g.SupportedStyles()
	result := ""
	for i, s := range styles {
		if i > 0 {
			result += "|"
		}
		result += s
	}
	return result
}
