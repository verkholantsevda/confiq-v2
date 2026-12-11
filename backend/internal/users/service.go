package users

import (
	"confiq/internal/audit"
	"confiq/internal/config"
	"confiq/internal/groups"
	"confiq/internal/logger"
	"confiq/internal/password"
	"confiq/internal/totp"
	"errors"
	"log/slog"
)

type Service struct {
	repo              *Repository
	groupRepo         *groups.Repository
	audit             *audit.Service
	otpUser           bool
	otpAdmin          bool
	passwordMinLength int
}

func NewService(repo *Repository, groupRepo *groups.Repository, cfg *config.Config, auditService *audit.Service) *Service {
	return &Service{
		repo:              repo,
		groupRepo:         groupRepo,
		audit:             auditService,
		otpUser:           cfg.OTPUserEnabled,
		otpAdmin:          cfg.OTPAdminEnabled,
		passwordMinLength: cfg.PasswordMinLength,
	}
}

func (s *Service) CreateUser(actorID uint, req CreateUserRequest) (*User, error) {

	existing, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return nil, errors.New("user already exists")
	}

	if req.GroupID == nil {
		defaultGroup, err := s.groupRepo.GetByName(groups.DefaultGroupName)
		if err != nil {
			return nil, err
		}
		if defaultGroup == nil {
			return nil, ErrDefaultGroupNotFound
		}
		req.GroupID = &defaultGroup.ID
	} else {
		selectedGroup, err := s.groupRepo.GetByID(*req.GroupID)
		if err != nil {
			return nil, err
		}
		if selectedGroup == nil {
			return nil, groups.ErrGroupNotFound
		}
	}

	hash, err := password.HashPassword(req.Password, s.passwordMinLength)
	if err != nil {
		return nil, err
	}

	user := &User{
		Username:     req.Username,
		PasswordHash: hash,
		ConfigLimit:  req.ConfigLimit,
		GroupID:      req.GroupID,
		IsAdmin:      req.IsAdmin,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	logger.UserCreated(user.ID, user.Username)

	if err := s.audit.Log(
		&actorID,
		"user.created",
		"user",
		&user.ID,
		"Создан пользователь "+user.Username,
	); err != nil {
		slog.Error("failed to write audit log", "error", err)
	}

	return user, nil
}

func (s *Service) GetByID(id uint) (*User, error) {
	return s.repo.GetByID(id)
}

func (s *Service) GetMe(id uint) (*UserResponse, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, nil
	}

	count, err := s.repo.CountConfigurationsByUserID(user.ID)
	if err != nil {
		return nil, err
	}

	response := ToResponse(*user)
	response.Configurations = int(count)
	response.TOTPAvailable = s.CanUseTOTP(user)

	return &response, nil
}

func (s *Service) GetByUsername(username string) (*User, error) {
	return s.repo.GetByUsername(username)
}

func (s *Service) List() ([]User, error) {
	return s.repo.List()
}

func (s *Service) ListWithConfigurations() ([]UserResponse, error) {
	users, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	result := make([]UserResponse, 0, len(users))

	for _, user := range users {
		count, err := s.repo.CountConfigurationsByUserID(user.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, UserResponse{
			ID:             user.ID,
			Username:       user.Username,
			ConfigLimit:    user.ConfigLimit,
			GroupID:        user.GroupID,
			IsAdmin:        user.IsAdmin,
			CreatedAt:      user.CreatedAt.Format("2006-01-02 15:04:05"),
			Configurations: int(count),
		})
	}

	return result, nil
}

func (s *Service) Delete(actorID uint, id uint) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	logger.UserDeleted(user.ID, user.Username)
	if err := s.audit.Log(
		&actorID,
		"user.deleted",
		"user",
		&user.ID,
		"Удален пользователь "+user.Username,
	); err != nil {
		slog.Error("failed to write audit log", "error", err)
	}

	return nil
}

func (s *Service) UpdateUser(actorID uint, id uint, req UpdateUserRequest) (*User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	if req.Username != "" && req.Username != user.Username {
		existing, err := s.repo.GetByUsername(req.Username)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != user.ID {
			return nil, errors.New("user already exists")
		}
		user.Username = req.Username
	}

	revokeTokens := false

	if req.Password != "" {
		hash, err := password.HashPassword(req.Password, s.passwordMinLength)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hash
		revokeTokens = true
	}

	if req.ConfigLimit != nil {
		user.ConfigLimit = *req.ConfigLimit
	}

	if req.GroupID != nil && (user.GroupID == nil || *user.GroupID != *req.GroupID) {
		revokeTokens = true
	}
	if req.GroupID != nil {
		user.GroupID = req.GroupID
	}

	if req.IsAdmin != nil && user.IsAdmin != *req.IsAdmin {
		revokeTokens = true
	}
	if req.IsAdmin != nil {
		user.IsAdmin = *req.IsAdmin
	}

	if revokeTokens {
		user.TokenVersion++
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}
	logger.UserUpdated(user.ID, user.Username)

	if err := s.audit.Log(
		&actorID,
		"user.updated",
		"user",
		&user.ID,
		"Изменен пользователь "+user.Username,
	); err != nil {
		slog.Error("failed to write audit log", "error", err)
	}

	return user, nil
}

