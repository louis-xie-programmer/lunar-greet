package ui

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"time"

	"golang.org/x/term"
	"strings"
)

type Animator struct {
	fireworks *Fireworks
}

func NewAnimator() *Animator {
	return &Animator{
		fireworks: NewFireworks(),
	}
}

func (a *Animator) RedPacketRain(ctx context.Context, duration time.Duration) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width, height = 80, 24
	}
	if height > 40 {
		height = 40
	}

	endTime := time.Now().Add(duration)
	ticker := time.NewTicker(60 * time.Millisecond)
	defer ticker.Stop()

	redPackets := []string{"🧧", "💰", "🎁", "🍊", "🍬"}
	positions := make([]int, width/2)
	speeds := make([]int, width/2)
	for i := range positions {
		positions[i] = rand.Intn(height)
		speeds[i] = 1 + rand.Intn(2)
	}

	// 隐藏光标
	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h")

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if time.Now().After(endTime) {
				return
			}

			// 清屏 + 光标归位
			fmt.Print("\033[H")

			// 标题
			title := "🏮 2026 乙巳蛇年红包雨 🧧"
			padding := (width - len([]rune(title))) / 2
			if padding > 0 {
				fmt.Print(strings.Repeat(" ", padding))
			}
			fmt.Println(title)
			fmt.Println()

			// 更新并绘制红包
			for i := 0; i < len(positions); i += 2 {
				y := positions[i]
				x := i * 2

				if y > height-4 {
					y = 0
				} else {
					y += speeds[i]
				}
				positions[i] = y

				emoji := redPackets[rand.Intn(len(redPackets))]
				fmt.Printf("\033[%d;%dH%s", y+3, x+1, emoji)
			}

			// 底部提示
			remaining := time.Until(endTime).Seconds()
			fmt.Printf("\033[%d;0H\033[38;5;245m⏳ 剩余 %.1fs | 按 Ctrl+C 跳过\033[0m", height-1, remaining)
		}
	}
}

func (a *Animator) FireworkShow(ctx context.Context, duration time.Duration) {
	a.fireworks.FireworkShow(ctx, duration)
}

