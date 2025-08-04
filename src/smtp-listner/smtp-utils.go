package smtplistner

import (
	"bytes"
	"encoding/json"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Email struct {
	MailAddress string       `json:"mail_address"`
	Subject     string       `json:"subject"`
	Body        string       `json:"body"`
	From        string       `json:"from"`
	To          string       `json:"to"`
	Timestamp   string       `json:"timestamp"`
	Attachments []Attachment `json:"attachments"`
}

type Attachment struct {
	FileName string `json:"file_name"`
	FilePath string `json:"file_content_path"`
}

/**
* -----------------------------------------------------------
* ParseEmail
* Description: Parse the email from the client.
* -----------------------------------------------------------
 */

func ParseEmail(data []byte) Email {
	msg, _ := mail.ReadMessage(bytes.NewReader(data))

	subject := msg.Header.Get("Subject")
	from := msg.Header.Get("From")
	to := msg.Header.Get("To")
	bodyBuf := new(bytes.Buffer)
	bodyBuf.ReadFrom(msg.Body)

	return Email{
		MailAddress: to,
		Subject:     subject,
		Body:        bodyBuf.String(),
		From:        from,
		To:          to,
		Timestamp:   time.Now().Format("2006-01-02 15:04:05"),
	}
}

func ToFileName(to string) string {
	now := time.Now().Format("15:04:05-02Jan2006")
	cleanTo := strings.ReplaceAll(to, ":", "_")
	return now + ":" + cleanTo
}

func WriteEmailsToFile(email Email) (string, error) {
	dir := "/tmp/xia-smtp-go/emails"

	err := os.MkdirAll(dir, 0755)

	if err != nil {
		return "", err
	}

	fileName := filepath.Join(dir, ToFileName(email.To)+".json")

	file, err := os.Create(fileName)

	if err != nil {
		return "", err
	}

	defer file.Close()

	encoder := json.NewEncoder(file)

	encoder.SetIndent("", "  ")

	err = encoder.Encode(email)

	if err != nil {
		return "", err
	}

	return fileName, nil
}