func (s *Service) EnsureAdmin(username, plainPassword string) error {
	if username == "" || plainPassword == "" {
		return nil
	}

	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return err
	}

	if user != nil {
		return nil
	}

	passwordHash, err := password.HashPassword(plainPassword, s.passwordMinLength)
	if err != nil {
		return err
	}

	return s.repo.Create(&User{
		Username:     username,
		PasswordHash: passwordHash,
		IsAdmin:      true,
		ConfigLimit:  1000,
	})
}

func (s *Service) ChangePassword(actorID uint, id uint, currentPassword, newPassword string) error {

	user, err := s.repo.GetByID(id)

	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}
	ok := password.CheckPassword(currentPassword, user.PasswordHash)
	if !ok {

		return errors.New("invalid current password")

	}

	hash, err := password.HashPassword(newPassword, s.passwordMinLength)

	if err != nil {
		return err
	}
	user.PasswordHash = hash
	user.TokenVersion++
	err = s.repo.Update(user)
	if err != nil {
		return err
	}

	logger.PasswordChanged(user.ID, user.Username)

	if err := s.audit.Log(
		&actorID,
		"user.password_changed",
		"user",
		&user.ID,
		"Изменен пароль пользователя "+user.Username,
	); err != nil {
		slog.Error("failed to write audit log", "error", err)
	}

	return nil

}

// Logout revokes every session of the user by bumping token_version.
func (s *Service) Logout(id uint) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("user not found")
	}

	user.TokenVersion++

	if err := s.repo.Update(user); err != nil {
		return err
	}

	if err := s.audit.Log(
		&id,
		"auth.logout",
		"user",
		&id,
		"Выполнен выход пользователя "+user.Username,
	); err != nil {
		slog.Error("failed to write audit log", "error", err)
	}

	return nil
}

func (s *Service) CanUseTOTP(user *User) bool {
	if user.IsAdmin {
		return s.otpAdmin
	}

	return s.otpUser
}

func (s *Service) CreateTOTP(id uint) (string, error) {

	user, err := s.repo.GetByID(id)
	if err != nil {
		return "", err
	}

	if user == nil {
		return "", errors.New("user not found")
	}

	if !s.CanUseTOTP(user) {
		if user.IsAdmin {
			return "", ErrTOTPDisabledForAdmin
		}
		return "", ErrTOTPDisabledForUser
	}

	if user.TotpEnabled {
		return "", errors.New("totp already enabled")
	}

	secret, err := totp.GenerateSecret()
	if err != nil {
		return "", err
	}

	user.TotpSecret = secret

	if err := s.repo.Update(user); err != nil {
		return "", err
	}

	s.logTOTP(id, "totp.setup", "Создан секрет TOTP")

	return secret, nil
}

// ConfirmTOTP enables TOTP after the user proves they can generate codes.
// It bumps token_version so other sessions cannot keep using a session that
// existed before the security setting changed; the caller must re-issue the
// current session token.
func (s *Service) ConfirmTOTP(id uint, code string) (*User, error) {

	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	if user.TotpSecret == "" {
		return nil, errors.New("totp not initialized")
	}

	if !totp.Validate(user.TotpSecret, code) {
		return nil, errors.New("invalid totp code")
	}

	user.TotpEnabled = true
	user.TokenVersion++

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	s.logTOTP(id, "totp.enabled", "Включена двухфакторная аутентификация")

	return user, nil
}

// DisableTOTP removes TOTP and revokes all other sessions, mirroring
// ConfirmTOTP. The route is additionally guarded by step-up.
func (s *Service) DisableTOTP(id uint) (*User, error) {

	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	user.TotpSecret = ""
	user.TotpEnabled = false
	user.TokenVersion++

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	s.logTOTP(id, "totp.disabled", "Отключена двухфакторная аутентификация")

	return user, nil
}

func (s *Service) logTOTP(id uint, action, message string) {
	if s.audit == nil {
		return
	}

	if err := s.audit.Log(&id, action, "user", &id, message); err != nil {
		slog.Error("failed to write totp audit log", "error", err)
	}
}

type TOTPStatus struct {
	Enabled   bool `json:"enabled"`
	Available bool `json:"available"`
}

func (s *Service) GetTOTPStatus(id uint) (*TOTPStatus, error) {

	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return &TOTPStatus{
		Enabled:   user.TotpEnabled,
		Available: s.CanUseTOTP(user),
	}, nil
}
