package stmt

import "testing"

func TestParseFunctionWithoutFrom(t *testing.T) {
	for _, tc := range []struct{ sql, name, alias string }{
		{"SELECT FOUND_ROWS() as count", "FOUND_ROWS()", "count"},
		{"select NOW();", "NOW()", ""},
		{"SELECT\n  LAST_INSERT_ID( ) AS id ;", "LAST_INSERT_ID( )", "id"},
	} {
		s, ok := Parse(tc.sql).(*Select)
		if !ok || s == nil {
			t.Errorf("could not parse %q", tc.sql)
			continue
		}
		fields, tables := FieldsOf(s), TablesOf(s)
		if names := fields.Names(); len(names) != 1 || names[0] != tc.name || fields.AliasByIndex(0) != tc.alias {
			t.Errorf("%q: got fields %v, alias %q", tc.sql, names, fields.AliasByIndex(0))
		}
		if len(tables.Names()) != 0 {
			t.Errorf("%q: unexpected tables %v", tc.sql, tables.Names())
		}
	}
}

func TestParseFunctionWithFrom(t *testing.T) {
	s := Parse("SELECT COUNT(*) AS total FROM orders").(*Select)
	tables := TablesOf(s)
	if names := tables.Names(); len(names) != 1 || names[0] != "orders" {
		t.Errorf("unexpected tables %v", names)
	}
}

func TestRejectIncompleteFunctionSelect(t *testing.T) {
	for _, sql := range []string{"SELECT FOUND_ROWS(", "SELECT FOUND_ROWS() AS", "SELECT FOUND_ROWS() FROM"} {
		if Parse(sql) != nil {
			t.Errorf("unexpectedly parsed %q", sql)
		}
	}
}
