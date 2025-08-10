package services

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"

	"job-application-api/internal/config"
	"job-application-api/internal/models"
)

// EmailServiceImpl handles all email-related operations
type EmailServiceImpl struct {
	config *config.Config
}

// NewEmailService creates a new email service instance
func NewEmailService(cfg *config.Config) EmailService {
	return &EmailServiceImpl{
		config: cfg,
	}
}

// SendVerificationEmail sends an email verification email with a token
func (es *EmailServiceImpl) SendVerificationEmail(ctx context.Context, email, token string) error {
	subject := "Verify Your Email - Job Application Platform"
	body := fmt.Sprintf(`
		<h2>Welcome to Job Application Platform!</h2>
		<p>Please click the link below to verify your email address:</p>
		<p><a href="%s/auth/verify-email?token=%s">Verify Email</a></p>
		<p>This link will expire in 1 hour.</p>
		<p>If you didn't create an account, please ignore this email.</p>
	`, es.config.FromEmail, token)

	return es.sendEmail(email, subject, body)
}

// SendApplicationNotification sends notification to company when someone applies
func (es *EmailServiceImpl) SendApplicationNotification(ctx context.Context, companyEmail, jobTitle, applicantName string) error {
	subject := "New Job Application Received"
	body := fmt.Sprintf(`
		<h2>New Job Application</h2>
		<p>You have received a new application for the position: <strong>%s</strong></p>
		<p>Applicant: <strong>%s</strong></p>
		<p>Please log in to your dashboard to review this application.</p>
	`, jobTitle, applicantName)

	return es.sendEmail(companyEmail, subject, body)
}

// SendStatusUpdateNotification sends notification to applicant when status changes
func (es *EmailServiceImpl) SendStatusUpdateNotification(ctx context.Context, applicantEmail, jobTitle string, status models.ApplicationStatus) error {
	subject := fmt.Sprintf("Application Status Update - %s", jobTitle)
	
	var statusMessage string
	switch status {
	case models.StatusReviewed:
		statusMessage = "Your application has been reviewed and is under consideration."
	case models.StatusInterview:
		statusMessage = "Congratulations! You have been selected for an interview."
	case models.StatusRejected:
		statusMessage = "We regret to inform you that your application was not selected for this position."
	case models.StatusHired:
		statusMessage = "Congratulations! You have been hired for this position."
	default:
		statusMessage = "Your application status has been updated."
	}

	body := fmt.Sprintf(`
		<h2>Application Status Update</h2>
		<p>Job: <strong>%s</strong></p>
		<p>Status: <strong>%s</strong></p>
		<p>%s</p>
		<p>Thank you for your interest in this position.</p>
	`, jobTitle, string(status), statusMessage)

	return es.sendEmail(applicantEmail, subject, body)
}

// sendEmail sends an email using SMTP
func (es *EmailServiceImpl) sendEmail(to, subject, body string) error {
	// Check if SMTP is configured
	if es.config.SMTPHost == "" || es.config.SMTPUsername == "" || es.config.SMTPPassword == "" {
		// In development, just log the email instead of sending
		fmt.Printf("Email would be sent to %s:\nSubject: %s\nBody: %s\n", to, subject, body)
		return nil
	}

	// Create email headers
	headers := make(map[string]string)
	headers["From"] = es.config.FromEmail
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	// Build email message
	var message strings.Builder
	for key, value := range headers {
		message.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}
	message.WriteString("\r\n")
	message.WriteString(body)

	// Create SMTP auth
	auth := smtp.PlainAuth("", es.config.SMTPUsername, es.config.SMTPPassword, es.config.SMTPHost)

	// Send email
	addr := fmt.Sprintf("%s:%d", es.config.SMTPHost, es.config.SMTPPort)
	
	// Use TLS for secure connection
	tlsConfig := &tls.Config{
		ServerName: es.config.SMTPHost,
	}
	
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, es.config.SMTPHost)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer client.Close()

	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	if err = client.Mail(es.config.FromEmail); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	if err = client.Rcpt(to); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to create message writer: %w", err)
	}
	defer writer.Close()

	_, err = writer.Write([]byte(message.String()))
	if err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
} 