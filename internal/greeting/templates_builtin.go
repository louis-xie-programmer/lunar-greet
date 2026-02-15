package greeting

// 内置模板 - YAML加载失败时降级使用
var builtinTemplates = map[string][]string{
	"default": {
		"新年快乐，万事如意！",
		"祝您在新的一年里身体健康，阖家幸福！",
		"辞旧迎新，愿您福气满满，笑口常开！",
	},
	"elder": {
		"恭祝长辈福如东海长流水，寿比南山不老松！",
		"愿您松柏常青，日月长明，健康长寿！",
	},
	"friend": {
		"新年到，愿你吃好喝好心情好！",
		"2026，一起搞点大事情！",
	},
	"tech": {
		"愿你的 goroutine 永不泄漏，channel 永不阻塞！",
		"祝你 2026：CI/CD 全绿，线上零故障！",
	},
}