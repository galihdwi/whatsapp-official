package messages

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"wachat.digihub.id/common/client"
)

// MessageResponse struct to hold message response data
type Service interface {
	SendInvoice(req *SendInvoiceRequestDto) (response []SendInvoiceResponseDto, err error)
}

// service struct
type service struct {
	client *http.Client
}

// NewService initializes a new service instance
func NewService() Service {
	return &service{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CreateWhatsAppUrl constructs the WhatsApp API URL from environment variables
func CreateWhatsAppUrl() string {

	whatsappPhoneNumberID := os.Getenv("WHATSAPP_PHONE_NUMBER_ID")
	if whatsappPhoneNumberID == "" {
		return ""
	}

	whatsappAPIURL := os.Getenv("WHATSAPP_API_URL")
	if whatsappAPIURL == "" {
		return ""
	}

	whatsappAPIVersion := os.Getenv("WHATSAPP_API_VERSION")
	if whatsappAPIVersion == "" {
		return ""
	}

	return whatsappAPIURL + "/" + whatsappAPIVersion + "/" + whatsappPhoneNumberID
}

func PayloadInvoice(req *SendInvoiceRequestDto) string {
	return fmt.Sprintf(`{
		"messaging_product": "whatsapp",
		"to": "%s",
		"type": "template",
		"template": {
			"name": "invoice",
			"language": { "code": "id" },
			"components": [
				{
					"type": "body",
					"parameters": [
						{ "type": "text", "parameter_name": "client_name", "text": "%s" },
						{ "type": "text", "parameter_name": "invoice_no", "text": "%s" },
						{ "type": "text", "parameter_name": "invoice_date", "text": "%s" },
						{ "type": "text", "parameter_name": "invoice_total", "text": "%s" },
						{ "type": "text", "parameter_name": "invoice_due_date", "text": "%s" }
					]
				},
				{
					"type": "button",
					"sub_type": "url",
					"index": "0",
					"parameters": [
						{ "type": "text", "text": "%s" }
					]
				}
			]
		}
	}`, req.To, req.ClientName, req.InvoiceNo, req.InvoiceDate, req.InvoiceTotal, req.InvoiceDueDate, req.InvoiceNo)
}

// layer service to send invoice
func (s *service) SendInvoice(req *SendInvoiceRequestDto) (response []SendInvoiceResponseDto, err error) {
	// layer service
	baseURL := CreateWhatsAppUrl()
	if baseURL == "" {
		return nil, fmt.Errorf("missing required WhatsApp API environment variables")
	}

	url := baseURL + "/messages"
	payload := PayloadInvoice(req)

	// logic to send message using HTTP client
	byteResponse, err := client.DoPostRequest(s.client, url, strings.NewReader(payload))
	if err != nil {
		return
	}

	var resSendInvoiceData SendInvoiceResponseDto
	err = json.Unmarshal(byteResponse, &resSendInvoiceData)

	if err != nil {
		return
	}

	response = append(response, SendInvoiceResponseDto{
		MessagingProduct: resSendInvoiceData.MessagingProduct,
		Contacts:         resSendInvoiceData.Contacts,
		Messages:         resSendInvoiceData.Messages,
	})

	return response, nil
}
