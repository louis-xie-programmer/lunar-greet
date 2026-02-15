package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	AppName      string
	AppVersion   string
	TemplateFile string
}

func Load() *Config {
	wd, _ := os.Getwd()
	templateFile := filepath.Join(wd, "templates.yaml")
	
	// 检查文件是否存在，不存在则尝试创建默认模板
	if _, err := os.Stat(templateFile); os.IsNotExist(err) {
		// 尝试从 home 目录加载
		home, _ := os.UserHomeDir()
		templateFile = filepath.Join(home, ".lunar-greet", "templates.yaml")
	}
	
	return &Config{
		AppName:      "lunar-greet",
		AppVersion:   "1.1.0",
		TemplateFile: templateFile,
	}
}

// EnsureDir 确保目录存在
func EnsureDir(path string) error {
	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, 0755)
	}
	return nil
}