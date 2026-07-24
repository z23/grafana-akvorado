package plugin

import (
	"encoding/json"
	"testing"
)

func TestQueryModelAcceptsStringAndNumericOptions(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		limit      int
		truncateV4 int
		truncateV6 int
	}{
		{
			name:       "strings",
			query:      `{"limit":"5","truncatev4":"24","truncatev6":"64"}`,
			limit:      5,
			truncateV4: 24,
			truncateV6: 64,
		},
		{
			name:       "numbers from legacy dashboards",
			query:      `{"limit":5,"truncatev4":24,"truncatev6":64}`,
			limit:      5,
			truncateV4: 24,
			truncateV6: 64,
		},
		{
			name:       "missing values use defaults",
			query:      `{}`,
			limit:      10,
			truncateV4: 32,
			truncateV6: 128,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var query queryModel
			if err := json.Unmarshal([]byte(tt.query), &query); err != nil {
				t.Fatalf("unmarshal query: %v", err)
			}
			if got := parseIntDefault(query.Limit, 10); got != tt.limit {
				t.Errorf("limit = %d, want %d", got, tt.limit)
			}
			if got := parseIntDefault(query.TruncateV4, 32); got != tt.truncateV4 {
				t.Errorf("truncatev4 = %d, want %d", got, tt.truncateV4)
			}
			if got := parseIntDefault(query.TruncateV6, 128); got != tt.truncateV6 {
				t.Errorf("truncatev6 = %d, want %d", got, tt.truncateV6)
			}
		})
	}
}

func TestQueryModelRejectsNonNumericOptions(t *testing.T) {
	var query queryModel
	if err := json.Unmarshal([]byte(`{"limit":true}`), &query); err == nil {
		t.Fatal("expected boolean limit to be rejected")
	}
}
