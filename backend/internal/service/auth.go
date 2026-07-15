package service

import (
	"errors"
	"fmt"
	"time"

	"queuesystem/backend/internal/config"
	"queuesystem/backend/internal/model"
	"queuesystem/backend/internal/pkg/jwtutil"
	"queuesystem/backend/internal/wx"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	db     *gorm.DB
	cfg    *config.Config
	config *ConfigService
}

func NewAuthService(db *gorm.DB, cfg *config.Config, configSvc *ConfigService) *AuthService {
	return &AuthService{db: db, cfg: cfg, config: configSvc}
}

func (s *AuthService) WxLogin(code string) (string, *model.User, error) {
	sess, err := wx.Code2Session(s.cfg, code)
	if err != nil {
		return "", nil, err
	}
	var user model.User
	err = s.db.Where("open_id = ?", sess.OpenID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		role := model.RoleDriver
		if s.cfg.DevMode && code == "dev_worker" {
			role = model.RoleWorker
		}
		user = model.User{
			OpenID: sess.OpenID,
			Role:   role,
			Status: model.UserStatusActive,
		}
		if err := s.db.Create(&user).Error; err != nil {
			return "", nil, err
		}
		wallet := model.Wallet{UserID: user.ID, Balance: 0}
		if err := s.db.Create(&wallet).Error; err != nil {
			return "", nil, err
		}
	} else if err != nil {
		return "", nil, err
	}
	if user.Status == model.UserStatusDisabled {
		return "", nil, errors.New("账号已禁用")
	}
	token, err := jwtutil.Sign(s.cfg.JWTSecret, jwtutil.Claims{
		UserID: user.ID,
		Role:   string(user.Role),
		Phone:  user.Phone,
		Scope:  jwtutil.ScopeMP,
	}, 7*24*time.Hour)
	if err != nil {
		return "", nil, err
	}
	return token, &user, nil
}

func (s *AuthService) BindPhone(userID uint, phone, name string) (*model.User, error) {
	if phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	var existing model.User
	if err := s.db.Where("phone = ? AND id <> ?", phone, userID).First(&existing).Error; err == nil {
		return nil, errors.New("手机号已被绑定")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	user.Phone = phone
	if name != "" {
		user.Name = name
	}
	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) AdminLogin(username, password string) (string, *model.AdminUser, error) {
	var admin model.AdminUser
	if err := s.db.Where("username = ?", username).First(&admin).Error; err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return "", nil, errors.New("用户名或密码错误")
	}
	role := admin.Role
	if role == "" {
		role = model.AdminRoleAdmin
	}
	token, err := jwtutil.Sign(s.cfg.JWTSecret, jwtutil.Claims{
		UserID:   admin.ID,
		Role:     role,
		Username: admin.Username,
		Scope:    jwtutil.ScopeAdmin,
	}, 24*time.Hour)
	if err != nil {
		return "", nil, err
	}
	return token, &admin, nil
}

func (s *AuthService) ScreenLogin(passcode string) (string, error) {
	stored, err := s.config.Get(model.ConfigScreenPasscode)
	if err != nil || stored == "" {
		return "", errors.New("大屏口令未配置")
	}
	if passcode != stored {
		return "", errors.New("口令错误")
	}
	return jwtutil.Sign(s.cfg.JWTSecret, jwtutil.Claims{
		Scope: jwtutil.ScopeScreen,
		Role:  "screen",
	}, 30*24*time.Hour)
}

func (s *AuthService) GetUser(userID uint) (*model.User, error) {
	var user model.User
	if err := s.db.Preload("Wallet").Preload("Vehicles").First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) CreateWorker(phone, name string) (*model.User, error) {
	var existing model.User
	if err := s.db.Where("phone = ?", phone).First(&existing).Error; err == nil {
		existing.Role = model.RoleWorker
		existing.Name = name
		existing.Status = model.UserStatusActive
		if err := s.db.Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	user := model.User{
		OpenID: fmt.Sprintf("worker_%s_%d", phone, time.Now().UnixNano()),
		Phone:  phone,
		Name:   name,
		Role:   model.RoleWorker,
		Status: model.UserStatusActive,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}
	_ = s.db.Create(&model.Wallet{UserID: user.ID})
	return &user, nil
}

func (s *AuthService) ListUsers(role string, page, size int) ([]model.User, int64, error) {
	q := s.db.Model(&model.User{}).Preload("Wallet")
	if role != "" {
		q = q.Where("role = ?", role)
	}
	var total int64
	q.Count(&total)
	var users []model.User
	err := q.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&users).Error
	return users, total, err
}

