package util

import "log"

func SendResetPassword(email, link string) {
	log.Println("Send reset password to:", email)
	log.Println("Reset link:", link)
}
