package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func GenerateRandomOTP() string {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "123456"
	}
	return fmt.Sprintf("%06d", n.Int64())
}
