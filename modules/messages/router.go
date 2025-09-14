package messages

import (
	"fmt"
	"net/http"
	"os"

	"wachat.digihub.id/common/response"
	"wachat.digihub.id/middleware"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// router initialization
func Initiate(router *gin.RouterGroup) {
	messageService := NewService()

	// get auth token from environment variable
	authToken := os.Getenv("API_TOKEN")

	// messages endpoint
	messages := router.Group("/messages")

	// messages endpoint send invoice
	messages.POST("/send-invoice", middleware.AuthMiddleware(authToken), func(ctx *gin.Context) {
		sendInvoice(ctx, messageService)
	})
}

// controller logic to handle sending an invoice
func sendInvoice(ctx *gin.Context, service Service) {

	var req SendInvoiceRequestDto

	// Parse & validate request body
	if err := ctx.ShouldBindJSON(&req); err != nil {

		// Convert error into a slice of human-friendly messages
		var errs []map[string]string
		if validateErrors, ok := err.(validator.ValidationErrors); ok {
			for _, fieldError := range validateErrors {
				errs = append(errs, map[string]string{
					"field": fieldError.Field(),
					"error": fmt.Sprintf("failed on '%s' validation", fieldError.Tag()),
				})
			}
		} else {
			errs = append(errs, map[string]string{
				"field": "request",
				"error": err.Error(),
			})
		}

		// Return validation errors in response
		ctx.JSON(http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "Invalid request data",
			Data:    errs,
		})
		return
	}

	// Validate phone number format (must start with country code 62)
	if len(req.To) < 5 || req.To[:2] != "62" {

		ctx.JSON(http.StatusBadRequest, response.APIResponse{
			Status:  "error",
			Message: "Invalid format.",
			Data: []map[string]string{
				{
					"field": "To",
					"error": "Invalid phone number format. Must start with country code ex: '62'.",
				},
			},
		})
		return
	}

	// controller logic to handle sending an invoice
	datas, err := service.SendInvoice(&req)

	// error response
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.APIResponse{
			Status:  "error",
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// success response
	ctx.JSON(http.StatusOK, response.APIResponse{
		Status:  "success",
		Message: "Invoice notification sent successfully",
		Data:    datas,
	})
}
