package emailtool

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cast"
	"github.com/webchen/gotools2/src/base/conf"
	"gopkg.in/gomail.v2"
)

// SendMail 发送邮件。
// to 为接收邮箱，多个收件人用 ";" 分隔；name 为发件人显示名称，可为空；
// subject 为邮件主题；mailType 传 "html" 时按 HTML 正文发送，其余按纯文本发送；
// files 为附件路径列表，不存在的文件会被跳过。
func SendMail(to, name, subject, body, mailType string, files []string) error {
	from := conf.GetConfig("email.from_address", "").(string)
	host := conf.GetConfig("email.host", "").(string)
	port := conf.GetConfig("email.port", "").(string)
	username := conf.GetConfig("email.username", "").(string)
	password := conf.GetConfig("email.password", "").(string)

	if from == "" || host == "" || port == "" || username == "" || password == "" {
		return fmt.Errorf("email 配置缺失")
	}

	m := gomail.NewMessage()
	m.SetAddressHeader("From", from, name)
	recipients := parseRecipients(to)
	if len(recipients) == 0 {
		return fmt.Errorf("收件人为空")
	}
	m.SetHeader("To", recipients...)
	m.SetHeader("Subject", subject)
	contentType := ""
	if mailType == "html" {
		contentType = "Content-Type: text/" + mailType + "; charset=UTF-8"
		body = strings.ReplaceAll(body, "\n", "<br />")
	} else {
		contentType = "Content-Type: text/plain" + "; charset=UTF-8"
	}
	m.SetBody(contentType, body)
	if len(files) > 0 {
		for _, v := range files {
			has, _ := fileExists(v)
			if !has {
				continue
			}
			m.Attach(v)
		}
	}
	d := gomail.NewDialer(host, cast.ToInt(port), username, password)
	err := d.DialAndSend(m)
	if err != nil {
		fmt.Printf("send email result:  %+v\n", err)
	}
	return err
}

// parseRecipients 按 ";" 拆分收件人，并去掉空项
func parseRecipients(to string) []string {
	parts := strings.Split(to, ";")
	addrs := make([]string, 0, len(parts))
	for _, p := range parts {
		if addr := strings.TrimSpace(p); addr != "" {
			addrs = append(addrs, addr)
		}
	}
	return addrs
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
