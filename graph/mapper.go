package graph

import (
	"github.com/Nihil-Yet/auth_service/graph/model"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
)

func currentUser(user *appdom.User) *model.CurrentUser {
	return &model.CurrentUser{
		ID: user.ID.String(), Name: user.Name, Email: user.Email, Role: string(user.Role),
	}
}
