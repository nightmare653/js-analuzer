package analyzer

import (
	"testing"
)

func TestAWSAccessKeyDetection(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectMatch bool
	}{
		{
			name:        "Valid AWS Access Key",
			input:       "aws_access_key_id = AKIAIOSFODNN7EXAMPLE",
			expectMatch: true,
		},
		{
			name:        "AWS Key in variable",
			input:       "const accessKey = 'AKIAIOSFODNN7EXAMPLE';",
			expectMatch: true,
		},
		{
			name:        "Invalid AWS key (too short)",
			input:       "AKIA123",
			expectMatch: false,
		},
		{
			name:        "No AWS key",
			input:       "const myVar = 'some_value';",
			expectMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patternMatches := false
			for _, p := range Patterns {
				if p.Name == "AWS Access Key (AKIA...)" && p.Regex.MatchString(tt.input) {
					patternMatches = true
					break
				}
			}
			if patternMatches != tt.expectMatch {
				t.Errorf("got %v, want %v for input: %s", patternMatches, tt.expectMatch, tt.input)
			}
		})
	}
}

func TestCognitoUserPoolDetection(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectMatch bool
	}{
		{
			name:        "Valid Cognito UserPool ID",
			input:       "userPoolId: 'us-east-1_abc1234567'",
			expectMatch: true,
		},
		{
			name:        "Cognito in config",
			input:       "cognito: { userPoolId: 'eu-west-1_xyz9876543' }",
			expectMatch: true,
		},
		{
			name:        "Invalid Cognito (wrong format)",
			input:       "userPoolId: 'invalid_format'",
			expectMatch: false,
		},
		{
			name:        "No Cognito",
			input:       "const pool = 'my_pool';",
			expectMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patternMatches := false
			for _, p := range Patterns {
				if p.Name == "Cognito UserPool ID" && p.Regex.MatchString(tt.input) {
					patternMatches = true
					break
				}
			}
			if patternMatches != tt.expectMatch {
				t.Errorf("got %v, want %v for input: %s", patternMatches, tt.expectMatch, tt.input)
			}
		})
	}
}

func TestPrivateKeyDetection(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectMatch bool
	}{
		{
			name:        "PEM Private Key header",
			input:       "-----BEGIN RSA PRIVATE KEY-----",
			expectMatch: true,
		},
		{
			name:        "Encrypted private key",
			input:       "-----BEGIN ENCRYPTED PRIVATE KEY-----",
			expectMatch: true,
		},
		{
			name:        "No private key",
			input:       "-----BEGIN CERTIFICATE-----",
			expectMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patternMatches := false
			for _, p := range Patterns {
				if p.Name == "Private Key (PEM)" && p.Regex.MatchString(tt.input) {
					patternMatches = true
					break
				}
			}
			if patternMatches != tt.expectMatch {
				t.Errorf("got %v, want %v for input: %s", patternMatches, tt.expectMatch, tt.input)
			}
		})
	}
}

func TestMinificationDetection(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectMatch bool
	}{
		{
			name:        "Minified JS",
			input:       "var a=function(){return b(c,d)},e=function(){};",
			expectMatch: true,
		},
		{
			name:        "Very long line",
			input:       "const " + string(make([]byte, 500)) + " = 123;",
			expectMatch: true,
		},
		{
			name:        "Normal code",
			input:       "const myVar = 123;\nconst another = 456;",
			expectMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Check if it detects minification by heuristics
			isMinified := detectMinification(tt.input)
			if isMinified != tt.expectMatch {
				t.Errorf("got %v, want %v for input: %s", isMinified, tt.expectMatch, tt.input)
			}
		})
	}
}

// Helper function to detect minification (simplified version of what's in the codebase)
func detectMinification(content string) bool {
	// Count lines and check average line length
	lines := 0
	for _, c := range content {
		if c == '\n' {
			lines++
		}
	}
	if lines == 0 {
		lines = 1
	}
	avgLength := len(content) / lines
	// If average line is very long and few lines, it's likely minified
	return avgLength > 200 && lines < 5
}
