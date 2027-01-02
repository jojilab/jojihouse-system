package handler

import (
	"jojihouse-system/internal/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	service *service.UserPortalService
}

func NewRoleHandler(service *service.UserPortalService) *RoleHandler {
	return &RoleHandler{service: service}
}

// @Summary ロール一覧を取得
// @Tags ロール管理
// @Produce json
// @Success 200 {object} object{roles=[]response.Role}
// @Failure 400 {object} response.Error "ロール一覧の取得に失敗"
// @Router /roles [get]
func (h *RoleHandler) GetAllRoles(c *gin.Context) {
	res, err := h.service.GetAllRoles()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"title":  "Failed to get roles",
			"detail": "ロール一覧の取得に失敗しました。",
		})
		log.Print(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"roles": res})
}
