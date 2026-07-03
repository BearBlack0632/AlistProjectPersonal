package handler

import (
	"bytes"
	"io"
	"net/http"

	"alist-gateway/middleware"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type AdminFileHandler struct {
	alistClient *service.AlistClient
}

func NewAdminFileHandler(alistClient *service.AlistClient) *AdminFileHandler {
	return &AdminFileHandler{alistClient: alistClient}
}

func (h *AdminFileHandler) Upload(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	resp, err := h.alistClient.ProxyRequest("PUT", "/api/fs/put", bytes.NewReader(body))
	if err != nil { middleware.RespondError(c, http.StatusInternalServerError, "failed to upload file"); return }
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", data)
}

func (h *AdminFileHandler) Delete(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	resp, err := h.alistClient.ProxyRequest("POST", "/api/fs/remove", bytes.NewReader(body))
	if err != nil { middleware.RespondError(c, http.StatusInternalServerError, "failed to delete files"); return }
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", data)
}
