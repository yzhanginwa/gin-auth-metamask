package handlers

import (
	"gin-auth-metamask/config"
	"gin-auth-metamask/models"
	"gin-auth-metamask/store"
	"gin-auth-metamask/utils"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	config     *config.Config
	userStore  store.UserStore
	nonceStore store.NonceStore
}

func NewAuthHandler(cfg *config.Config, userStore store.UserStore, nonceStore store.NonceStore) *AuthHandler {
	return &AuthHandler{
		config:     cfg,
		userStore:  userStore,
		nonceStore: nonceStore,
	}
}

type ChallengeRequest struct {
	Address string `json:"address" binding:"required"`
}

type ChallengeResponse struct {
	Nonce   string `json:"nonce"`
	Message string `json:"message"`
}

type VerifyRequest struct {
	Address   string `json:"address" binding:"required"`
	Signature string `json:"signature" binding:"required"`
}

type VerifyResponse struct {
	Token string `json:"token"`
	User  models.User `json:"user"`
}

// Challenge generates a nonce for an Ethereum address
func (h *AuthHandler) Challenge(c *gin.Context) {
	var req ChallengeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Validate Ethereum address format
	address := strings.ToLower(req.Address)
	if !strings.HasPrefix(address, "0x") || len(address) != 42 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address format"})
		return
	}

	// Generate a new nonce
	nonce, err := utils.GenerateNonce()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate nonce"})
		return
	}

	// Delete any existing nonces for this address
	h.nonceStore.DeleteByAddress(address)

	// Store the nonce (expires in 5 minutes)
	if err := h.nonceStore.Create(address, nonce, time.Now().Add(5*time.Minute)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store nonce"})
		return
	}

	// Create the message that should be signed
	message := utils.CreateMessage(nonce)

	c.JSON(http.StatusOK, ChallengeResponse{
		Nonce:   nonce,
		Message: message,
	})
}

// Verify verifies a signature and returns a JWT token
func (h *AuthHandler) Verify(c *gin.Context) {
	var req VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Normalize address
	address := strings.ToLower(req.Address)

	// Find the nonce for this address
	nonceModel, err := h.nonceStore.FindByAddress(address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve nonce"})
		return
	}
	if nonceModel == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No challenge found for this address"})
		return
	}

	// Check if the nonce has expired
	if time.Now().After(nonceModel.ExpiresAt) {
		h.nonceStore.Delete(nonceModel.ID)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Challenge has expired"})
		return
	}

	// Create the message that was signed
	message := utils.CreateMessage(nonceModel.Nonce)

	// Verify the signature
	valid, err := utils.VerifySignature(req.Address, message, req.Signature)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify signature"})
		return
	}

	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	// Delete the used nonce
	h.nonceStore.Delete(nonceModel.ID)

	// Find or create the user
	user, err := h.userStore.FindByAddress(address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}
	if user == nil {
		// User doesn't exist, create a new one
		user = &models.User{
			EthereumAddress: address,
		}
		if err := h.userStore.Create(user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.EthereumAddress, h.config.JWT.Secret, h.config.JWT.ExpirationTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, VerifyResponse{
		Token: token,
		User:  *user,
	})
}
