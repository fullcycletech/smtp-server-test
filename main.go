package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	gomail "gopkg.in/mail.v2"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}

	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort, err := strconv.Atoi(os.Getenv("SMTP_PORT"))

	if err != nil {
		log.Fatalf("Error converting string to int: %v", err)
	}

	smtpUsername := os.Getenv("SMTP_USERNAME")
	smtpPassword := os.Getenv("SMTP_PASSWORD")

	fromAddress := os.Getenv("FROM_ADDRESS")
	toAddress := os.Getenv("TO_ADDRESS")

	// Create a new message
	message := gomail.NewMessage()

	// Set sender, recipient, and subject
	message.SetHeader("From", fromAddress)
	message.SetHeader("To", toAddress)
	message.SetHeader("Subject", "Smtp server test email")

	// Set body (plain text or HTML)
	message.SetBody("text/html", `
        <html>
            <body>
                <h2>This is a Test Email from Golang</h2>
                <p><b>Hello!</b> This test HTML email was sent using sample code!</p>
            </body>
        </html>
    `)

	// Create a dialer for your SMTP server
	dialer := gomail.NewDialer(smtpHost, smtpPort, smtpUsername, smtpPassword)

	// Send the email
	if err := dialer.DialAndSend(message); err != nil {
		log.Fatalf("Error sending email: %v", err)
	}

	fmt.Println("Email sent successfully with Gomail!")
}
