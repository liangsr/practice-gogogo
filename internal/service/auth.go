package service

import (
	"net/http"
	"slices"
	"smart-eye-v2/internal/config"
	"smart-eye-v2/internal/constants"
	errorcode "smart-eye-v2/internal/errorCode"
	"smart-eye-v2/internal/model"
	"smart-eye-v2/internal/repository"
	"smart-eye-v2/internal/utils"
	"smart-eye-v2/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthService interface {
	Login(username string, password string) (*model.User, error)
}

type authService struct{}

var (
	authLogger *zap.Logger
)

func NewAuthService() *authService {
	authLogger = logger.L("auth")
	return &authService{}
}

func (s *authService) Login(c *gin.Context, username string, password string, platform string, key string) (int, string) {
	authLogger.Info("Login", zap.String("username", username), zap.String("platform", platform), zap.String("key", key))
	var auth *config.Auth = nil
	for _, item := range config.GetConfig().Auth.Auths {
		if item.Key == key {
			auth = &item
		}
	}

	if auth == nil {
		return errorcode.Auth.KeyErr.Error()
	}

	platforms := []string{config.GetConfig().Auth.Platform.MOBILE_APP, config.GetConfig().Auth.Platform.PC_WEB}
	if !slices.Contains(platforms, platform) {
		return errorcode.Auth.PlatformErr.Error()
	}

	decryptedPassword, err := utils.DecryptPassword(password)
	if err != nil {
		return errorcode.Auth.PwdErr.Error()
	}

	user, err := repository.GetUserRepository().GetUserByUsername(username)
	if err != nil || user == nil {
		return errorcode.User.NotFound.Error()
	}

	if err = utils.CheckPassword(decryptedPassword, user.Password); err != nil {
		return errorcode.Auth.PwdErr.Error()
	}

	if user.Status == constants.UserStatusInactive {
		return errorcode.User.Disabled.Error()
	}

	jwtToken, err := utils.JWTGenerate(user.ID, user.Username, platform)
	if err != nil {
		return errorcode.Auth.JwtErr.Error()
	}

	err = repository.GetUserTokenRepository().SaveUserToken(user.ID, platform, jwtToken)
	if err != nil {
		return errorcode.Auth.JwtErr.Error()
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("smart-eye", jwtToken, 60*60*24*7, "/", "", false, true)

	return errorcode.Common.Success.Error()
}
