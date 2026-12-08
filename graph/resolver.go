package graph

import (
	"github.com/Nihil-Yet/auth_service/internal/service"
	"github.com/sirupsen/logrus"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	Users *service.UserService
	Apps  *service.AppService
	Log   *logrus.Entry
}
