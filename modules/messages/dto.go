package messages

type SendInvoiceRequestDto struct {
	To             string `json:"to" binding:"required"`
	ClientName     string `json:"client_name" binding:"required"`
	InvoiceNo      string `json:"invoice_no" binding:"required"`
	InvoiceDate    string `json:"invoice_date" binding:"required"`
	InvoiceTotal   string `json:"invoice_total" binding:"required"`
	InvoiceDueDate string `json:"invoice_due_date" binding:"required"`
}

type SendInvoiceResponseDto struct {
	MessagingProduct string `json:"messaging_product"`
	Contacts         []struct {
		Input string `json:"input"`
		WaID  string `json:"wa_id"`
	} `json:"contacts"`
	Messages []struct {
		ID            string `json:"id"`
		MessageStatus string `json:"message_status"`
	} `json:"messages"`
}
