package sendMail

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

var (
	VariotyBody = map[string]string{
		"Активация аккаунта": `<!DOCTYPE html>
  <html>
  <head>
    <title>Email Template</title>
  </head>
  <body>
    <p>Здравствуйте!</p>
    <p>Спасибо за регистрацию на нашем сервисе. Для активации вашего аккаунта, пожалуйста, перейдите по следующей <a href="http://%s/activate?token=%s">ссылке</a>.</p>
    <p>Команда вашего сервиса.</p>
  </body>
  </html>`,
		"Сброс пароля": `<!DOCTYPE html>
  <html>
  <head>
    <title>Email Template</title>
  </head>
  <body>
    <p>Здравствуйте!</p>
    <p>Если вы забыли пароль, вы можете сбросить его, перейдя по следующей <a href="http://%s/reset-password?token=%s">ссылке</a>.</p>
    <p>Команда вашего сервиса.</p>
  </body>
  </html>`,
	}
)

func SendMessagee(email, subject, token string) error {
	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "smtp.mail.ru"
	}
	smtpPort := 587
	if rawPort := os.Getenv("SMTP_PORT"); rawPort != "" {
		if parsed, err := strconv.Atoi(rawPort); err == nil {
			smtpPort = parsed
		}
	}
	smtpUser := os.Getenv("SMTP_USER")
	smtpPassword := os.Getenv("SMTP_PASSWORD")
	if smtpUser == "" || smtpPassword == "" {
		return errors.New("SMTP_USER and SMTP_PASSWORD environment variables are required")
	}

	body := CreateBody(subject, token)
	msg := gomail.NewMessage()
	msg.SetHeader("From", smtpUser)
	msg.SetHeader("To", email)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", body)

	n := gomail.NewDialer(smtpHost, smtpPort, smtpUser, smtpPassword)

	if err := n.DialAndSend(msg); err != nil {
		return err
	}
	return nil
}

func CreateBody(subject, token string) string {
	link := os.Getenv("APP_BASE_URL")
	if link == "" {
		link = "localhost:3000"
	}
	body := VariotyBody[subject]
	return fmt.Sprintf(body, link, token)

}
