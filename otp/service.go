package otp

import (
	"fmt"
	"math/rand"
	"regexp"
	"time"
)

type Service struct{}

var otpStore = make(map[string]OTP)

func NewService() *Service {
	return &Service{}
}

// here, validation for email format like(hk08@gmail.com)
func isValidEmail(email string) bool {
	regex := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	return regexp.MustCompile(regex).MatchString(email)
}

// this condition is for user phone no must be 10 digit
func isValidPhone(phone string) bool {
	regex := `^[0-9]{10}$`
	return regexp.MustCompile(regex).MatchString(phone)
}

func generateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

// here, otp send process start
func (s *Service) SendOTP(user map[string]interface{}) error {
	email, ok := user["email"].(string)

	//  email is not enterd then showing
	if !ok || email == "" {
		return fmt.Errorf("email is required")
	}

	// if mail format is not corrwect then
	if !isValidEmail(email) {
		return fmt.Errorf("invalid email format (example: abc@gmail.com)")
	}
	//  here, validation started for phone number
	phone, ok := user["phone"].(string)
	if !ok || phone == "" {
		return fmt.Errorf("phone number is required")
	}

	if !isValidPhone(phone) {
		return fmt.Errorf("phone number must be exactly 10 digits")
	}
	// if password blank message show "password required"
	password, ok := user["password"].(string)
	if !ok || password == "" {
		return fmt.Errorf("password required")
	}

	code := generateOTP()

	otpStore[email] = OTP{
		Email:     email,
		Code:      code,
		ExpiresAt: time.Now().Add(1 * time.Minute),
		UserData:  user,
	}

	fmt.Println("OTP:", code)
	return nil
}

// once , otp verified then, user stored into database
func (s *Service) VerifyOTP(email, code string) (map[string]interface{}, error) {
	data, exists := otpStore[email]
	if !exists {
		return nil, fmt.Errorf("otp not found")
	}

	if data.Code != code || time.Now().After(data.ExpiresAt) {
		return nil, fmt.Errorf("invalid or expired otp")
	}

	delete(otpStore, email)

	return data.UserData, nil
}
