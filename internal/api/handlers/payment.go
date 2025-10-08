package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sammyklan3/zeno/internal/db/models"
)

type PaymentRequest struct {
	Chain    string `json:"chain"`
	Token    string `json:"token"`
	Amount   string `json:"amount"`
	Receiver string `json:"receiver"`
}

type PaymentResponse struct {
	PaymentID string `json:"payment_id"`
	Chain     string `json:"chain"`
	Token     string `json:"token"`
	Amount    string `json:"amount"`
	Status    string `json:"status"`
	Address   string `json:"address"`
}


// InitiatePayment godoc
// @Summary Initiate a new payment
// @Description Create a new payment entry and return payment address
// @Tags Payments
// @Accept json
// @Produce json
// @Param X-API-Key header string true "Merchant API Key"
// @Param payment body PaymentRequest true "Payment details"
// @Success 200 {object} PaymentResponse
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /payments/initiate [post]
func (h *Handler) InitiatePayment(c *gin.Context) {
	ctx := context.Background()

	// Validate merchant
	apiKey := c.GetHeader("X-API-Key")
	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing X-API-Key header"})
		return
	}

	merchant, err := h.Repos.Merchant.FindByAPIKey(ctx, apiKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query merchant"})
		return
	}
	if merchant == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
		return
	}

	// Parse request
	var req PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	if req.Amount == "" || req.Token == "" || req.Chain == "" || req.Receiver == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		return
	}

	// Create payment record
	payment := &models.Payment{
		ID:         uuid.New(),
		MerchantID: merchant.ID,
		Chain:      req.Chain,
		Token:      req.Token,
		Amount:     req.Amount,
		Status:     models.StatusPending,
		Receiver:   req.Receiver,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := h.Repos.Payment.Create(ctx, payment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create payment"})
		return
	}

	// Return response
	resp := PaymentResponse{
		PaymentID: payment.ID.String(),
		Chain:     req.Chain,
		Token:     req.Token,
		Amount:    req.Amount,
		Status:    string(payment.Status),
		Address:   req.Receiver,
	}

	c.JSON(http.StatusOK, resp)
}
