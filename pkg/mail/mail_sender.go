package mail

import (
	"fmt"
	"net/smtp"
)

type EmailSender interface {
	SendEmail(to, subject, content string) error
}

type SMTPEmailSender struct {
	from_mail   string
	password 	string
	from_name  	string
	mailAddress string
	mailHost	string
}

func NewSMTPEmailSender(sender_mail, password, sender_name, mail_addr, mail_host string) EmailSender {
	return &SMTPEmailSender{
		from_mail:     	sender_mail,
		password: 		password,
		from_name: 		sender_name,
		mailAddress:	mail_addr,
		mailHost: 		mail_host,	
	}
}

func (sender *SMTPEmailSender) SendEmail(to, subject, content string) error {
	auth := smtp.PlainAuth("", sender.from_mail, sender.password, sender.mailHost)

	msg := []byte(fmt.Sprintf(
    "From: %s <%s>\r\n" +
        "To: %s\r\n" +
        "Subject: %s\r\n" +
        "MIME-Version: 1.0\r\n" +
        "Content-Type: text/html; charset=\"UTF-8\"\r\n" +
        "\r\n" +
        "%s\r\n",
    sender.from_name, sender.from_mail,
    to, subject, content,
))

	return smtp.SendMail(sender.mailAddress, auth, sender.from_mail, []string{to}, msg)
}