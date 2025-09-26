package service

type Service interface {
	AuthService() AuthService
}

type service struct {
	authService *authService
}

func NewService() *service {
	return &service{authService: NewAuthService()}
}

func (s *service) AuthService() *authService {
	return s.authService
}
