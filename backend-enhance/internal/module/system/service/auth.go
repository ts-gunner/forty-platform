package service

import (
	"fmt"
	"github.com/casbin/casbin/v3"
	"github.com/ts-gunner/forty-platform/internal/module/system/model"
	"github.com/ts-gunner/forty-platform/internal/pkg"
	"github.com/ts-gunner/forty-platform/internal/pkg/constants"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"strconv"
)

type AuthService struct {
	db       *gorm.DB
	logger   *zap.Logger
	enforcer *casbin.SyncedEnforcer
}

func NewAuthService(db *gorm.DB, logger *zap.Logger, enforcer *casbin.SyncedEnforcer) *AuthService {
	return &AuthService{
		db:       db,
		logger:   logger,
		enforcer: enforcer,
	}
}

func (a *AuthService) AdminLogin(username string, password string) (*model.UserLoginVo, error) {
	user, err := a.getUserByAccount(username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	if pkg.EncryptBySM3(password) != user.Password {
		return nil, fmt.Errorf("密码错误")
	}
	if user.Status == 0 {
		return nil, fmt.Errorf("账号已停用")
	}
	ok, err := a.enforcer.HasGroupingPolicy(strconv.FormatInt(user.UserId, 10), constants.RoleAdmin)
	if err != nil {
		return nil, fmt.Errorf("权限校验异常: %v", err)
	}
	if !ok {
		return nil, fmt.Errorf("没有权限登录管理端")
	}
	return nil, nil
}

// *******通用查询******
func (a *AuthService) getUserByAccount(account string) (*model.SysUser, error) {
	var sysUser *model.SysUser
	if err := a.db.Where(map[string]any{
		"account":   account,
		"is_delete": 0,
	}).First(sysUser).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	} else {
		return sysUser, nil
	}

}
