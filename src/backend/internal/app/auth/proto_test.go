package auth

import (
	"testing"

	modelauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
)

func TestRoleMappings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		modelRole modelauth.UserRole
		protoRole pbshared.UserRole
	}{
		{
			name:      "unspecified",
			modelRole: modelauth.UserRoleUnspecified,
			protoRole: pbshared.UserRole_USER_ROLE_UNSPECIFIED,
		},
		{
			name:      "user",
			modelRole: modelauth.UserRoleUser,
			protoRole: pbshared.UserRole_USER_ROLE_USER,
		},
		{
			name:      "admin",
			modelRole: modelauth.UserRoleAdmin,
			protoRole: pbshared.UserRole_USER_ROLE_ADMIN,
		},
		{
			name:      "viewer",
			modelRole: modelauth.UserRoleViewer,
			protoRole: pbshared.UserRole_USER_ROLE_VIEWER,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.protoRole, toProtoRole(tt.modelRole))
			if tt.modelRole == modelauth.UserRoleUnspecified {
				assert.Equal(t, modelauth.UserRoleUser, toUserRole(tt.protoRole))
				return
			}
			assert.Equal(t, tt.modelRole, toUserRole(tt.protoRole))
		})
	}

	assert.Equal(t, pbshared.UserRole_USER_ROLE_UNSPECIFIED, toProtoRole(modelauth.UserRole(999)))
	assert.Equal(t, modelauth.UserRoleUser, toUserRole(pbshared.UserRole(999)))
}

func TestUserMapping(t *testing.T) {
	t.Parallel()

	modelUser := modelauth.User{
		Username:          "analyst@example.com",
		Provider:          modelauth.ProviderGoogle,
		GoogleEmail:       "analyst@example.com",
		Regions:           region.Regions{region.Almaty, region.Astana},
		Name:              "Analyst",
		Roles:             modelauth.UserRoles{modelauth.UserRoleViewer},
		TelegramConnected: true,
	}
	protoUser := toProtoUser(modelUser)

	assert.Equal(t, &pb.User{
		Username:    "analyst@example.com",
		Provider:    modelauth.ProviderGoogle,
		GoogleEmail: "analyst@example.com",
		Regions: []pbshared.Region{
			pbshared.Region_REGION_ALMATY,
			pbshared.Region_REGION_ASTANA,
		},
		Name:              "Analyst",
		Roles:             []pbshared.UserRole{pbshared.UserRole_USER_ROLE_VIEWER},
		TelegramConnected: true,
	}, protoUser)

	modelUser.ID = 0
	modelUser.GoogleSub = ""
	assert.Equal(t, &modelUser, toUser(protoUser))
	assert.Nil(t, toUser(nil))
}

func TestRegionMappings(t *testing.T) {
	t.Parallel()

	modelRegions := region.Regions{region.Astana, region.Almaty, region.Ulytau}
	protoRegions := toProtoRegions(modelRegions)

	assert.Equal(t, []pbshared.Region{
		pbshared.Region_REGION_ASTANA,
		pbshared.Region_REGION_ALMATY,
		pbshared.Region_REGION_ULYTAU,
	}, protoRegions)
	assert.Equal(t, modelRegions, toRegions(protoRegions))
}
