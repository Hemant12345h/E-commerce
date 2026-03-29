package otp

import (
	"fmt"
	"math/rand"
	"time"
)

type Service struct{}

var otpStore = make(map[string]OTP)
var verifiedEmails = make(map[string]bool)

func NewService() *Service {
	return &Service{}
}

func generateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func (s *Service) SendOTP(email string) {
	code := generateOTP()

	otpStore[email] = OTP{
		Email:     email,
		Code:      code,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}

	fmt.Println("OTP:", code) // replace with email sender
}

func (s *Service) VerifyOTP(email, code string) bool {
	data, exists := otpStore[email]
	if !exists {
		return false
	}

	if data.Code != code || time.Now().After(data.ExpiresAt) {
		return false
	}

	delete(otpStore, email)
	verifiedEmails[email] = true
	return true
}

func (s *Service) IsVerified(email string) bool {
	return verifiedEmails[email]
}