package handlers

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/think-root/bluesky-connector/internal/config"
)

func TestHealthCheckReportsTheVersion(t *testing.T) {
	defer func(v string) { config.Version = v }(config.Version)
	config.Version = "v1.2.3"

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	(&PostHandler{}).HealthCheck(c)

	var body map[string]string
	assert.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.Equal(t, 200, recorder.Code)
	assert.Equal(t, "healthy", body["status"])
	assert.Equal(t, "v1.2.3", body["version"])
}
