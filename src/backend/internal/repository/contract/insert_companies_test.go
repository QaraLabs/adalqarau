package contract

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/require"
)

func TestUniqueCompaniesByPID(t *testing.T) {
	tests := []struct {
		name string
		give []company.Company
		want []company.Company
	}{
		{
			name: "deduplicates and sorts by pid",
			give: []company.Company{
				{PID: 30, NameRu: "third"},
				{PID: 10, NameRu: "first-old"},
				{PID: 20, NameRu: "second"},
				{PID: 10, NameRu: "first-new"},
			},
			want: []company.Company{
				{PID: 10, NameRu: "first-new"},
				{PID: 20, NameRu: "second"},
				{PID: 30, NameRu: "third"},
			},
		},
		{
			name: "empty",
			give: nil,
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, uniqueCompaniesByPID(tt.give))
		})
	}
}
