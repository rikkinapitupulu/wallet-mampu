package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"
	"wallet-mampu/internal/database"
	"wallet-mampu/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Helper to validate ownership
func validateUserAccess(c *gin.Context, requestedUserID uint) (uint, bool) {
	tokenUserIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized: missing user identity",
		})
		return 0, false
	}

	tokenUserID := tokenUserIDRaw.(uint)

	// if user send user_id but different token
	if requestedUserID != 0 && requestedUserID != tokenUserID {
		log.Printf(
			"SECURITY ALERT: token user %d tried to access user %d",
			tokenUserID,
			requestedUserID,
		)

		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied: user_id does not match logged-in user",
		})
		return 0, false
	}

	return tokenUserID, true
}

func GetBalance(c *gin.Context) {
	queryUserIDStr := c.Query("user_id")

	var requestedUserID uint
	if queryUserIDStr != "" {
		if id, err := strconv.Atoi(queryUserIDStr); err == nil {
			requestedUserID = uint(id)
		}
	}

	userID, valid := validateUserAccess(c, requestedUserID)
	if !valid {
		return
	}

	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"balance": wallet.Balance,
	})
}

func Withdraw(c *gin.Context) {
	var input models.TransactionInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// validate WALLET
	userID, valid := validateUserAccess(c, 0)
	if !valid {
		return
	}

	var wallet models.Wallet
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Set("gorm:query_option", "FOR UPDATE").
			Where("user_id = ?", userID).
			First(&wallet).Error; err != nil {
			return err
		}

		if wallet.Balance < input.Amount {
			return gorm.ErrInvalidData
		}

		wallet.Balance -= input.Amount
		if err := tx.Save(&wallet).Error; err != nil {
			return err
		}

		return tx.Create(&models.Transaction{
			WalletID:  wallet.ID,
			Amount:    input.Amount,
			Type:      "WITHDRAWAL",
			Reference: "W-" + time.Now().Format("20060102150405"),
			CreatedAt: time.Now(),
		}).Error
	})

	if err != nil {
		if err == gorm.ErrInvalidData {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient balance"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Withdrawal successful",
		"balance": wallet.Balance,
	})
}

func Deposit(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	var input models.TransactionInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Security Check
	userID, valid := validateUserAccess(c, 0)
	if !valid {
		return
	}

	var wallet models.Wallet
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Added Lock for Deposit as well for consistency and to prevent potential race conditions in reading balance
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("user_id = ?", userID).First(&wallet).Error; err != nil {
			return err
		}

		wallet.Balance += input.Amount
		if err := tx.Save(&wallet).Error; err != nil {
			return err
		}

		transaction := models.Transaction{
			WalletID:  wallet.ID,
			Amount:    input.Amount,
			Type:      "DEPOSIT",
			Reference: "D-" + time.Now().Format("20060102150405"),
			CreatedAt: time.Now(),
		}
		if err := tx.Create(&transaction).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Deposit failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Deposit successful",
		"balance": wallet.Balance,
	})
}
