package mailer

import (
	conf "feed/config"
)

type MailerConfig struct {
	Host     string // e.g. "smtp.gmail.com"
	Port     int    // e.g. 587 (STARTTLS) or 465 (SSL)
	Username string // SMTP username (often the full email)
	Password string // SMTP password or app password
	From     string // default "from" address, e.g. "no-reply@myapp.com"
	FromName string // optional display name, e.g. "MyApp"
}


func ExportMailerConfig() MailerConfig {
	return MailerConfig{
		Host:     conf.GetString("SMTP_HOST", "sandbox.smtp.mailtrap.io"),
		Port:     conf.GetInt("SMTP_PORT", 587),
		Username: conf.GetString("SMTP_USERNAME","ee0490b452ce63"),
		Password: conf.GetString("SMTP_PASSWORD","97bc7b992685c4"),
		From:     conf.GetString("SMTP_FROM", "muhilles@gmail.com"),
		FromName: conf.GetString("SMTP_FROM_NAME", "MyApp"),
	}
}
