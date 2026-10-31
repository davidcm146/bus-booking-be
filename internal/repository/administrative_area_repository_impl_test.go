package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdministrativeAreaRepository_SearchRoots(t *testing.T) {
	db := newTestDB(t)
	repo := NewAdministrativeAreaRepository(db)
	ctx := context.Background()

	t.Run("returns only areas without a parent", func(t *testing.T) {
		areas, err := repo.SearchRoots(ctx, AdministrativeAreaSearchFilter{Limit: 100})
		require.NoError(t, err)
		require.NotEmpty(t, areas, "administrative_areas seed missing — run the areas seed first")
		for _, a := range areas {
			require.Nil(t, a.ParentID)
			require.False(t, a.Deleted)
		}
	})

	tests := []struct {
		name     string
		search   string
		wantName string
	}{
		{"matches vietnamese name case-insensitively", "hồ chí", "Hồ Chí Minh"},
		{"matches english name", "HO CHI MINH", "Hồ Chí Minh"},
		{"wards are excluded", "ba đình", ""},
		{"wildcards are literal", "%", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			areas, err := repo.SearchRoots(ctx, AdministrativeAreaSearchFilter{Search: tt.search, Limit: 10})
			require.NoError(t, err)
			if tt.wantName == "" {
				require.Empty(t, areas)
				return
			}
			require.Len(t, areas, 1)
			require.Equal(t, tt.wantName, areas[0].Name.Data["vi"])
		})
	}

	t.Run("limit and offset are applied", func(t *testing.T) {
		all, err := repo.SearchRoots(ctx, AdministrativeAreaSearchFilter{Limit: 3})
		require.NoError(t, err)
		require.Len(t, all, 3)

		page, err := repo.SearchRoots(ctx, AdministrativeAreaSearchFilter{Limit: 2, Offset: 1})
		require.NoError(t, err)
		require.Equal(t, all[1:], page)
	})
}
