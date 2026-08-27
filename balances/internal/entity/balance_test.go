package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateNewBalance(t *testing.T) {
	balance := NewBalance("35eb043a-ab88-4deb-98fb-b280d156c5c2", 1000);
	assert.NotNil(t, balance)
	assert.Equal(t, "35eb043a-ab88-4deb-98fb-b280d156c5c2", balance.AccountID)
	assert.Equal(t, 1000.0, balance.Amount)
}
