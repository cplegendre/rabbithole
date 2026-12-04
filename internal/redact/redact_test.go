// SPDX-FileCopyrightText: 2026 The Rabbit Hole Authors
// SPDX-License-Identifier: Apache-2.0

package redact

import "testing"

func TestURL(t *testing.T) {
	tests := []struct{ in, want string }{
		{"https://user:pass@example.com/rss", "https://example.com/rss"},
		{"https://user@example.com/rss", "https://example.com/rss"},
		{"https://example.com/rss", "https://example.com/rss"},
		{"https://example.com/rss?token=secret", "https://example.com/rss?token=secret"},
		{"", ""},
		{"::not a url::", ""},
		{"https://user:p%40ss@example.com/rss", "https://example.com/rss"},
	}
	for _, tt := range tests {
		if got := URL(tt.in); got != tt.want {
			t.Errorf("URL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestString(t *testing.T) {
	tests := []struct{ in, want string }{
		{`Get "https://user:pass@example.com/rss": dial error`, `Get "https://example.com/rss": dial error`},
		{`no url here`, `no url here`},
		{`https://user@example.com/rss`, `https://example.com/rss`},
		{`multiple https://a:b@x.test/ and https://c@d@y.test/`, `multiple https://x.test/ and https://y.test/`},
		{``, ``},
	}
	for _, tt := range tests {
		if got := String(tt.in); got != tt.want {
			t.Errorf("String(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
