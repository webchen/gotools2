package fun

import "time"

// Option 出站 HTTP 的单次请求选项，零值表示全部走默认（配置）
type Option struct {
	timeout time.Duration
}

// WithTimeout 手动指定本次请求超时；d <= 0 时忽略，仍走 system.http.queryTimeOut
func WithTimeout(d time.Duration) Option {
	return Option{timeout: d}
}

// resolveTimeout 超时取值：手动传入优先，否则读配置（缺省 3s）
func resolveTimeout(opts ...Option) time.Duration {
	for _, o := range opts {
		if o.timeout > 0 {
			return o.timeout
		}
	}
	return httpQueryTimeout()
}
