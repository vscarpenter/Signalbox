package gitparse

import (
	"strings"
	"testing"
)

// hexDigits holds each digit that an object id may contain, once.
const hexDigits = "0123456789abcdef"

func TestValidObjectID(t *testing.T) {
	t.Run("should_accept_object_id_when_it_has_40_or_64_lower_case_hex_digits", func(t *testing.T) {
		sha256 := strings.Repeat(hexDigits, 4)
		// All zeros is the id that git prints as the HEAD of a branch that
		// has no commit yet.
		for _, id := range []string{sha256[:40], sha256, strings.Repeat("0", 40)} {
			if !ValidObjectID(id) {
				t.Errorf("ValidObjectID(%q) = false, want true", id)
			}
		}
	})

	t.Run("should_reject_object_id_when_length_or_alphabet_is_wrong", func(t *testing.T) {
		wrong := []string{""}
		for _, length := range []int{39, 41, 63, 65} {
			wrong = append(wrong, strings.Repeat("a", length))
		}
		// Each of these has a valid length and one byte that is not a digit
		// of an id, in the last place or in the first. The first four bytes
		// are the neighbours of 0, 9, a and f in ASCII.
		for _, other := range []string{"/", ":", "`", "g", "A", "F", " ", "\n", "\x00", "\xe9"} {
			wrong = append(wrong, strings.Repeat("a", 39)+other, other+strings.Repeat("a", 63))
		}
		for _, id := range wrong {
			if ValidObjectID(id) {
				t.Errorf("ValidObjectID(%q) = true, want false", id)
			}
		}
	})
}
