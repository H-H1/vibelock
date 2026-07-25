// Package email - 邮件发送（黄延中）
// 负责：SMTP 邮件发送（QQ 邮箱 587 端口，STARTTLS）
// 提供：Sender + Send() 方法
// 被依赖：auth 模块（验证码邮件）、notification 模块
package email

import (
	"log"

	"gopkg.in/gomail.v2"
)

// Sender SMTP 邮件发送器
type Sender struct {
	host     string
	port     int
	address  string
	authCode string
}

// NewSender 创建邮件发送器
// QQ 邮箱：host=smtp.qq.com port=587 address=邮箱地址 authCode=SMTP授权码（非QQ密码）
func NewSender(host string, port int, address, authCode string) *Sender {
	return &Sender{host: host, port: port, address: address, authCode: authCode}
}

// Send 发送 HTML 邮件
func (s *Sender) Send(to, subject, htmlBody string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", m.FormatAddress(s.address, "VibeLock"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	// port=587 时 gomail 自动使用 STARTTLS
	d := gomail.NewDialer(s.host, s.port, s.address, s.authCode)
	if err := d.DialAndSend(m); err != nil {
		log.Printf("[EMAIL] send to %s via %s:%d failed: %v", to, s.host, s.port, err)
		return err
	}
	return nil
}
