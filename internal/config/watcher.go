package config

import (
	"context"
	"os"
	"time"

	"golang.org/x/sync/singleflight"
)

// Watcher 监控配置文件变更（简化版，生产环境建议用 fsnotify）
type Watcher struct {
	filePath string
	interval time.Duration
	onChange func()
	sf       singleflight.Group
	lastMod  time.Time
}

func NewWatcher(filePath string, interval time.Duration, onChange func()) *Watcher {
	return &Watcher{
		filePath: filePath,
		interval: interval,
		onChange: onChange,
	}
}

func (w *Watcher) Start(ctx context.Context) {
	if w.onChange == nil {
		return
	}

	// 初始检测
	w.checkAndReload()

	// 启动监控循环
	ticker := time.NewTicker(w.interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.checkAndReload()
			}
		}
	}()
}

func (w *Watcher) checkAndReload() {
	_, _, _ = w.sf.Do("reload", func() (interface{}, error) {
		fi, err := os.Stat(w.filePath)
		if err != nil {
			return nil, nil // 文件不存在不报错
		}

		// 仅当修改时间变化时触发重载
		if fi.ModTime().After(w.lastMod) {
			w.lastMod = fi.ModTime()
			w.onChange()
		}
		return nil, nil
	})
}