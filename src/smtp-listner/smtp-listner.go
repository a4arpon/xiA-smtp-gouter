package smtplistner

import (
	"log"
	"time"

	"github.com/emersion/go-smtp"
)

type smtpServer struct {
}

func (b *smtpServer) NewSession(_ *smtp.Conn) (smtp.Session, error) {
	return &SMTPSession{}, nil
}

func SMTPListeningMode() {
	srv := smtp.NewServer(&smtpServer{})
	srv.Addr = ":1025"
	srv.Domain = "localhost"
	srv.ReadTimeout = 10 * time.Second
	srv.WriteTimeout = 10 * time.Second
	srv.MaxMessageBytes = 10 << 20
	srv.MaxRecipients = 10
	srv.AllowInsecureAuth = true

	log.Printf("📡 SMTP server listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
