package ui

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"os"
	"time"

	"golang.org/x/term"
)

type Particle struct {
	x, y     float64
	vx, vy   float64
	life     int
	maxLife  int
	char     string
	colorIdx int
}

type Fireworks struct {
	width, height int
	particles     []*Particle
	colors        []string
	rand          *rand.Rand
	frameCount    int
}

func NewFireworks() *Fireworks {
	width, height, _ := term.GetSize(int(os.Stdout.Fd()))
	if width == 0 || height == 0 {
		width, height = 80, 24
	}
	if height > 40 {
		height = 40
	}

	return &Fireworks{
		width:  width,
		height: height,
		colors: []string{
			"\033[38;5;196m", // 红
			"\033[38;5;208m", // 橙
			"\033[38;5;226m", // 黄
			"\033[38;5;46m",  // 绿
			"\033[38;5;33m",  // 蓝
			"\033[38;5;93m",  // 紫
			"\033[38;5;201m", // 粉
		},
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (f *Fireworks) Launch(x, y int) {
	particleCount := 30 + f.rand.Intn(20)
	for i := 0; i < particleCount; i++ {
		angle := float64(i) * 2 * math.Pi / float64(particleCount)
		speed := 0.8 + f.rand.Float64()*0.6
		life := 25 + f.rand.Intn(15)

		f.particles = append(f.particles, &Particle{
			x:        float64(x),
			y:        float64(y),
			vx:       math.Cos(angle) * speed,
			vy:       math.Sin(angle) * speed,
			life:     life,
			maxLife:  life,
			char:     f.randomChar(),
			colorIdx: f.rand.Intn(len(f.colors)),
		})
	}
}

func (f *Fireworks) randomChar() string {
	chars := []string{"*", "+", ".", "·", "✦", "✧", "❉", "•", "∘"}
	return chars[f.rand.Intn(len(chars))]
}

func (f *Fireworks) Update() {
	var alive []*Particle
	for _, p := range f.particles {
		p.x += p.vx
		p.y += p.vy
		p.vy += 0.08 // 重力
		p.life--

		// 地面反弹
		if p.y >= float64(f.height-4) {
			p.y = float64(f.height - 4)
			p.vy *= -0.35
			p.vx *= 0.92
		}

		// 侧边反弹
		if p.x < 1 {
			p.x = 1
			p.vx *= -0.6
		} else if p.x >= float64(f.width-1) {
			p.x = float64(f.width - 2)
			p.vx *= -0.6
		}

		if p.life > 0 && p.y >= 0 {
			alive = append(alive, p)
		}
	}
	f.particles = alive
	f.frameCount++
}

func (f *Fireworks) Render() {
	// 清屏 + 光标归位
	fmt.Print("\033[H")

	// 标题
	title := "🎆 2026 乙巳蛇年烟花秀 🐍"
	padding := (f.width - len([]rune(title))) / 2
	if padding > 0 {
		fmt.Print(stringsRepeat(" ", padding))
	}
	fmt.Println(title)
	fmt.Println()

	// 创建屏幕缓冲区（简化版）
	screen := make([][]string, f.height-3)
	for i := range screen {
		screen[i] = make([]string, f.width)
		for j := range screen[i] {
			screen[i][j] = " "
		}
	}

	// 绘制粒子
	for _, p := range f.particles {
		x := int(p.x)
		y := int(p.y)
		if x >= 0 && x < f.width && y >= 0 && y < f.height-3 {
			alpha := float64(p.life) / float64(p.maxLife)
			if alpha > 0.8 {
				screen[y][x] = f.colors[p.colorIdx] + p.char + "\033[0m"
			} else if alpha > 0.4 {
				screen[y][x] = f.colors[p.colorIdx%3] + p.char + "\033[0m"
			} else {
				screen[y][x] = "\033[38;5;235m" + p.char + "\033[0m" // 暗灰色
			}
		}
	}

	// 输出屏幕
	for y := 0; y < f.height-3; y++ {
		line := ""
		for x := 0; x < f.width; x++ {
			line += screen[y][x]
		}
		fmt.Println(line)
	}

	// 底部状态栏
	remaining := 8 - (f.frameCount * 40 / 1000) // 简化计算
	if remaining < 0 {
		remaining = 0
	}
	status := fmt.Sprintf("✨ 帧 %d | 粒子 %d | 按 Ctrl+C 跳过", f.frameCount, len(f.particles))
	fmt.Printf("\033[38;5;245m%s\033[0m\n", status)
}

func (f *Fireworks) FireworkShow(ctx context.Context, duration time.Duration) {
	// 隐藏光标
	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h")

	endTime := time.Now().Add(duration)
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()

	// 预约烟花发射时间（毫秒）
	launchSchedule := []int{0, 900, 1800, 2800, 3900, 5100, 6400}
	nextLaunch := 0

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if time.Now().After(endTime) {
				return
			}

			// 发射新烟花
			elapsedMs := int(time.Since(endTime.Add(-duration)).Milliseconds())
			if nextLaunch < len(launchSchedule) && elapsedMs >= launchSchedule[nextLaunch] {
				x := 10 + f.rand.Intn(f.width-20)
				y := f.height - 4
				f.Launch(x, y)
				nextLaunch++
			}

			// 更新并渲染
			f.Update()
			f.Render()
		}
	}
}

func stringsRepeat(s string, count int) string {
	if count <= 0 {
		return ""
	}
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}