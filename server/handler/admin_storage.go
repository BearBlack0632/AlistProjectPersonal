package handler

import (
	"bytes"
	"io"
	"net/http"
	"strconv"

	"alist-gateway/middleware"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type AdminStorageHandler struct {
	alistClient *service.AlistClient
}

func NewAdminStorageHandler(alistClient *service.AlistClient) *AdminStorageHandler {
	return &AdminStorageHandler{alistClient: alistClient}
}

func (h *AdminStorageHandler) List(c *gin.Context) {
	resp, err := h.alistClient.ProxyRequest("GET", "/api/admin/storage/list", nil)
	if err != nil { middleware.RespondError(c, http.StatusInternalServerError, err.Error()); return }
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", data)
}

func (h *AdminStorageHandler) Create(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	resp, err := h.alistClient.ProxyRequest("POST", "/api/admin/storage/create", bytes.NewReader(body))
	if err != nil { middleware.RespondError(c, http.StatusInternalServerError, err.Error()); return }
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", data)
}

func (h *AdminStorageHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil { middleware.RespondError(c, http.StatusBadRequest, "invalid storage id"); return }

	body, _ := io.ReadAll(c.Request.Body)
	path := "/api/admin/storage/update?id=" + strconv.FormatUint(id, 10)
	resp, err := h.alistClient.ProxyRequest("POST", path, bytes.NewReader(body))
	if err != nil { middleware.RespondError(c, http.StatusInternalServerError, err.Error()); return }
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", data)
}

func (h *AdminStorageHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil { middleware.RespondError(c, http.StatusBadRequest, "invalid storage id"); return }

	path := "/api/admin/storage/delete?id=" + strconv.FormatUint(id, 10)
	resp, err := h.alistClient.ProxyRequest("POST", path, nil)
	if err != nil { middleware.RespondError(c, http.StatusInternalServerError, err.Error()); return }
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", data)
}
