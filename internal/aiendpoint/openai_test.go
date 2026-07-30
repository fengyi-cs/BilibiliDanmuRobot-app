package aiendpoint

import "testing"

func TestNormalizeOpenAIBaseURL(t *testing.T) {
	tests := map[string]string{
		"https://example.com":                                                "https://example.com/v1",
		"https://example.com/":                                               "https://example.com/v1",
		"https://example.com/v1/":                                            "https://example.com/v1",
		"https://example.com/api/v1":                                         "https://example.com/api/v1",
		"https://example.com/v1/models":                                      "https://example.com/v1",
		"https://example.com/v1/chat/completions":                            "https://example.com/v1",
		"https://example.com/v1/responses/models":                            "https://example.com/v1",
		"https://example.com/v1/messages":                                    "https://example.com/v1",
		"https://example.com/v1beta/models/gemini-2.5-flash:generateContent": "https://example.com/v1beta",
	}
	for input, want := range tests {
		got, err := NormalizeOpenAIBaseURL(input)
		if err != nil {
			t.Fatalf("NormalizeOpenAIBaseURL(%q): %v", input, err)
		}
		if got != want {
			t.Errorf("NormalizeOpenAIBaseURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeOpenAIBaseURLRejectsInvalidURL(t *testing.T) {
	for _, input := range []string{"", "example.com", "ftp://example.com"} {
		if _, err := NormalizeOpenAIBaseURL(input); err == nil {
			t.Errorf("NormalizeOpenAIBaseURL(%q) unexpectedly succeeded", input)
		}
	}
}
