package api

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/gigabytegrove/monita/model"
	"github.com/gigabytegrove/monita/test"
	"github.com/gigabytegrove/monita/test/testdb"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDownloadAttachmentServesPrivateOriginalImage(t *testing.T) {
	db := testdb.NewDBWithDefaultUser(t)
	defer db.Close()
	dir := t.TempDir()
	content := []byte("\xff\xd8\xff\xe0camera-frame")

	app := &model.Application{UserID: 1, Name: "Cameras", Token: "Acameras"}
	require.NoError(t, db.CreateApplication(app))
	message := &model.Message{ApplicationID: app.ID, Message: "Person"}
	require.NoError(t, db.CreateMessage(message))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "stored"), content, 0o600))
	attachment := &model.MessageAttachment{
		MessageID: message.ID, Filename: "front-door.jpg", ContentType: "image/jpeg",
		Size: int64(len(content)), StorageName: "stored",
	}
	require.NoError(t, db.CreateMessageAttachment(attachment))

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest("GET", "/message/1/attachment/1", nil)
	test.WithUser(ctx, 1)
	ctx.Params = gin.Params{
		{Key: "id", Value: strconv.FormatUint(uint64(message.ID), 10)},
		{Key: "attachmentId", Value: strconv.FormatUint(uint64(attachment.ID), 10)},
	}
	(&CollaborationAPI{DB: db, AttachmentDir: dir}).DownloadAttachment(ctx)

	require.Equal(t, 200, recorder.Code)
	require.Equal(t, content, recorder.Body.Bytes())
	require.Equal(t, "image/jpeg", recorder.Header().Get("Content-Type"))
	require.Equal(t, "private, no-cache", recorder.Header().Get("Cache-Control"))
	require.Equal(t, "nosniff", recorder.Header().Get("X-Content-Type-Options"))
}
