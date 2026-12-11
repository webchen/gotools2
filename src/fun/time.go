package fun

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cast"
)

// AddDate 时间添加，处理日期头尾日BUG的问题
func AddDate(t time.Time, year, month, day int) time.Time {
	//先跳到目标月的1号
	targetDate := t.AddDate(year, month, -t.Day()+1)
	//获取目标月的临界值
	targetDay := targetDate.AddDate(0, 1, -1).Day()
	//对比临界值与源日期值，取最小的值
	if targetDay > t.Day() {
		targetDay = t.Day()
	}
	//最后用目标月的1号加上目标值和入参的天数
	targetDate = targetDate.AddDate(0, 0, targetDay-1+day)
	return targetDate
}

// FormatDateTime 把时间转成指定格式的字符串，layout 为空时用 2006-01-02 15:04:05。
// 支持 time.Time、各整型时间戳（秒/毫秒自动识别）、浮点时间戳、时间字符串（纯数字按时间戳，
// 否则按 layout 在本地时区解析）。time.Time 按其自身时区直接格式化；时间戳本身不带时区，
// 统一按 time.Local 展示，符合"UTC 存储、展示层转时区"。
// 无法识别类型、解析失败、超出支持范围时返回空串，不 panic。
func FormatDateTime(v interface{}, layout string) string {
	if layout == "" {
		layout = time.DateTime
	}
	switch val := v.(type) {
	case time.Time:
		if val.IsZero() {
			return "" // 零值时间按未设置处理，避免 0001-01-01 出现在展示层
		}
		return val.Format(layout) // 自带时区，不再转换
	case string:
		s := strings.TrimSpace(val)
		if s == "" {
			return ""
		}
		if isNumericString(s) {
			ts, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return ""
			}
			return formatTimestamp(ts, layout)
		}
		t, err := time.ParseInLocation(layout, s, time.Local)
		if err != nil {
			return ""
		}
		return t.Format(layout)
	// 数值类型合并成一条：cast.ToInt64 已覆盖全部整型与浮点，不必逐个 case
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return formatTimestamp(cast.ToInt64(val), layout)
	}
	return ""
}

// ParseTime 解析时间字符串为 time.Time，是 FormatDateTime 的逆操作。
// layout 为空时用 2006-01-02 15:04:05。纯数字串按时间戳解析（秒/毫秒自动识别，结果带本地时区），
// 其余按 layout 在本地时区解析。空串、格式不符、时间戳超出范围均返回 error。
func ParseTime(s string, layout string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("ParseTime: 时间字符串为空")
	}
	if layout == "" {
		layout = time.DateTime
	}
	if isNumericString(s) {
		ts, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return time.Time{}, err
		}
		t, ok := timestampToTime(ts)
		if !ok {
			return time.Time{}, fmt.Errorf("ParseTime: 时间戳超出支持范围 %s", s)
		}
		return t, nil
	}
	return time.ParseInLocation(layout, s, time.Local)
}

// timestampToTime 时间戳转时间：绝对值 < 1e11 视为秒，1e11 ~ 1e14 视为毫秒，
// 超出范围返回 false。返回的时间带本地时区。
func timestampToTime(ts int64) (time.Time, bool) {
	abs := ts
	if abs < 0 {
		abs = -abs
	}
	switch {
	case abs < 1e11: // 10 位及以下：秒
		return time.Unix(ts, 0).In(time.Local), true
	case abs < 1e14: // 11~13 位：毫秒
		return time.UnixMilli(ts).In(time.Local), true
	}
	return time.Time{}, false // 14 位及以上：不支持
}

// formatTimestamp 时间戳格式化，超出支持范围返回空串（不静默算错）
func formatTimestamp(ts int64, layout string) string {
	t, ok := timestampToTime(ts)
	if !ok {
		return ""
	}
	return t.Format(layout)
}

// isNumericString 判断是否为纯数字字符串，允许首位为负号
func isNumericString(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if c == '-' && i == 0 {
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
