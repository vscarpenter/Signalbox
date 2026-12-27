package gitparse

// The length of an object id in hexadecimal digits, for each of the two hash
// functions that git supports.
const (
	sha1HexLength   = 40
	sha256HexLength = 64
)

// ValidObjectID reports whether s is a full object id as git prints one: 40
// or 64 hexadecimal digits, with a to f in lower case. An abbreviated id is
// not valid. Neither is one in upper case, although git reads it: ids are
// compared as strings, and two spellings of one id would not match.
//
// The id of all zeros is valid. Git prints it as the HEAD of a worktree in
// which it finds no commit: the branch has none yet, or HEAD cannot be read.
func ValidObjectID(s string) bool {
	if len(s) != sha1HexLength && len(s) != sha256HexLength {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
