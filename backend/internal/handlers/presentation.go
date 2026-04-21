package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"slidesAi/internal/models"
	"slidesAi/internal/repositories"
)

var presentationRepo = repositories.NewPresentationRepository()

// SavePresentation 保存演示文稿
// @Summary 保存HTML演示文稿
// @Description 保存用户上传的HTML代码
// @Tags presentation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.SavePresentationRequest true "演示文稿信息"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.Response
// @Failure 401 {object} models.Response
// @Router /api/presentation [post]
func SavePresentation(c *gin.Context) {
	var req models.SavePresentationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error(400, "Invalid request: "+err.Error()))
		return
	}

	userID, err := getUserIDFromToken(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.Error(401, "Unauthorized"))
		return
	}

	p := &models.Presentation{
		UserID:   userID,
		Title:    req.Title,
		HtmlCode: req.HtmlCode,
	}

	result, err := presentationRepo.Create(c.Request.Context(), p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error(500, "Failed to save: "+err.Error()))
		return
	}

	p.ID = result.InsertedID.(bson.ObjectID)

	c.JSON(http.StatusOK, models.Success(p))
}

// GetPresentations 获取用户的演示文稿列表
// @Summary 获取演示文稿列表
// @Description 获取当前用户的所有演示文稿
// @Tags presentation
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.Response
// @Failure 401 {object} models.Response
// @Router /api/presentation [get]
func GetPresentations(c *gin.Context) {
	userID, err := getUserIDFromToken(c)
	if err != nil || userID == bson.NilObjectID {
		c.JSON(http.StatusUnauthorized, models.Error(401, "Unauthorized"))
		return
	}

	list, err := presentationRepo.FindByUserID(c.Request.Context(), userID.Hex())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error(500, "Failed to query: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success(list))
}

// GetPresentation 获取单个演示文稿
// @Summary 获取演示文稿
// @Description 根据ID获取演示文稿
// @Tags presentation
// @Produce json
// @Security BearerAuth
// @Param id path string true "演示文稿ID"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.Response
// @Router /api/presentation/{id} [get]
func GetPresentation(c *gin.Context) {
	id := c.Param("id")

	p, err := presentationRepo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.Error(404, "Not found"))
		return
	}

	c.JSON(http.StatusOK, models.Success(p))
}

// DeletePresentation 删除演示文稿
// @Summary 删除演示文稿
// @Description 根据ID删除演示文稿
// @Tags presentation
// @Produce json
// @Security BearerAuth
// @Param id path string true "演示文稿ID"
// @Success 200 {object} models.Response
// @Failure 400 {object} models.Response
// @Router /api/presentation/{id} [delete]
func DeletePresentation(c *gin.Context) {
	id := c.Param("id")

	err := presentationRepo.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error(500, "Failed to delete: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success(nil))
}

// getUserIDFromToken 从JWT token中获取用户ID
func getUserIDFromToken(c *gin.Context) (bson.ObjectID, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return bson.NilObjectID, nil
	}

	tokenString := authHeader[7:] // 去掉 "Bearer "

	token, _, err := jwt.NewParser().ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return bson.NilObjectID, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return bson.NilObjectID, nil
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return bson.NilObjectID, nil
	}

	return bson.ObjectIDFromHex(userIDStr)
}
