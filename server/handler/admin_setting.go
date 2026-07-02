package handler

import (
	"net/http"

	"alist-gateway/database"
	"alist-gateway/middleware"

	"github.com/gin-gonic/gin"
)

type AdminSettingHandler struct{}

func NewAdminSettingHandler() *AdminSettingHandler { return &AdminSettingHandler{} }

type updateSettingsRequest struct {
	Settings []settingItem `json:"settings" binding:"required"`
}

type settingItem struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value"`
}

func (h *AdminSettingHandler) List(c *gin.Context) {
	settings := database.Store.Settings.ListSettings()
	middleware.RespondSuccess(c, settings)
}

func (h *AdminSettingHandler) Update(c *gin.Context) {
	var req updateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	for _, item := range req.Settings {
		if err := database.Store.Settings.SetByKey(item.Key, item.Value); err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, "failed to update settings")
			return
		}
	}

	settings := database.Store.Settings.ListSettings()
	middleware.RespondSuccess(c, settings)
}
