package handler

import (
	"bytes"
	"encoding/json"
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

// sensitiveAdditionKeys are masked when returning storage data to the frontend.
var sensitiveAdditionKeys = map[string]bool{
	"refresh_token": true,
	"access_token":  true,
	"client_secret": true,
	"password":      true,
	"secret_key":    true,
	"api_key":       true,
	"token":         true,
}

func (h *AdminStorageHandler) List(c *gin.Context) {
	resp, err := h.alistClient.ProxyRequest("GET", "/api/admin/storage/list", nil)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to list storages")
		return
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	sanitized := sanitizeStorageResponse(data)
	c.Data(resp.StatusCode, "application/json", sanitized)
}

func (h *AdminStorageHandler) Create(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	resp, err := h.alistClient.ProxyRequest("POST", "/api/admin/storage/create", bytes.NewReader(body))
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to create storage")
		return
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	sanitized := sanitizeStorageResponse(data)
	c.Data(resp.StatusCode, "application/json", sanitized)
}

func (h *AdminStorageHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid storage id")
		return
	}

	body, _ := io.ReadAll(c.Request.Body)
	path := "/api/admin/storage/update?id=" + strconv.FormatUint(id, 10)
	resp, err := h.alistClient.ProxyRequest("POST", path, bytes.NewReader(body))
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update storage")
		return
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	sanitized := sanitizeStorageResponse(data)
	c.Data(resp.StatusCode, "application/json", sanitized)
}

func (h *AdminStorageHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "invalid storage id")
		return
	}

	path := "/api/admin/storage/delete?id=" + strconv.FormatUint(id, 10)
	resp, err := h.alistClient.ProxyRequest("POST", path, nil)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to delete storage")
		return
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, "application/json", data)
}

// sanitizeStorageResponse masks sensitive fields in Alist storage API responses.
// Alist responses have the structure: {"code":0,"data":[...storage items...]}
// Each storage item may have an "addition" field containing a JSON string with credentials.
func sanitizeStorageResponse(data []byte) []byte {
	var resp struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return data // return original if parsing fails
	}

	// Try to parse data as array (list endpoint)
	var items []map[string]interface{}
	if err := json.Unmarshal(resp.Data, &items); err == nil {
		for i := range items {
			maskSensitiveFields(items[i])
		}
		sanitized, err := json.Marshal(items)
		if err != nil {
			return data
		}
		resp.Data = sanitized
	} else {
		// Try as single object (create/update endpoint)
		var item map[string]interface{}
		if err := json.Unmarshal(resp.Data, &item); err == nil {
			maskSensitiveFields(item)
			sanitized, err := json.Marshal(item)
			if err != nil {
				return data
			}
			resp.Data = sanitized
		}
	}

	result, err := json.Marshal(resp)
	if err != nil {
		return data
	}
	return result
}

// maskSensitiveFields replaces sensitive values in the "addition" JSON string
// of a storage item with "****".
func maskSensitiveFields(item map[string]interface{}) {
	addition, ok := item["addition"].(string)
	if !ok || addition == "" {
		return
	}

	var additionMap map[string]interface{}
	if err := json.Unmarshal([]byte(addition), &additionMap); err != nil {
		return
	}

	masked := false
	for key := range additionMap {
		if sensitiveAdditionKeys[key] {
			additionMap[key] = "****"
			masked = true
		}
	}

	if masked {
		newAddition, err := json.Marshal(additionMap)
		if err == nil {
			item["addition"] = string(newAddition)
		}
	}
}
