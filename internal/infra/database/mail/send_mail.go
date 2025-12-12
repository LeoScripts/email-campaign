package mail

import (
	"os"

	"gopkg.in/gomail.v2"
)

func SendMail() error {
	d := gomail.NewDialer(os.Getenv("EMAIL_SMTP"), 587, os.Getenv("EMAIL_USER"), os.Getenv("EMAIL_PASSWORD"))

	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("EMAIL_USER"))
	m.SetHeader("To", os.Getenv("email@email.com"))
	m.SetHeader("Subjetct", os.Getenv("Hello test"))
	m.SetHeader("text/html", "Hello <b>Leandro</b>")

	return d.DialAndSend(m)
}
