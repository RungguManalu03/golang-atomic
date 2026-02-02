package security

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	password := "TestPassword123"
	hash, err := HashPassword(password, 10)

	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPasswordHash(t *testing.T) {
	password := "TestPassword123"
	hash, _ := HashPassword(password, 10)

	t.Run("Correct password", func(t *testing.T) {
		result := CheckPasswordHash(password, hash)
		assert.True(t, result)
	})

	t.Run("Incorrect password", func(t *testing.T) {
		result := CheckPasswordHash("WrongPassword", hash)
		assert.False(t, result)
	})
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "Valid password",
			password: "SecurePass123",
			wantErr:  false,
		},
		{
			name:     "Too short",
			password: "Short1",
			wantErr:  true,
		},
		{
			name:     "No uppercase",
			password: "nocapital123",
			wantErr:  true,
		},
		{
			name:     "No lowercase",
			password: "NOLOWER123",
			wantErr:  true,
		},
		{
			name:     "No number",
			password: "NoNumberHere",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGenerateSecureToken(t *testing.T) {
	token1, err1 := GenerateSecureToken(32)
	token2, err2 := GenerateSecureToken(32)

	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.NotEmpty(t, token1)
	assert.NotEmpty(t, token2)
	assert.NotEqual(t, token1, token2) // Tokens should be unique
}

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Normal string",
			input:    "Normal String",
			expected: "Normal String",
		},
		{
			name:     "String with script tag",
			input:    "Hello <script>alert('xss')</script> World",
			expected: "Hello  World",
		},
		{
			name:     "String with HTML tags",
			input:    "Text with <b>bold</b> and <i>italic</i>",
			expected: "Text with  and ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateNIK(t *testing.T) {
	tests := []struct {
		name  string
		nik   string
		valid bool
	}{
		{
			name:  "Valid NIK",
			nik:   "3201234567890001",
			valid: true,
		},
		{
			name:  "Too short",
			nik:   "320123456789",
			valid: false,
		},
		{
			name:  "Too long",
			nik:   "32012345678900001",
			valid: false,
		},
		{
			name:  "Contains letters",
			nik:   "3201234567890ABC",
			valid: false,
		},
		{
			name:  "Empty string",
			nik:   "",
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateNIK(tt.nik)
			assert.Equal(t, tt.valid, result)
		})
	}
}
