package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"slidesAi/internal/models"
	"slidesAi/internal/services"
)

var authService = services.NewAuthService()

// @Summary 用户登录
// @Description 通过用户名和密码登录，返回 JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "登录信息"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.Response
// @Failure 401 {object} models.Response
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error(400, "Invalid request"))
		return
	}

	token, user, err := authService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		switch err {
		case services.ErrUserNotFound, services.ErrInvalidPassword:
			c.JSON(http.StatusUnauthorized, models.Error(401, "Invalid username or password"))
		default:
			c.JSON(http.StatusInternalServerError, models.Error(500, "Login failed"))
		}
		return
	}

	c.JSON(http.StatusOK, models.Success(gin.H{
		"token": token,
		"user":  user,
	}))
}

// @Summary 用户注册
// @Description 注册新用户，自动加密密码并返回 JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "注册信息"
// @Success 201 {object} models.Response
// @Failure 400 {object} models.Response
// @Failure 409 {object} models.Response
// @Router /auth/register [post]
func Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error(400, err.Error()))
		return
	}

	token, user, err := authService.Register(c.Request.Context(), req.Username, req.Password, req.Email)
	if err != nil {
		switch err {
		case services.ErrUserExists:
			c.JSON(http.StatusConflict, models.Error(409, "Username already exists"))
		default:
			c.JSON(http.StatusInternalServerError, models.Error(500, "Register failed"))
		}
		return
	}

	c.JSON(http.StatusCreated, models.Success(gin.H{
		"token": token,
		"user":  user,
	}))
}
