package test

import (
	"gin-root/internal/controller"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestPingController(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	// Registrasi route controller
	router.GET("/ping", controller.Ping)

	// Buat test request
	req, _ := http.NewRequest("GET", "/ping", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertation test
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"message": "pong"}`, w.Body.String())
}
