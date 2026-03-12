package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const (
	ExchangeNotifications = "notify"
	RouteToEmail          = "email"
	RouteToSMS            = "sms"

	TemplateChangeOfParticularsApproved    = "change_of_particulars.approved"
	TemplateRenewalApproved                = "renewal.approved"
	TemplateRegistrationApproved           = "registration.approved"
	TemplateDeRegistrationApproved         = "deregistration.approved"
	TemplateAdequacyAssessmentQueried      = "adequacy_assessment.queried"
	TemplateDpiaQueried                    = "dpia.queried"
	TemplateDpiaReviewed                   = "dpia.reviewed"
	TemplateComplianceReviewed             = "compliance.reviewed"
	TemplateRegistrationQueried            = "registration.queried"
	TemplateDeRegistrationQueried          = "deregistration.queried"
	TemplateCertificationQueried           = "certification.queried"
	TemplateComplianceQueried              = "compliance.queried"
	TemplateApplicationSubmitted           = "application.submitted"
	TemplateComplaintQueried               = "complaint.queried"
	TemplateComplaintSubmittedOrganization = "complaint.submitted.organization"
	TemplateComplaintSubmittedCustomer     = "complaint.submitted.customer"
	TemplateRemedialActionPlanQueried      = "remedial_action_plan.queried"
	TemplateRemedialActionPlanReviewed     = "remedial_action_plan.reviewed"
	TemplateAuditReviewed                  = "audit.reviewed"
	TemplateOtp                            = "otp"
	TemplatePasswordReset                  = "password-reset"
	TemplateAccountActivated               = "account-activated"
	TemplateComplaintReviewed              = "complaint.reviewed"
	TemplateBreachReviewed                 = "breach.reviewed"
	TemplateBreachQueried                  = "breach.queried"
	TemplateCertificationApproved          = "certification.approved"
	TemplateAdequacyAssessmentReviewed     = "adequacy_assessment.reviewed"
)

type Medium string

const (
	SMSMedium      Medium = "sms"
	EmailMedium    Medium = "email"
	WhatsAppMedium Medium = "whatsapp"
)

type Recipient struct {
	ID      uuid.UUID `json:"id,omitempty" validator:"omitempty"`
	Name    string    `json:"name,omitempty" validator:"omitempty"`
	Phone   string    `json:"phone,omitempty" validator:"omitempty"`
	Email   string    `json:"email,omitempty" validator:"omitempty,email"`
	Country string    `json:"country,omitempty" validator:"omitempty,iso3166_1_alpha2"`

	Retries int `json:"retries,omitempty"`
}

type NotificationPayload struct {
	MessageID   *uuid.UUID     `json:"messageID,omitempty"`
	Template    string         `json:"template"`
	Recipients  []Recipient    `json:"recipients" validate:"required,min=1"`
	CC          []Recipient    `json:"cc,omitempty" `
	BCC         []Recipient    `json:"bcc,omitempty" `
	Mediums     []Medium       `json:"mediums"`
	Data        map[string]any `json:"data,omitempty"`
	Attachments []string       `json:"attachments,omitempty"`
}

type notificationClient struct {
	baseUrl string
}

func (c *notificationClient) AttemptSendingLater(notificationPayload NotificationPayload) {
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.Send(bgCtx, notificationPayload); err != nil {
			fmt.Println("Error sending notification: ", err)
		}
	}()
}

type NotificationClient interface {
	Send(ctx context.Context, payload NotificationPayload) error
	AttemptSendingLater(payload NotificationPayload)
}

func NewNotificationClient(baseUrl string) NotificationClient {

	return &notificationClient{
		baseUrl: baseUrl,
	}
}

func (c *notificationClient) Send(ctx context.Context, payload NotificationPayload) error {
	url := fmt.Sprintf("%s/messenger/send", c.baseUrl)

	marshaledBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(marshaledBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read error response: %v", err)
		}
		return fmt.Errorf("failed to send message(status %d): %s", resp.StatusCode, string(bodyBytes))
	}
	return nil
}
