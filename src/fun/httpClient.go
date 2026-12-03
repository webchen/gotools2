package fun

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/webchen/gotools2/src/base/conf"
	"github.com/webchen/gotools2/src/base/jsontool"

	"github.com/webchen/gotools2/src/util/logs"

	"github.com/spf13/cast"
)

var transport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 10 * time.Second,
		DualStack: true,
	}).DialContext,
	MaxIdleConns:        500,
	IdleConnTimeout:     10 * time.Second,
	TLSHandshakeTimeout: 5 * time.Second,
	TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
}

// NewHTTPClient 按配置返回 net/http 客户端；超时读 system.http.queryTimeOut，缺省 3s。
// 连接级参数（拨号 10s、TLS 握手 5s、空闲 10s）不随请求超时变化。
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: httpQueryTimeout(), Transport: transport}
}

// 重试次数
var times int = 2

// HttpGet GET请求；opts 可传 WithTimeout 指定本次请求超时
func HttpGet(url string, opts ...Option) string {
	strs := ""
	for j := 1; j <= times; j++ {
		strs = doHttp("GET", url, 0, nil, opts...)
		if strs != "" {
			break
		}
		time.Sleep(time.Millisecond * 100)
	}
	return strs
}

// postType，2: json 1: form-data （暂时当0处理） 0：x-www-form-urlencoded
func doHttp(method string, url string, postType int, jsonMap map[string]interface{}, opts ...Option) string {
	debugBaseGet := cast.ToInt(conf.GetConfig("system.http.debugBaseGet", 0))
	rd := GetReqSeqId()
	if debugBaseGet == 1 {
		logs.Info("doHttp query [%s] : %s url: %s , data: %#v", rd, method, url, jsonMap)
	}
	s := doHTTP2(method, url, postType, jsonMap, resolveTimeout(opts...))
	if debugBaseGet == 1 {
		logs.Info("doHttp response [%s] : %s ", rd, s)
	}
	return s
}

// HttpGetSuccess 获取返回正确的请求的值(data字段的值)，忽略错误
func HttpGetSuccess(url string, opts ...Option) map[string]interface{} {
	data := HttpGet(url, opts...)
	return getSuccessData(data)
}

// HttpGetListSuccess 获取数据列表，忽略错误
func HttpGetListSuccess(url string, opts ...Option) []interface{} {
	data := HttpGet(url, opts...)
	return getSuccessDataList(data)
}

// HttpServiceGetSuccess 获取GET数据
func HttpServiceGetSuccess(url string, opts ...Option) map[string]interface{} {
	return HttpGetSuccess(url, opts...)
}

// ------------  post json 相关方法 start -----------
// HttpPostJSON 发数POST请求；opts 可传 WithTimeout 指定本次请求超时
func HttpPostJSON(url string, jsonMap map[string]interface{}, opts ...Option) string {
	strs := ""
	for j := 1; j <= times; j++ {
		strs = doHttp("POST", url, 2, jsonMap, opts...)
		if strs != "" {
			break
		}
	}
	return strs
}

// HttpServicePostJSON 发送远程POST请求
func HttpServicePostJSON(url string, jsonMap map[string]interface{}, opts ...Option) (map[string]interface{}, error) {
	r := HttpPostJSON(url, jsonMap, opts...)
	return getBaseData(r)
}

func HttpServicePostJSONSuccess(url string, jsonMap map[string]interface{}, opts ...Option) map[string]interface{} {
	r := HttpPostJSON(url, jsonMap, opts...)
	return getSuccessData(r)
}

func HttpServicePostJsonList(url string, jsonMap map[string]interface{}, opts ...Option) ([]interface{}, error) {
	r := HttpPostJSON(url, jsonMap, opts...)
	return getBaseList(r)
}

func HttpServicePostJsonListSuccess(url string, jsonMap map[string]interface{}, opts ...Option) []interface{} {
	r := HttpPostJSON(url, jsonMap, opts...)
	return getSuccessDataList(r)
}

// ------------  post json 相关方法 end  -----------

func getData(s string) map[string]interface{} {
	data := make(map[string]interface{})
	jsontool.LoadFromString(s, &data)
	return data
}

func getBaseData(s string) (map[string]interface{}, error) {
	data := getData(s)
	code := cast.ToInt(data["code"])
	msg := cast.ToString(data["message"])
	if code != 1 {
		if msg == "" {
			msg = "接口返回状态错误"
		}
		// 用 %s 而不是把 msg 当格式串：msg 里可能带 %，会被误当动词
		return nil, fmt.Errorf("%s", msg)
	}
	d, ok := data["data"].(map[string]interface{})
	if ok {
		return d, nil
	}
	return nil, nil
}

func getSuccessData(s string) map[string]interface{} {
	data, err := getBaseData(s)
	if err != nil {
		return nil
	}
	return data
}

// 获取处理好的信息（data字段是第一个返回值。有错误返回nil。）
func HttpGetData(urls string, opts ...Option) (map[string]interface{}, error) {
	s := HttpGet(urls, opts...)
	return getBaseData(s)
}

func getBaseList(s string) ([]interface{}, error) {
	data := make(map[string]interface{})
	jsontool.LoadFromString(s, &data)
	if len(data) == 0 {
		return nil, nil
	}

	code := cast.ToInt(data["code"])
	msg := cast.ToString(data["message"])
	if code != 1 {
		if msg == "" {
			msg = "接口返回状态错误"
		}
		return nil, fmt.Errorf("%s", msg)
	}

	d, ok := data["data"].([]interface{})
	if ok {
		return d, nil
	}
	return nil, nil
}

func getSuccessDataList(s string) []interface{} {
	data, err := getBaseList(s)
	if err != nil {
		return nil
	}
	return data
}

func HttpGetList(urls string, opts ...Option) ([]interface{}, error) {
	s := HttpGet(urls, opts...)
	return getBaseList(s)
}

// --------- POST FROM start ----------
func HttpPostForm(url string, jsonMap map[string]interface{}, opts ...Option) string {
	return doHttp("POST", url, 0, jsonMap, opts...)
}

func HttpServicePostForm(url string, jsonMap map[string]interface{}, opts ...Option) (map[string]interface{}, error) {
	r := HttpPostForm(url, jsonMap, opts...)
	return getBaseData(r)
}

func HttpServicePostFormList(url string, jsonMap map[string]interface{}, opts ...Option) ([]interface{}, error) {
	r := HttpPostForm(url, jsonMap, opts...)
	return getBaseList(r)
}

func HttpServicePostFormSuccess(url string, jsonMap map[string]interface{}, opts ...Option) map[string]interface{} {
	r := HttpPostForm(url, jsonMap, opts...)
	return getSuccessData(r)
}

func HttpServicePostFormListSuccess(url string, jsonMap map[string]interface{}, opts ...Option) []interface{} {
	r := HttpPostForm(url, jsonMap, opts...)
	return getSuccessDataList(r)
}

// --------- POST FROM end ----------
