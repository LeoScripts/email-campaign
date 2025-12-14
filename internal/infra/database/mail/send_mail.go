package mail

import (
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/gomail.v2"
)

func SendMail() error {

	host := os.Getenv("EMAIL_SMTP")
	port, _ := strconv.Atoi(os.Getenv("EMAIL_PORT"))
	user := os.Getenv("EMAIL_USER")
	password := os.Getenv("EMAIL_PASSWORD")

	domain := strings.Split(user, "@")[1]

	to := []string{
		"atendimento@leoscripts.com",
		"leandroguitarjesus89@gmail.com",
	}

	m := gomail.NewMessage()
	m.SetHeader("From", "Atendimento <"+user+">")
	m.SetHeader("To", to...)
	m.SetHeader("Subject", "Teste SMTP Umbler")
	m.SetHeader("Date", time.Now().Format(time.RFC1123Z))
	m.SetHeader("Message-ID", "<"+time.Now().Format("20060102150405")+"@"+domain+">")

	// m.SetBody("text/html", "Olá <b>Leandro</b>")
	m.SetBody("text/html", "Olá <b>Leandro</b>")

	d := gomail.NewDialer(host, port, user, password)
	d.SSL = false // porta 587 usa STARTTLS

	err := d.DialAndSend(m)
	if err != nil {
		return err
	}

	return err

}
