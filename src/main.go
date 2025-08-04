package main

import (
	"flag"
	"fmt"
	"log"
	"strings"
	smtplistner "xia-smtp-go/src/smtp-listner"
)

func printBranding() {
	border := strings.Repeat("---", 20)
	fmt.Println(border)
	fmt.Println("🚀  Xia SMTP CLI Tool")
	fmt.Println()
	fmt.Println("Author  ||-> Sian")
	fmt.Println("GitHub  ||-> https://github.com/a4arpon")
	fmt.Println("Website ||-> https://a4arpon.vercel.app")
	fmt.Println(border)
	fmt.Println()
}

func main() {

	printBranding()

	mode := flag.String("mode", "listen", "Mode to run: listen or publish")

	flag.Parse()

	switch *mode {
	case "listen":
		log.Println("Starting in listener mode...")
		smtplistner.SMTPListeningMode()
	case "publish":
		log.Println("Starting in publisher mode...")
		fmt.Println("Publish mode not implemented yet")
	default:
		panic("Invalid mode")
	}

}
