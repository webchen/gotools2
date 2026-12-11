package fun

import (
	"reflect"
	"regexp"
	"strings"
)

// 检查手机号是否合法
func CheckPhone(phone string) bool {
	p := `^1[3456789]\d{9}$`
	reg := regexp.MustCompile(p)
	return reg.MatchString(phone)
}

// emailRegex 邮箱格式：本地部分允许字母数字和 ._%+-，域名部分要求至少一个点，顶级域至少 2 位字母
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// 检查email是否合法
func CheckEmail(email string) bool {
	return emailRegex.MatchString(email)
}

// 检查整数
func CheckIntger(s string) bool {
	matched, _ := regexp.MatchString(`^\d+$`, s)
	return matched
}

// IsEmptyValue 判断任意值是否为空，口径是"该类型的零值即视为空"：
// nil、nil 指针/nil 接口、长度 0 的 string/slice/array/map、nil 的 chan/func、
// 数值 0、false 均返回 true。
// 字符串会先做 TrimSpace：纯空白串（" "）也算空；"0" 不算空。
// 结构体不做递归判空，恒返回 false。
func IsEmptyValue(v interface{}) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return true
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Invalid:
		return true
	case reflect.String:
		return strings.TrimSpace(rv.String()) == ""
	case reflect.Array, reflect.Map, reflect.Slice:
		return rv.Len() == 0
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Chan, reflect.Func:
		return rv.IsNil()
	}
	return false
}

// Empty 对齐 PHP 的 empty()：nil、nil 指针/接口、false、数值 0、长度 0 的
// string/slice/array/map、nil 的 chan/func 都算空；字符串按 PHP 口径额外把 "0" 算空，
// 纯空白串（如 "  "）也算空（IsEmptyValue 已含 trim，这里再 trim 是为了匹配 "  0  "）。
// 结构体恒不算空。与 PHP 的差异：PHP 认为 " " 非空，这里 trim 后为空即算空。
func Empty(v interface{}) bool {
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		return s == "" || s == "0"
	}
	return IsEmptyValue(v)
}

// StringDefault 取字符串，空值返回默认值 def。
// 判空走 IsEmptyValue（内部已 TrimSpace，纯空白串算空）；"0" 不算空、原样返回。
// 返回值已去掉首尾空白。
func StringDefault(s string, def string) string {
	if IsEmptyValue(s) {
		return def
	}
	return strings.TrimSpace(s)
}

// IntPositiveDefault 取正整数，v <= 0 时返回默认值 def。
// 用于端口、超时秒数、条数上限这类"非正数即视为未配置"的场景。
func IntPositiveDefault(v int, def int) int {
	if v > 0 {
		return v
	}
	return def
}

// EqualsInt 判断 v 是否与 list 中任一元素相等。
func EqualsInt(list []int, v int) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// ContainsAnyString 判断 s 是否包含 list 中任一元素（子串匹配）。
// list 为空返回 false；list 中若有空串则恒为 true（与 strings.Contains 语义一致）。
// 区分大小写，不做大小写或空白归一。
func ContainsAnyString(list []string, s string) bool {
	for _, item := range list {
		if strings.Contains(s, item) {
			return true
		}
	}
	return false
}

// EqualsAnyString 判断 s 是否与 list 中任一元素完全相等。
// 不做子串匹配、不做大小写转换、不做 TrimSpace；list 为空返回 false。
func EqualsAnyString(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
