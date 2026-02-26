package string

import "testing"

func Test_areAnagrams(t *testing.T) {
	tests := []struct {
		name string
		s1   string
		s2   string
		want bool
	}{
		{name: "valid anagram - listen/silent", s1: "listen", s2: "silent", want: true},
		{name: "valid anagram - anagram/nagaram", s1: "anagram", s2: "nagaram", want: true},
		{name: "valid anagram - rat/tar", s1: "rat", s2: "tar", want: true},
		{name: "not anagram - different chars", s1: "hello", s2: "world", want: false},
		{name: "not anagram - different length", s1: "abc", s2: "abcd", want: false},
		{name: "empty strings", s1: "", s2: "", want: true},
		{name: "single char - same", s1: "a", s2: "a", want: true},
		{name: "single char - different", s1: "a", s2: "b", want: false},
		{name: "case sensitive - should fail", s1: "Listen", s2: "silent", want: false},
		{name: "same string", s1: "test", s2: "test", want: true},
		{name: "with repeated chars", s1: "aab", s2: "aba", want: true},
		{name: "different frequency", s1: "aab", s2: "abb", want: false},
		{name: "unicode chars", s1: "café", s2: "éfac", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := areAnagrams(tt.s1, tt.s2); got != tt.want {
				t.Errorf("areAnagrams(%q, %q) = %v, want %v", tt.s1, tt.s2, got, tt.want)
			}
		})
	}
}

