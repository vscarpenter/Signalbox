package store

import (
	"net/url"
	"testing"
)

func TestCheckDSN(t *testing.T) {
	t.Run("should_name_the_database_when_a_dsn_for_the_check_is_built", func(t *testing.T) {
		const path = "/home/a ?#%41'b/signalbox.db"
		wantDSN(t, "check", checkDSN(path), path, url.Values{"mode": {"ro"}, "_pragma": {"busy_timeout(5000)"}})
		wantDSN(t, "undo", undoDSN(path), path, url.Values{"mode": {"rw"}, "_pragma": {"busy_timeout(5000)"}})
	})
}
