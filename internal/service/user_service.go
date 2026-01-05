package service

import (
	"context"
	"errors"
	"log"
	"regexp"
	"unicode/utf8"

	"tmp/internal/model"
	"tmp/internal/repository"

	"github.com/google/uuid"
)

type UserService interface {
	Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error)
	QueryById(ctx context.Context, req *QueryByIdRequest) (*RegisterResponse, error)
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type QueryByIdRequest struct {
	ID string `json:"id" binding:"required"`
}

type RegisterResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Phone    string `json:"phone"`
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) QueryById(ctx context.Context, req *QueryByIdRequest) (*RegisterResponse, error) {
	// 参数校验：ID不能为空
	if req.ID == "" {
		return nil, errors.New("用户ID不能为空")
	}

	// 先从Redis查询
	cachedUser, err := s.userRepo.GetCachedUser(ctx, req.ID)
	if err != nil {
		// Redis查询出错，记录日志但继续从数据库查询
		log.Printf("从Redis查询用户失败: %v", err)
	}
	if cachedUser != nil {
		// Redis中有缓存，直接返回
		return &RegisterResponse{
			ID:       cachedUser.ID,
			Username: cachedUser.Username,
			Phone:    cachedUser.Phone,
		}, nil
	}

	// Redis中没有，从数据库查询
	user, err := s.userRepo.FindByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("用户不存在")
	}

	// 查询到用户后，写入Redis缓存
	if err := s.userRepo.CacheUser(ctx, user); err != nil {
		// 缓存失败不影响查询结果，记录日志即可
		log.Printf("缓存用户到Redis失败: %v", err)
	}

	// 返回查询结果
	return &RegisterResponse{
		ID:       user.ID,
		Username: user.Username,
		Phone:    user.Phone,
	}, nil
}

func (s *userService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// 参数校验
	if err := s.validateRegisterRequest(req); err != nil {
		return nil, err
	}

	// 业务校验：检查手机号是否已存在
	existingUser, err := s.userRepo.FindByPhone(ctx, req.Phone)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("手机号已被注册")
	}

	// 生成唯一用户ID
	userID := uuid.New().String()

	// 创建用户
	user := &model.User{
		ID:       userID,
		Username: req.Username,
		Phone:    req.Phone,
		Password: req.Password, // 实际项目中应该加密
	}

	// 保存到数据库
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// 缓存到Redis
	if err := s.userRepo.CacheUser(ctx, user); err != nil {
		// 缓存失败不影响注册，记录日志即可
		// 实际项目中应该记录日志
	}

	return &RegisterResponse{
		ID:       user.ID,
		Username: user.Username,
		Phone:    user.Phone,
	}, nil
}

func (s *userService) validateRegisterRequest(req *RegisterRequest) error {
	// 用户名校验：非空，长度2-16位
	usernameLen := utf8.RuneCountInString(req.Username)
	if usernameLen == 0 {
		return errors.New("用户名不能为空")
	}
	if usernameLen < 2 || usernameLen > 16 {
		return errors.New("用户名长度必须在2-16位之间")
	}

	// 手机号校验：非空，11位纯数字
	if req.Phone == "" {
		return errors.New("手机号不能为空")
	}
	phoneRegex := regexp.MustCompile(`^\d{11}$`)
	if !phoneRegex.MatchString(req.Phone) {
		return errors.New("手机号必须为11位纯数字")
	}

	// 密码校验：非空，长度6-20位
	passwordLen := utf8.RuneCountInString(req.Password)
	if passwordLen == 0 {
		return errors.New("密码不能为空")
	}
	if passwordLen < 6 || passwordLen > 20 {
		return errors.New("密码长度必须在6-20位之间")
	}

	return nil
}
