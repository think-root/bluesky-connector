package client

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestSplitTextIntoParts(t *testing.T) {
	client := &BlueSkyClient{}

	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "Short text",
			input:    "Hello, world!",
			expected: 1,
		},
		{
			name:     "Exactly max length",
			input:    string(make([]byte, MaxPostLength)),
			expected: 1,
		},
		{
			name:     "Slightly over max length",
			input:    string(make([]byte, MaxPostLength+10)),
			expected: 2,
		},
		{
			name:     "Long text with spaces",
			input:    "This is a very long text that should be split into multiple parts because it exceeds the maximum post length limit. " + string(make([]byte, MaxPostLength-threadCounterReserve)),
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parts := client.splitTextIntoParts(tt.input)
			assert.Equal(t, tt.expected, len(parts))
			
			// Verify all parts are within limits
			for i, part := range parts {
				assert.LessOrEqual(t, len(part), MaxPostLength, "Part %d exceeds max length", i)
			}
			
			// Verify all parts combined equal original (minus whitespace)
			combined := ""
			for _, part := range parts {
				combined += part + " "
			}
			// This is a basic check - in real implementation we'd need more sophisticated comparison
			assert.Contains(t, combined, tt.input[:min(50, len(tt.input))])
		})
	}
}

func TestMinMax(t *testing.T) {
	assert.Equal(t, 5, min(5, 10))
	assert.Equal(t, 5, min(10, 5))
	assert.Equal(t, 10, max(5, 10))
	assert.Equal(t, 10, max(10, 5))
}

func TestSplitCountsCharactersNotBytes(t *testing.T) {
	text := strings.TrimSpace(strings.Repeat("слово ", 49)) // 293 characters, 538 bytes
	assert.Equal(t, []string{text}, (&BlueSkyClient{}).splitTextIntoParts(text))
}

func TestThreadPostsFitTheLimitAndKeepTheText(t *testing.T) {
	for name, word := range map[string]string{"english": "word ", "ukrainian": "слово ", "emoji": "🎉🎉 ", "no spaces": "ї"} {
		t.Run(name, func(t *testing.T) {
			for n := MaxPostLength - 5; n <= 3500; n++ {
				text := strings.TrimSpace(string([]rune(strings.Repeat(word, n))[:n]))
				parts := (&BlueSkyClient{}).splitTextIntoParts(text)
				for i, part := range parts {
					post := part
					if len(parts) > 1 {
						post = fmt.Sprintf("🧵 %d/%d %s", i, len(parts)-1, part)
					}
					if l := utf8.RuneCountInString(post); l > 300 || part == "" || !utf8.ValidString(part) {
						t.Fatalf("text of %d characters: post %d has %d characters", n, i, l)
					}
				}
				if strings.Join(strings.Fields(strings.Join(parts, "")), "") != strings.Join(strings.Fields(text), "") {
					t.Fatalf("text of %d characters: the parts do not add up to the text", n)
				}
			}
		})
	}
}
