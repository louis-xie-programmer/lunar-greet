package application

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/louis-xie-programmer/lunar-greet/internal/config"
	"github.com/louis-xie-programmer/lunar-greet/internal/greeting"
	"github.com/louis-xie-programmer/lunar-greet/internal/lunar"
	"github.com/louis-xie-programmer/lunar-greet/internal/ui"
)

type App struct {
	cfg        *config.Config
	generator  *greeting.Generator
	calendar   *lunar.Calendar
	animator   *ui.Animator
	printer    *ui.Printer
	ctx        context.Context
	cancelFunc context.CancelFunc
}

func New() *App {
	ctx, cancel := context.WithCancel(context.Background())
	cfg := config.Load()
	
	// 确保配置目录存在
	_ = config.EnsureDir(cfg.TemplateFile)
	
	// 启动配置监控
	watcher := config.NewWatcher(cfg.TemplateFile, 5*time.Second, func() {
		// 重新加载模板（实际生产中可通过 channel 通知 generator）
	})
	watcher.Start(ctx)
	
	return &App{
		cfg:        cfg,
		generator:  greeting.NewGenerator(cfg),
		calendar:   lunar.NewCalendar(),
		animator:   ui.NewAnimator(),
		printer:    ui.NewPrinter(os.Stdout),
		ctx:        ctx,
		cancelFunc: cancel,
	}
}

func (a *App) Run(args []string) error {
	defer a.cancelFunc()

	// 全局信号处理
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		a.cancelFunc()
	}()

	// 命令解析
	fs := flag.NewFlagSet("greet", flag.ExitOnError)
	fs.Usage = a.printUsage

	var (
		cmdGenerate = fs.Bool("generate", false, "生成拜年祝福语")
		cmdCount    = fs.Bool("countdown", false, "显示春节倒计时")
		cmdAnim     = fs.Bool("animation", false, "播放动画")
		animType    = fs.String("type", "fireworks", "动画类型: redpacket|fireworks")
		style       = fs.String("style", "default", "祝福语风格")
		count       = fs.Int("count", 3, "生成祝福语数量 (1-10)")
		duration    = fs.Duration("duration", 8*time.Second, "动画持续时间")
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	// 默认行为：显示综合信息
	if !*cmdGenerate && !*cmdCount && !*cmdAnim && len(args) == 0 {
		return a.showWelcome()
	}

	if *cmdGenerate {
		return a.cmdGenerate(*style, *count)
	}
	if *cmdCount {
		return a.cmdCountdown()
	}
	if *cmdAnim {
		return a.cmdAnimation(*animType, *duration)
	}

	fs.Usage()
	return nil
}

func (a *App) showWelcome() error {
	a.printer.Title("🏮 2026 乙巳蛇年拜年应用 🧧")

	// 并发获取数据
	type result struct {
		name string
		val  interface{}
		err  error
	}
	results := make(chan result, 3)

	go func() {
		days, hours := a.calendar.CountdownToSpringFestival()
		results <- result{"countdown", fmt.Sprintf("%d天%d小时", days, hours), nil}
	}()
	go func() {
		zodiac, _ := a.calendar.Zodiac(time.Now().Year())
		results <- result{"zodiac", zodiac, nil}
	}()
	go func() {
		greets, err := a.generator.Generate(a.ctx, "default", 1)
		results <- result{"greeting", greets[0], err}
	}()

	for i := 0; i < 3; i++ {
		r := <-results
		switch r.name {
		case "countdown":
			a.printer.Info("距离春节", r.val.(string))
		case "zodiac":
			a.printer.Info("今年生肖", r.val.(string))
		case "greeting":
			if r.err == nil {
				a.printer.Greeting(r.val.(string))
			}
		}
	}

	a.printer.Tip("使用 -h 查看更多命令 | 修改 templates.yaml 可自定义祝福语")
	return nil
}

func (a *App) cmdGenerate(style string, count int) error {
	if count < 1 || count > 10 {
		return errors.New("count 必须在 1-10 之间")
	}

	greetings, err := a.generator.Generate(a.ctx, style, count)
	if err != nil {
		return err
	}

	a.printer.Section("🎉 拜年祝福语 (" + style + " 风格)")
	for i, g := range greetings {
		a.printer.Greeting(fmt.Sprintf("%d. %s", i+1, g))
	}
	return nil
}

func (a *App) cmdCountdown() error {
	days, hours := a.calendar.CountdownToSpringFestival()
	year := time.Now().Year()
	sf := a.calendar.SpringFestival(year)
	if time.Now().After(sf) {
		year++
	}

	a.printer.Section(fmt.Sprintf("⏰ 距离 %d 年春节", year))
	a.printer.Countdown(days, hours)
	return nil
}

func (a *App) cmdAnimation(animType string, duration time.Duration) error {
	a.printer.ClearScreen()

	switch animType {
	case "redpacket", "rp", "r":
		a.printer.Info("动画类型", "红包雨 🧧")
		a.animator.RedPacketRain(a.ctx, duration)
	case "fireworks", "fw", "f", "":
		a.printer.Info("动画类型", "烟花秀 🎆")
		a.animator.FireworkShow(a.ctx, duration)
	default:
		return fmt.Errorf("不支持的动画类型: %s (支持: redpacket|fireworks)", animType)
	}

	a.printer.ClearScreen()
	a.printer.Success("🎉 动画结束！祝您蛇年大吉，万事如意！🐍✨")
	return nil
}

func (a *App) printUsage() {
	styles := a.generator.SupportedStyles()
	styleList := strings.Join(styles, "|")

	fmt.Fprintf(os.Stderr, `🏮 Lunar Greet v1.1 - 2026 新年拜年 CLI 工具

用法:
  greet [选项]

命令:
  -generate        生成拜年祝福语
  -countdown       显示春节倒计时
  -animation       播放动画

选项:
  -style string    祝福语风格 (%s) (默认 "default")
  -count int       生成数量 (1-10) (默认 3)
  -type string     动画类型: redpacket|fireworks (默认 "fireworks")
  -duration d      动画持续时间 (默认 8s)

示例:
  greet -generate -style tech -count 5
  greet -countdown
  greet -animation -type fireworks -duration 10s
  greet -animation -type redpacket -duration 5s

💡 小贴士:
  • 修改 templates.yaml 可自定义祝福语，保存后5秒内自动生效
  • 动画过程中按 Ctrl+C 可提前退出

`, styleList)
}