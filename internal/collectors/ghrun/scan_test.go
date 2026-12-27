package ghrun

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vscarpenter/Signalbox/internal/testutil/toolscan"
)

func TestCallSiteScan(t *testing.T) {
	gh := toolscan.Tool{Constant: "GitHubCLI", Program: "gh", Runner: "internal/collectors/ghrun"}
	t.Run("should_fail_when_a_gh_call_site_exists_outside_ghrun", func(t *testing.T) {
		planted := fstest.MapFS{"internal/collectors/poller.go": {Data: []byte(
			"package collectors\n\nimport \"github.com/vscarpenter/Signalbox/internal/proc\"\n\nvar tool = proc.GitHubCLI\n")}}
		sites, err := toolscan.CallSites(planted, gh)
		if err != nil || len(sites) != 1 {
			t.Errorf("call sites = %q, error %v; want the planted one", sites, err)
		}
	})
	t.Run("should_find_no_gh_call_site_when_the_repository_is_scanned", func(t *testing.T) {
		sites, err := toolscan.CallSites(toolscan.Repository(t), gh)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		for _, site := range sites {
			t.Errorf("%s names gh or lets another package name it, see toolscan.CallSites: call a method of internal/collectors/ghrun instead", site)
		}
	})
	t.Run("should_not_find_this_package_when_git_is_scanned", func(t *testing.T) {
		git := toolscan.Tool{Constant: "Git", Program: "git", Runner: "internal/elsewhere"}
		sites, err := toolscan.CallSites(toolscan.Repository(t), git)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		for _, site := range sites {
			if strings.HasPrefix(site, "internal/collectors/ghrun/") {
				t.Errorf("%s is reported, and this package starts no git", site)
			}
		}
	})
	t.Run("should_find_this_package_when_another_one_is_the_runner", func(t *testing.T) {
		elsewhere := gh
		elsewhere.Runner = "internal/elsewhere"
		sites, err := toolscan.CallSites(toolscan.Repository(t), elsewhere)
		if err != nil || len(sites) == 0 {
			t.Errorf("call sites = %q, error %v; want those of this package", sites, err)
		}
	})
}
