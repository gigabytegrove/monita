package ui

import (
	"net/http/httptest"
	"testing"

	"github.com/gigabytegrove/monita/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestFreshUIHeadersPreventStaleFrontend(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())

	setFreshUIHeaders(ctx)

	assert.Equal(t, "no-store, no-cache, must-revalidate, max-age=0", ctx.Writer.Header().Get("Cache-Control"))
	assert.Equal(t, "no-cache", ctx.Writer.Header().Get("Pragma"))
	assert.Equal(t, "0", ctx.Writer.Header().Get("Expires"))
}

func TestServiceWorkerIsServedFresh(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	Register(engine, model.VersionInfo{}, false, true, false, "", false, false, "")

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest("GET", "/sw.js", nil))

	assert.Equal(t, 200, recorder.Code)
	assert.Contains(t, recorder.Header().Get("Content-Type"), "text/javascript")
	assert.Contains(t, recorder.Header().Get("Cache-Control"), "no-store")
	assert.Contains(t, recorder.Body.String(), "addEventListener('fetch'")
}
