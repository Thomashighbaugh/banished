package helpers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Thomashighbaugh/banished/pkg/models"
	"github.com/xhit/go-simple-mail/v2"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

var lastEmailSent time.Time

// Rate limiting configuration
const (
	EmailRateLimit = 1 * time.Second  // Minimum delay between emails
	MaxRetries     = 3                // Maximum retry attempts
	RetryBackoff   = 30 * time.Second // Backoff time for rate limit errors
)

func EmailSend(smtpConfig *models.SmtpConfig, userConfig *models.UserConfig, orgConfig *models.OrganizationConfig,
	regulationType string, actionType string, emailContent string) error {

	// Check if SMTP username and password are provided
	if len(smtpConfig.Username) == 0 || len(smtpConfig.Password) == 0 {
		return errors.New("SMTP Username & Password required")
	}

	// Rate limiting: ensure minimum delay between emails
	if !lastEmailSent.IsZero() {
		elapsed := time.Since(lastEmailSent)
		if elapsed < EmailRateLimit {
			sleepTime := EmailRateLimit - elapsed
			fmt.Printf("Rate limiting: waiting %v before sending next email...\n", sleepTime)
			time.Sleep(sleepTime)
		}
	}

	var lastErr error
	for attempt := 1; attempt <= MaxRetries; attempt++ {
		err := sendEmailAttempt(smtpConfig, userConfig, orgConfig, regulationType, actionType, emailContent)
		if err == nil {
			lastEmailSent = time.Now()
			fmt.Printf("Email sent successfully via SMTP! (%s)\n", orgConfig.OrganizationName)
			return nil
		}

		lastErr = err

		// Check if this is a rate limiting error
		if isRateLimitError(err) {
			if attempt < MaxRetries {
				fmt.Printf("Rate limit detected, waiting %v before retry %d/%d...\n", RetryBackoff, attempt+1, MaxRetries)
				time.Sleep(RetryBackoff)
				continue
			}
		}

		// For non-rate-limit errors, fail immediately
		if !isRetryableError(err) {
			return fmt.Errorf("email send failed for %s: %w", orgConfig.OrganizationName, err)
		}

		// For other retryable errors, wait a shorter time
		if attempt < MaxRetries {
			waitTime := time.Duration(attempt) * 5 * time.Second
			fmt.Printf("Email send failed, retrying in %v (attempt %d/%d): %v\n", waitTime, attempt+1, MaxRetries, err)
			time.Sleep(waitTime)
		}
	}

	return fmt.Errorf("email send failed after %d attempts for %s: %w", MaxRetries, orgConfig.OrganizationName, lastErr)
}

// sendEmailAttempt performs a single email send attempt
func sendEmailAttempt(smtpConfig *models.SmtpConfig, userConfig *models.UserConfig, orgConfig *models.OrganizationConfig,
	regulationType string, actionType string, emailContent string) error {

	server := mail.NewSMTPClient()

	// SMTP Server
	server.Host = smtpConfig.Hostname
	server.Port = smtpConfig.Port
	server.Username = smtpConfig.Username
	server.Password = smtpConfig.Password
	server.Encryption = mail.EncryptionSTARTTLS

	// Variable to keep alive connection
	server.KeepAlive = false

	// Timeout for connect to SMTP Server
	server.ConnectTimeout = 10 * time.Second

	// Timeout for send the data and wait respond
	server.SendTimeout = 10 * time.Second

	// SMTP client
	smtpClient, err := server.Connect()
	if err != nil {
		return err
	}

	// New email simple html with inline and CC
	email := mail.NewMSG()
	email.SetFrom(smtpConfig.Username).
		SetSubject(fmt.Sprintf("%s %s - %s %s", strings.ToUpper(regulationType), strings.ToUpper(actionType), userConfig.FirstName, userConfig.LastName)).
		SetBody(mail.TextPlain, emailContent)

	// Add Receiver email addresses
	for _, emailInfo := range orgConfig.Contact.Email {
		email.AddTo(emailInfo.Address)
	}

	// always check error after send
	if email.Error != nil {
		return email.Error
	}

	// Call Send and pass the client
	return email.Send(smtpClient)
}

// isRateLimitError checks if the error indicates rate limiting
func isRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "rate limit") ||
		strings.Contains(errStr, "too many") ||
		strings.Contains(errStr, "quota") ||
		strings.Contains(errStr, "throttle") ||
		strings.Contains(errStr, "429")
}

// isRetryableError checks if the error is worth retrying
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "connection") ||
		strings.Contains(errStr, "network") ||
		strings.Contains(errStr, "temporary")
}

type etherealAccount struct {
	Username string `json:"user"`
	Password string `json:"pass"`
	Website  string `json:"web"`
	Status   string `json:"status"`

	Imap struct {
		Host   string `json:"host"`
		Port   int    `json:"port"`
		Secure bool   `json:"secure"`
	} `json:"imap"`
	Pop3 struct {
		Host   string `json:"host"`
		Port   int    `json:"port"`
		Secure bool   `json:"secure"`
	} `json:"pop3"`
	Smtp struct {
		Host   string `json:"host"`
		Port   int    `json:"port"`
		Secure bool   `json:"secure"`
	} `json:"smtp"`
}

// generate a smtpConfig for https://ethereal.email/
// https://github.com/nodemailer/nodemailer/blob/3491486281ea2e2cba9a07d4df14d136f6ebb153/lib/nodemailer.js#L58-L124
// Ethereal is a fake SMTP service, mostly aimed at Nodemailer and EmailEngine users (but not limited to).
// It's a completely free anti-transactional email service where messages never get delivered.
func EmailTestSmtpConfig() (*models.SmtpConfig, error) {

	values := map[string]string{"requestor": "banished", "version": "0.0.1"}
	jsonData, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	resp, err := http.Post("https://api.nodemailer.com/user", "application/json",
		bytes.NewBuffer(jsonData))

	if err != nil {
		return nil, err
	}

	var res etherealAccount
	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return nil, err
	}
	if res.Status != "success" {
		return nil, errors.New("could not create test account on https://ethereal.email ")
	}

	file, _ := json.MarshalIndent(res, "", " ")
	_ = ioutil.WriteFile("ethereal.credentials.json", file, 0644)

	return &models.SmtpConfig{
		Hostname: res.Smtp.Host,
		Port:     res.Smtp.Port,
		Username: res.Username,
		Password: res.Password,
	}, nil
}
