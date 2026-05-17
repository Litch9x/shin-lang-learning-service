package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shin-lang/learning-service/internal/middleware"
	"github.com/shin-lang/learning-service/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Vocabulary{}))
	return db
}

func newRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	bundle, err := middleware.NewBundle("../../i18n")
	require.NoError(t, err)

	h := NewVocabulary(db)
	r := gin.New()
	r.Use(middleware.I18n(bundle))
	r.GET("/vocabulary", h.List)
	r.GET("/vocabulary/:id", h.Get)
	r.POST("/vocabulary", h.Create)
	r.PUT("/vocabulary/:id", h.Update)
	r.DELETE("/vocabulary/:id", h.Delete)
	return r, db
}

func doJSON(r *gin.Engine, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestVocabulary_CRUD(t *testing.T) {
	r, _ := newRouter(t)

	create := map[string]any{
		"language":   "ja",
		"word":       "猫",
		"reading":    "neko",
		"category":   "animal",
		"meaning_vi": "con mèo",
		"meaning_en": "cat",
		"meaning_ja": "猫",
		"meaning_zh": "猫",
		"example":    "猫が好きです。",
	}

	w := doJSON(r, "POST", "/vocabulary", create, nil)
	require.Equal(t, http.StatusCreated, w.Code)

	var createdResp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &createdResp))
	item := createdResp["item"].(map[string]any)
	id := item["id"].(string)
	assert.NotEmpty(t, id)

	w = doJSON(r, "GET", "/vocabulary?learn=ja", nil, map[string]string{"Accept-Language": "vi"})
	require.Equal(t, http.StatusOK, w.Code)
	var listResp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &listResp))
	assert.EqualValues(t, 1, listResp["total"])
	first := listResp["items"].([]any)[0].(map[string]any)
	assert.Equal(t, "con mèo", first["meaning"])

	w = doJSON(r, "GET", "/vocabulary?learn=ja", nil, map[string]string{"Accept-Language": "en"})
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &listResp))
	first = listResp["items"].([]any)[0].(map[string]any)
	assert.Equal(t, "cat", first["meaning"])

	update := create
	update["meaning_vi"] = "mèo nhà"
	w = doJSON(r, "PUT", "/vocabulary/"+id, update, nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doJSON(r, "GET", "/vocabulary/"+id, nil, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var one map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &one))
	assert.Equal(t, "mèo nhà", one["meaning"])

	w = doJSON(r, "DELETE", "/vocabulary/"+id, nil, nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doJSON(r, "GET", "/vocabulary/"+id, nil, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestVocabulary_Create_InvalidLanguage(t *testing.T) {
	r, _ := newRouter(t)
	w := doJSON(r, "POST", "/vocabulary", map[string]any{
		"language": "fr",
		"word":     "bonjour",
	}, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestVocabulary_Get_InvalidUUID(t *testing.T) {
	r, _ := newRouter(t)
	w := doJSON(r, "GET", "/vocabulary/not-a-uuid", nil, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
