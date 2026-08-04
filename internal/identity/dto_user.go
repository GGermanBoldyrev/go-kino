package identity

import "github.com/GGermanBoldyrev/go-kino/internal/domain"

type userResponse struct {
	ID            string `json:"id"              example:"0192f0c4-8f3a-7b2e-9c1a-2b3c4d5e6f70"`
	Email         string `json:"email,omitempty" example:"user@example.com"`
	Phone         string `json:"phone,omitempty" example:"+79161234567"`
	IsVerified    bool   `json:"is_verified"     example:"true"`
	DataPolicy    bool   `json:"data_policy"     example:"true"`
	Notifications bool   `json:"notifications"   example:"false"`
}

func toUserResponse(u *domain.User) userResponse {
	return userResponse{
		ID:            u.ID,
		Email:         u.Email,
		Phone:         u.Phone,
		IsVerified:    u.IsVerified(),
		DataPolicy:    u.DataPolicyAcceptedAt != nil,
		Notifications: u.NotificationsOptInAt != nil,
	}
}
