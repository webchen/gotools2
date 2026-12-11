package fun

import (
	"reflect"
	"regexp"
	"strings"
)

// 检查s是否空字符串，否则返回d
func CheckAndGetEmptyString(s string, d string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return d
	}
	return s
}

// 检查手机号是否合法
func CheckPhone(phone string) bool {
	p := `^1[3456789]\d{9}$`
	reg := regexp.MustCompile(p)
	return reg.MatchString(phone)
}

// 检查email是否合法
func CheckEmail(email string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+.[a-zA-Z]{2,}$`, email)
	return matched
}

// 检查整数
func CheckIntger(s string) bool {
	matched, _ := regexp.MatchString(`^\d+$`, s)
	return matched
}

// IsEmptyValue 判断任意值是否为空，口径是"该类型的零值即视为空"：
// nil、nil 指针/nil 接口、长度 0 的 string/slice/array/map、nil 的 chan/func、
// 数值 0、false 均返回 true。
// 纯空格字符串（" "）不算空（不做 TrimSpace）；结构体不做递归判空，恒返回 false。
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
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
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
