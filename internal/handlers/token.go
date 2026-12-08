package handlers

import (
	"net/http"

	"github.com/go-oauth2/oauth2/v4/server"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/sirupsen/logrus"
)

func TokenHandler(oauthServer *server.Server, logger *logrus.Entry) fiber.Handler {
	return adaptor.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := oauthServer.HandleTokenRequest(w, r); err != nil {
			logger.WithError(err).Error("send OAuth token response failed")
		}
	}))
}
