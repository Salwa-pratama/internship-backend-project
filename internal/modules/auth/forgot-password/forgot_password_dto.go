package forgotpassword

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// type ForgotPasswordRespon struct {
// 	Email string `json:"email"`
// }
