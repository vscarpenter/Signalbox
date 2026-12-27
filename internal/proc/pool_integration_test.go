//go:build integration

package proc

import "testing"

func TestPoolRunsPrograms(t *testing.T) {
	t.Run("should_run_the_program_when_the_pool_has_a_place", func(t *testing.T) {
		pools := NewPools(DefaultLimits())
		for name, pool := range map[string]Pool{
			"passes": pools.GitPass, "requests": pools.GitRequest, "github": pools.GitHub,
		} {
			result, err := pool.Run(t.Context(), helperSpec(t, "write", "stdout", "5"))
			if err != nil || string(result.Stdout) != "01234" {
				t.Errorf("%s: stdout = %q, error %v; want 5 bytes", name, result.Stdout, err)
			}
		}
	})
}
