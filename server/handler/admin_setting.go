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
	if err := middleware.BindJSON(c, &req); err != nil {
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

// PublicAppearance returns only appearance-related settings for all authenticated users.
func (h *AdminSettingHandler) PublicAppearance(c *gin.Context) {
	allSettings := database.Store.Settings.ListSettings()
	appearanceKeys := map[string]bool{
		"background_image": true,
		"primary_color":    true,
		"custom_css":       true,
	}
	var result []settingItem
	for _, s := range allSettings {
		if appearanceKeys[s.Key] {
			result = append(result, settingItem{Key: s.Key, Value: s.Value})
		}
	}
	middleware.RespondSuccess(c, result)
}
