package ghrun

import (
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
			t.Errorf("%s names gh, or makes a proc.Tool of a text: call a method of internal/collectors/ghrun instead", site)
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
