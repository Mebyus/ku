package token

import (
	"testing"
)

func TestKeyword(t *testing.T) {
	for k := _keystart + 1; k < _keyend; k += 1 {
		word := ktext[k]
		if word == "" {
			t.Errorf("empty keyword text for token kind (=%d)", k)
			continue
		}

		got, ok := Keyword(word)
		if !ok || got != k {
			t.Errorf("Keyword(\"%s\") = (%d, %v), want (%d, true)", word, got, ok, k)
		}
	}
}
