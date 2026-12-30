package domain

import (
	"strings"
	"testing"

	"github.com/diagnoxix/adapters/db"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func TestUserRegistrationValidation(t *testing.T) {
	validate := validator.New()
	validPassword := strings.Repeat("x", 12)
	mismatchedPassword := strings.Repeat("y", 12)
	valid := UserRegisterDTO{
		FirstName: "Ada", LastName: "Lovelace", Email: "ada@example.com",
		Password: validPassword, ConfirmPassword: validPassword,
		UserType: db.UserEnum("PATIENT"),
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid registration failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*UserRegisterDTO)
	}{
		{name: "invalid email", edit: func(dto *UserRegisterDTO) { dto.Email = "invalid" }},
		{name: "password confirmation mismatch", edit: func(dto *UserRegisterDTO) { dto.ConfirmPassword = mismatchedPassword }},
		{name: "password too short", edit: func(dto *UserRegisterDTO) { dto.Password = "short" }},
		{name: "unsupported user type", edit: func(dto *UserRegisterDTO) { dto.UserType = "ADMIN" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := valid
			tt.edit(&dto)
			if err := validate.Struct(dto); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}

	if err := validate.Struct(PhoneRegisterDTO{
		FirstName: "Ada", LastName: "Lovelace", PhoneNumber: "+14155552671",
		Password: validPassword, ConfirmPassword: validPassword,
		UserType: db.UserEnum("PATIENT"),
	}); err != nil {
		t.Fatalf("valid phone registration failed validation: %v", err)
	}
	if err := validate.Struct(PhoneRegisterDTO{PhoneNumber: "4155552671"}); err == nil {
		t.Fatal("expected non-E.164 phone to fail validation")
	}
}

func TestUserCredentialDTOValidation(t *testing.T) {
	validate := validator.New()
	validPassword := strings.Repeat("p", 12)
	mismatchedPassword := strings.Repeat("m", 12)
	resetToken := strings.Repeat("r", 12)
	verificationToken := strings.Repeat("v", 12)

	validReset := ResetPasswordDTO{
		Email: "ada@example.com", Token: resetToken,
		NewPassword: validPassword, ConfirmPassword: validPassword,
	}
	if err := validate.Struct(validReset); err != nil {
		t.Fatalf("valid password reset failed validation: %v", err)
	}
	validUpdate := UpdatePasswordDTO{NewPassword: validPassword, ConfirmPassword: validPassword}
	if err := validate.Struct(validUpdate); err != nil {
		t.Fatalf("valid password update failed validation: %v", err)
	}
	if err := validate.Struct(UserSignInDTO{Email: "ada@example.com", Password: validPassword}); err != nil {
		t.Fatalf("valid sign-in failed validation: %v", err)
	}
	if err := validate.Struct(EmailVerificationDTO{Email: "ada@example.com", Token: verificationToken}); err != nil {
		t.Fatalf("valid email verification failed validation: %v", err)
	}
	if err := validate.Struct(RequestPasswordResetDTO{Email: "ada@example.com"}); err != nil {
		t.Fatalf("valid password reset request failed validation: %v", err)
	}
	if err := validate.Struct(ResetPasswordDTO{
		Email: "ada@example.com", Token: resetToken,
		NewPassword: validPassword, ConfirmPassword: mismatchedPassword,
	}); err == nil {
		t.Fatal("expected mismatched reset password confirmation to fail validation")
	}
}

func TestBuildNewUserAndPasswordHelpers(t *testing.T) {
	createdAdmin := uuid.New()
	validPassword := strings.Repeat("h", 12)
	incorrectPassword := strings.Repeat("i", 12)
	params, err := BuildNewUser(UserRegisterDTO{
		FirstName: "Ada", LastName: "Lovelace", Email: "ada@example.com",
		Password: validPassword, ConfirmPassword: validPassword,
		UserType: db.UserEnum("PATIENT"), CreatedAdmin: createdAdmin,
	})
	if err != nil {
		t.Fatalf("BuildNewUser() error = %v", err)
	}
	if !params.Email.Valid || params.Email.String != "ada@example.com" {
		t.Fatalf("email params = %#v", params.Email)
	}
	if !params.CreatedAdmin.Valid || params.CreatedAdmin.Bytes != createdAdmin {
		t.Fatalf("created admin params = %#v", params.CreatedAdmin)
	}
	if !params.Fullname.Valid || params.Fullname.String != "Ada Lovelace" {
		t.Fatalf("full name params = %#v", params.Fullname)
	}
	if params.Password == validPassword {
		t.Fatal("BuildNewUser stored the password in plaintext")
	}
	if err := ComparePassword(db.User{Password: params.Password}, validPassword); err != nil {
		t.Fatalf("ComparePassword() rejected correct password: %v", err)
	}
	if err := ComparePassword(db.User{Password: params.Password}, incorrectPassword); err == nil {
		t.Fatal("ComparePassword() accepted incorrect password")
	}
}
