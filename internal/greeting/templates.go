package greeting

import (
	"fmt"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

type TemplateConfig struct {
	Version string            `yaml:"version"`
	Styles  map[string][]string `yaml:"styles"`
}

type TemplateManager struct {
	mu           sync.RWMutex
	templates    map[string][]string
	lastModified time.Time
	filePath     string
}

func NewTemplateManager(filePath string) *TemplateManager {
	tm := &TemplateManager{
		templates: make(map[string][]string),
		filePath:  filePath,
	}
	// 首次加载（失败则用内置模板）
	if err := tm.Reload(); err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  无法加载 %s，使用内置模板: %v\n", filePath, err)
		tm.templates = builtinTemplates
	}
	return tm
}

func (tm *TemplateManager) Reload() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	data, err := os.ReadFile(tm.filePath)
	if err != nil {
		// 降级：保留旧模板
		if len(tm.templates) == 0 {
			tm.templates = builtinTemplates
		}
		return fmt.Errorf("读取模板文件失败: %w", err)
	}

	var cfg TemplateConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析YAML失败: %w", err)
	}

	if len(cfg.Styles) == 0 {
		return fmt.Errorf("模板配置为空")
	}

	tm.templates = cfg.Styles
	tm.lastModified = time.Now()
	return nil
}

func (tm *TemplateManager) GetStyle(style string) ([]string, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	tmpls, ok := tm.templates[style]
	return tmpls, ok
}

func (tm *TemplateManager) Styles() []string {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	styles := make([]string, 0, len(tm.templates))
	for style := range tm.templates {
		styles = append(styles, style)
	}
	return styles
}