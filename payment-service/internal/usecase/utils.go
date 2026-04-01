package usecase

import (
	"fmt"

	"github.com/google/uuid"
)

func generateID() string {
	return uuid.New().String()
}

func generateTxID() string {
	return "tx-" + uuid.New().String()
}

var ErrInvalidAmount = fmt.Errorf("amount must be greater than 0")
