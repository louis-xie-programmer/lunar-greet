package lunar

var zodiacAnimals = []string{
	"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪",
}

// Zodiac 返回指定年份的生肖
func (c *Calendar) Zodiac(year int) (string, error) {
	// 2024 是龙年（索引 4）
	baseYear := 2024
	baseIndex := 4
	offset := (year - baseYear) % 12
	if offset < 0 {
		offset += 12
	}
	index := (baseIndex + offset) % 12
	return zodiacAnimals[index], nil
}