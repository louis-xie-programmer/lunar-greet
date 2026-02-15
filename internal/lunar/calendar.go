package lunar

import (
	"time"
)

type Calendar struct {
	location *time.Location
}

func NewCalendar() *Calendar {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	return &Calendar{location: loc}
}

// SpringFestival 返回指定年份春节日期（查表法）
func (c *Calendar) SpringFestival(year int) time.Time {
	dates := map[int]time.Time{
		2020: time.Date(2020, time.January, 25, 0, 0, 0, 0, c.location),
		2021: time.Date(2021, time.February, 12, 0, 0, 0, 0, c.location),
		2022: time.Date(2022, time.February, 1, 0, 0, 0, 0, c.location),
		2023: time.Date(2023, time.January, 22, 0, 0, 0, 0, c.location),
		2024: time.Date(2024, time.February, 10, 0, 0, 0, 0, c.location),
		2025: time.Date(2025, time.January, 29, 0, 0, 0, 0, c.location),
		2026: time.Date(2026, time.February, 17, 0, 0, 0, 0, c.location), // 乙巳蛇年
		2027: time.Date(2027, time.February, 6, 0, 0, 0, 0, c.location),
		2028: time.Date(2028, time.January, 26, 0, 0, 0, 0, c.location),
		2029: time.Date(2029, time.February, 13, 0, 0, 0, 0, c.location),
		2030: time.Date(2030, time.February, 3, 0, 0, 0, 0, c.location),
	}
	if t, ok := dates[year]; ok {
		return t
	}
	// 未知年份默认返回当年2月1日
	return time.Date(year, time.February, 1, 0, 0, 0, 0, c.location)
}

func (c *Calendar) CountdownToSpringFestival() (days int, hours int) {
	now := time.Now().In(c.location)
	thisYear := now.Year()
	sf := c.SpringFestival(thisYear)

	if now.After(sf) {
		sf = c.SpringFestival(thisYear + 1)
	}

	delta := sf.Sub(now)
	days = int(delta.Hours() / 24)
	hours = int(delta.Hours()) % 24
	return days, hours
}