package engine

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShouldSkipVulnerabilityLine(t *testing.T) {
	queryIgnoreLines := map[string][]int{
		"query-a": {4, 5, 6},
	}

	tests := []struct {
		name             string
		queryIgnoreLines map[string][]int
		queryID          string
		line             int
		want             bool
	}{
		{
			name:             "line ignored for query",
			queryIgnoreLines: queryIgnoreLines,
			queryID:          "query-a",
			line:             5,
			want:             true,
		},
		{
			name:             "line not ignored for query",
			queryIgnoreLines: queryIgnoreLines,
			queryID:          "query-a",
			line:             7,
			want:             false,
		},
		{
			name:             "query id is case-insensitive",
			queryIgnoreLines: queryIgnoreLines,
			queryID:          "QUERY-A",
			line:             5,
			want:             true,
		},
		{
			name:             "different query is not ignored",
			queryIgnoreLines: queryIgnoreLines,
			queryID:          "query-b",
			line:             5,
			want:             false,
		},
		{
			name:             "empty ignore map",
			queryIgnoreLines: nil,
			queryID:          "query-a",
			line:             5,
			want:             false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShouldSkipVulnerabilityLine(tt.queryIgnoreLines, tt.queryID, tt.line)
			require.Equal(t, tt.want, got)
		})
	}
}
