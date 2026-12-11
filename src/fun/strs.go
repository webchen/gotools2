package fun

import (
	"crypto/md5"
	"fmt"
	"io"
	"math/rand"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Md5 32位MD5
func Md5(strs string) string {
	w := md5.New()
	io.WriteString(w, strs)
	//将str写入到w中
	return fmt.Sprintf("%x", w.Sum(nil))
}

func Case2Cams(s string) string {
	r, _ := regexp.Compile(`_[0-9a-zA-Z]`)
	rep := r.ReplaceAllStringFunc(s, strings.ToUpper)
	rep = strings.ReplaceAll(rep, "_", "")
	return rep
}

func MapCase2Cams(m map[string]string) map[string]string {
	mm := make(map[string]string)
	for k, v := range m {
		mm[Case2Cams(k)] = v
	}
	return mm
}

func MapCase2Cams2(m map[string]interface{}) map[string]interface{} {
	mm := make(map[string]interface{})
	for k, v := range m {
		mm[Case2Cams(k)] = v
	}
	return mm
}

// RandString 随机字符串
func RandString(length int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	bytes := make([]byte, length)
	for i := 0; i < length; i++ {
		b := r.Intn(25) + 65
		bytes[i] = byte(b)
	}
	return string(bytes)
}

func PasswordHash(password string) string {
	bytes, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes)
}

func PasswordVerify(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// MaskString 字符串掩码：保留首尾若干位，中间用 * 替换，星号数量按长度自适应。
// 例：MaskString("13800138000", 3, 4) == "138****8000"。
// keepHead、keepTail 为负数时按 0 处理；两者之和达到或超过原串长度时，
// 整串替换为等长星号，避免"星号数为 0 反而完整暴露"。
// 按 rune 计数，不会截断中文等多字节字符。
func MaskString(s string, keepHead, keepTail int) string {
	if s == "" {
		return ""
	}
	if keepHead < 0 {
		keepHead = 0
	}
	if keepTail < 0 {
		keepTail = 0
	}
	rs := []rune(s)
	n := len(rs)
	if keepHead+keepTail >= n {
		return strings.Repeat("*", n)
	}
	return string(rs[:keepHead]) + strings.Repeat("*", n-keepHead-keepTail) + string(rs[n-keepTail:])
}

// MaskPhone 手机号掩码，保留前 3 后 4 位，如 138****8000。
// 不做号码合法性校验（要校验用 CheckPhone）；长度不足 7 位时整串替换为等长星号。
func MaskPhone(phone string) string {
	return MaskString(phone, 3, 4)
}
