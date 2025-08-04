package smtplistner

import (
	"bytes"
	"io"
	"log"

	"github.com/emersion/go-smtp"
)

type SMTPSession struct{}

/**
* -----------------------------------------------------------
* AuthPlain: Authenticate the user using the PLAIN method.
* -----------------------------------------------------------
 */

func (session *SMTPSession) AuthPlain(username string, password string) error {
	return nil
}

/**
* -----------------------------------------------------------
* Data
* - Steps: 1. Read the email from the client.
*          2. Parse the email.
*          3. Write the email to a file.
*          4. Return nil.
*
*          Note: The email is written to a file in the following format:
*          <timestamp>:<to-address>.json
* -----------------------------------------------------------
 */

func (session *SMTPSession) Data(r io.Reader) error {
	buffer := new(bytes.Buffer)

	if _, err := buffer.ReadFrom(r); err != nil {
		return err
	}

	email := ParseEmail(buffer.Bytes())

	fileName, err := WriteEmailsToFile(email)

	if err != nil {
		return err
	}

	log.Printf("\n|---------------------------------------------------------------\n"+
		"| Timestamp: %s\n"+
		"|---\n"+
		"| Mail Sent From: %s\n"+
		"| Mail Address: %s\n"+
		"| Storage Address: %s\n"+
		"|---------------------------------------------------------------",
		email.Timestamp,
		email.From,
		email.MailAddress,
		fileName,
	)

	return nil

}

func (s *SMTPSession) Mail(from string, opts *smtp.MailOptions) error {
	return nil
}

func (s *SMTPSession) Rcpt(to string, opts *smtp.RcptOptions) error {

	return nil
}

func (s *SMTPSession) Reset() {}

func (s *SMTPSession) Logout() error {
	return nil
}
