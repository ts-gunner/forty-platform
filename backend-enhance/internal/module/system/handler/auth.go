package handler

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/ts-gunner/forty-platform/internal/module/system/model"
	"github.com/ts-gunner/forty-platform/internal/module/system/service"
	commonMl "github.com/ts-gunner/forty-platform/internal/pkg/model"
	"net/http"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: svc}
}

func (h *AuthHandler) AdminLogin(c *gin.Context) {
	var req model.PwdLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonMl.Fail(http.StatusBadRequest, "参数校验异常", c)
		return
	}
	if vo, err := h.authSvc.AdminLogin(req.Username, req.Password); err != nil {
		commonMl.Fail(http.StatusBadRequest, fmt.Sprintf("登录失败: %s", err.Error()), c)
	} else {
		commonMl.Data[model.UserLoginVo](*vo, c)
	}
}
