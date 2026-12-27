package sqlserver

import (
	"testing"

	"github.com/eqto/dbm/stmt"
)

func TestSelectStatementFromClause(t *testing.T) {
	for _, query := range []string{"SELECT GETDATE() AS today", "SELECT COUNT(*) AS total FROM orders"} {
		s, ok := stmt.Parse(query).(*stmt.Select)
		if !ok {
			t.Fatalf("could not parse %q", query)
		}
		if got := selectStatement(s); got != query {
			t.Errorf("got %q, want %q", got, query)
		}
	}
}
