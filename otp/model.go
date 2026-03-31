package otp

import "time"

type OTP struct {
	Email     string
	Code      string
	ExpiresAt time.Time
	UserData  map[string]interface{}
}