// VerifyAdminPassword 校验管理员密码（敏感操作二次验证）
func (s *AuthService) VerifyAdminPassword(adminID uint, password string) error {
	var admin model.AdminUser
	if err := s.db.First(&admin, adminID).Error; err != nil {
		return errors.New("管理员不存在")
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return errors.New("管理员密码错误")
	}
	return nil
}

// AdminCreateUser 后台新建用户
func (s *AuthService) AdminCreateUser(phone, name string, role model.UserRole) (*model.User, error) {
	if phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	var existing model.User
	if err := s.db.Where("phone = ?", phone).First(&existing).Error; err == nil {
		return nil, errors.New("手机号已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if role == "" {
		role = model.RoleDriver
	}
	user := model.User{
		OpenID: fmt.Sprintf("manual_%s_%d", phone, time.Now().UnixNano()),
		Phone:  phone,
		Name:   name,
		Role:   role,
		Status: model.UserStatusActive,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}
	_ = s.db.Create(&model.Wallet{UserID: user.ID})
	return &user, nil
}

// AdminUpdateUser 后台修改用户信息
func (s *AuthService) AdminUpdateUser(userID uint, phone, name, role, status string) error {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}
	updates := map[string]interface{}{}
	if phone != "" && phone != user.Phone {
		var existing model.User
		if err := s.db.Where("phone = ? AND id <> ?", phone, userID).First(&existing).Error; err == nil {
			return errors.New("手机号已被其他用户使用")
		}
		updates["phone"] = phone
	}
	if name != "" {
		updates["name"] = name
	}
	if role != "" {
		updates["role"] = role
	}
	if status != "" {
		updates["status"] = status
	}
	if len(updates) == 0 {
		return errors.New("无有效更新字段")
	}
	return s.db.Model(&user).Updates(updates).Error
}

// AdminDeleteUser 后台删除用户（软删除）
func (s *AuthService) AdminDeleteUser(userID uint) error {
	var cnt int64
	s.db.Model(&model.Order{}).Where("user_id = ? AND status IN ?", userID,
		[]model.OrderStatus{model.OrderQueued, model.OrderNoshow, model.OrderArrived, model.OrderLoading}).Count(&cnt)
	if cnt > 0 {
		return errors.New("该用户有进行中的订单，无法删除")
	}
	return s.db.Delete(&model.User{}, userID).Error
}

// ListAdmins 管理员账号列表
func (s *AuthService) ListAdmins() ([]model.AdminUser, error) {
	var admins []model.AdminUser
	err := s.db.Order("id asc").Find(&admins).Error
	return admins, err
}

// CreateAdmin 新建普通管理员账号（仅超级管理员可调用，权限在 handler 层校验）
func (s *AuthService) CreateAdmin(username, password, name string) (*model.AdminUser, error) {
	if username == "" || password == "" {
		return nil, errors.New("用户名和密码不能为空")
	}
	var existing model.AdminUser
	if err := s.db.Where("username = ?", username).First(&existing).Error; err == nil {
		return nil, errors.New("用户名已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	admin := model.AdminUser{
		Username:     username,
		PasswordHash: string(hash),
		Name:         name,
		Role:         model.AdminRoleAdmin,
	}
	if err := s.db.Create(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

// DeleteAdmin 删除管理员账号（不允许删除超级管理员）
func (s *AuthService) DeleteAdmin(adminID uint) error {
	var admin model.AdminUser
	if err := s.db.First(&admin, adminID).Error; err != nil {
		return errors.New("管理员不存在")
	}
	if admin.Role == model.AdminRoleSuper {
		return errors.New("超级管理员不可删除")
	}
	return s.db.Delete(&admin).Error
}

// ResetAdminPassword 重置管理员密码
func (s *AuthService) ResetAdminPassword(adminID uint, password string) error {
	if password == "" {
		return errors.New("密码不能为空")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.Model(&model.AdminUser{}).Where("id = ?", adminID).Update("password_hash", string(hash)).Error
}

func (s *AuthService) SetUserRole(userID uint, role model.UserRole) error {
	return s.db.Model(&model.User{}).Where("id = ?", userID).Update("role", role).Error
}

func (s *AuthService) SetUserStatus(userID uint, status model.UserStatus) error {
	return s.db.Model(&model.User{}).Where("id = ?", userID).Update("status", status).Error
}
