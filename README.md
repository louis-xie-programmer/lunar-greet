# 🧧 Lunar Greet - 2026 新年拜年 CLI 应用

一个用 Go 编写的轻量级春节拜年工具，支持 **YAML 模板热重载** 和 **粒子烟花动画**，兼具技术深度与节日趣味。

## ✨ 特性

- 🎉 多风格祝福语生成（长辈/朋友/技术圈/自定义）
- 📜 **YAML 外部配置**：修改 `templates.yaml` 后 5 秒内自动生效
- ⏰ 春节倒计时（精确到小时）
- 🧧 红包雨动画（ANSI 终端）
- 🎆 **粒子烟花秀**：物理模拟 + 多彩粒子效果
- 🐍 自动识别生肖年份
- 🚀 纯 Go 标准库 + 轻量依赖（< 500KB 二进制）
- 🧱 清晰分层架构（main.go 仅 18 行）

## 🚀 快速开始

```bash
# 克隆项目
git clone https://github.com/louis-xie-programmer/lunar-greet.git
cd lunar-greet

# 构建
make build

# 首次运行（自动创建 templates.yaml）
./bin/lunar-greet

# 或直接运行
make run

# 默认祝福语
go run ./cmd/greet

# 生成 5 条技术圈风格祝福
go run ./cmd/greet -generate -style tech -count 5

# 春节倒计时
go run ./cmd/greet -countdown

# 播放 10 秒烟花秀（默认动画）
go run ./cmd/greet -animation -duration 10s

# 播放 5 秒红包雨
go run ./cmd/greet -animation -type redpacket -duration 5s

# 自定义祝福语（编辑 templates.yaml 后 5 秒生效）
echo '  - "热重载测试：动态新增祝福！"' >> templates.yaml
go run ./cmd/greet -generate -style custom -count 3