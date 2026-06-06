package mailer

import "gopkg.in/gomail.v2"

type Mailer struct {
	dialer *gomail.Dialer
	from  string
	fromName string
}

func ExportMailer(dialer *gomail.Dialer, from string, fromName string) *Mailer {
	return &Mailer{
		dialer: dialer,
		from: from,
		fromName: fromName,
	}
}

func (m *Mailer) Send(to string, subject string, body string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.from)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", body)

	return m.dialer.DialAndSend(msg)
}

func Send(to string, subject string, body string) error {
	mailerConfig := ExportMailerConfig()
	dialer := gomail.NewDialer(mailerConfig.Host, mailerConfig.Port, mailerConfig.Username, mailerConfig.Password)
	mailer := ExportMailer(dialer, mailerConfig.From, mailerConfig.FromName)
	return mailer.Send(to, subject, body)
}

