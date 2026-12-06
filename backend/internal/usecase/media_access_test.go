package usecase

import (
	"testing"

	"github.com/gmt061/autogis-backend/internal/domain"
)

func TestCanListEntityAssetsEnforcesOwnership(t *testing.T) {
	assets := []*domain.MediaAsset{{CreatedBy: "owner"}}
	tests := []struct {
		name       string
		userID     string
		entityType string
		entityID   string
		assets     []*domain.MediaAsset
		want       bool
	}{
		{"own account", "owner", string(domain.MediaEntityAccount), "owner", nil, true},
		{"other account", "viewer", string(domain.MediaEntityAccount), "owner", nil, false},
		{"own work gallery", "owner", string(domain.MediaEntityWork), "owner", nil, true},
		{"other work gallery", "viewer", string(domain.MediaEntityWork), "owner", nil, false},
		{"own private object", "owner", string(domain.MediaEntityObject), "object-id", assets, true},
		{"mixed private object", "owner", string(domain.MediaEntityObject), "object-id", append(assets, &domain.MediaAsset{CreatedBy: "other"}), false},
		{"other user's story", "viewer", string(domain.MediaEntityStory), "story-id", assets, false},
		{"empty user", "", string(domain.MediaEntityObject), "object-id", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := canListEntityAssets(tt.userID, tt.entityType, tt.entityID, tt.assets); got != tt.want {
				t.Fatalf("canListEntityAssets() = %v, want %v", got, tt.want)
			}
		})
	}
}
