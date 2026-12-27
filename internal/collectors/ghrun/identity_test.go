package ghrun

import (
	"strings"
	"testing"
)

func TestNewIdentity(t *testing.T) {
	long := strings.Repeat("a", 100)
	label := strings.Repeat("a", 63)
	longHost := strings.Join([]string{label, label, label, label[:61]}, ".") // 253 bytes

	t.Run("should_keep_the_parts_when_all_are_valid", func(t *testing.T) {
		for _, parts := range [][3]string{
			{"github.com", "example-owner", "example-repo"},
			{"github.example.com", "Example_Owner", ".github"},
			{"github", "a", "_"},
			{"example.ghe.com", "0", "a.b-c_d"},
			{"1.example-host.com", "example-", "a..b"},
			{longHost, long, long},
		} {
			got, err := NewIdentity(parts[0], parts[1], parts[2])
			if err != nil || got.Host() != parts[0] || got.Owner() != parts[1] || got.Name() != parts[2] {
				t.Errorf("NewIdentity(%q) = %+v, %v", parts, got, err)
			}
		}
	})
	t.Run("should_lower_the_case_of_the_host_alone_when_parts_have_capitals", func(t *testing.T) {
		got, err := NewIdentity("GitHub.COM", "Example-Owner", "Example-Repo")
		if err != nil || got.Host() != "github.com" || got.Owner() != "Example-Owner" || got.Name() != "Example-Repo" {
			t.Errorf("identity = %+v, %v", got, err)
		}
	})
	t.Run("should_refuse_an_identity_when_a_part_is_not_valid", func(t *testing.T) {
		// Not valid in any part.
		bad := []string{"", "-a", "--repo=x", "a/b", "a b", " a", "a ", "a\n", "a\tb", "a\x00", "a:b", "a@b", "a\\b", "a%2fb",
			"{owner}", "é", "\u212a", "a\u202eb", ".", "..", "$a", "a;b", "a=b", "a?b", "a#b"}
		badHosts := append([]string{"a-", "a.-b", "a-.b", "a..b", ".a", "a.", "a_b", "github.com:443", "user@github.com",
			"a." + label + "a", longHost + "a"}, bad...)
		badNames := append([]string{long + "a"}, bad...)
		check := func(part, value string, parts [3]string) {
			got, err := NewIdentity(parts[0], parts[1], parts[2])
			if err == nil || got != (Identity{}) {
				t.Errorf("%s %q: identity = %+v, %v; want an error alone", part, value, got, err)
				return
			}
			if !strings.Contains(err.Error(), part) || len(value) > 3 && strings.Contains(err.Error(), value) {
				t.Errorf("%s %q: error = %q, want one that names the part and not the value", part, value, err)
			}
		}
		for _, value := range badHosts {
			check("host", value, [3]string{value, "example-owner", "example-repo"})
		}
		for _, value := range badNames {
			check("owner", value, [3]string{"github.com", value, "example-repo"})
			check("name", value, [3]string{"github.com", "example-owner", value})
		}
	})
}
