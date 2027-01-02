package automation

import (
	"testing"
	"time"

	"github.com/gigabytegrove/monita/model"
	"github.com/gigabytegrove/monita/test/testdb"
)

type recordingNotifier struct{ messages []*model.MessageExternal }

func (n *recordingNotifier) Notify(_ uint, message *model.MessageExternal) {
	n.messages = append(n.messages, message)
}

func TestDeferredNotificationKeepsImageAttachment(t *testing.T) {
	db := testdb.NewDBWithDefaultUser(t)
	defer db.Close()

	message := &model.Message{ApplicationID: 1, Title: "Front door", Message: "Person", Date: time.Now()}
	if err := db.CreateMessage(message); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateMessageAttachment(&model.MessageAttachment{
		MessageID: message.ID, Filename: "front-door.jpg", ContentType: "image/jpeg", Size: 4, StorageName: "stored",
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.QueueDeferredNotification(1, message.ID); err != nil {
		t.Fatal(err)
	}

	notifier := &recordingNotifier{}
	(&Engine{db: db.GormDatabase, notifier: notifier}).runDeferred(time.Now())

	if len(notifier.messages) != 1 {
		t.Fatalf("expected one deferred notification, got %d", len(notifier.messages))
	}
	attachments := notifier.messages[0].Collaboration.Attachments
	if len(attachments) != 1 || attachments[0].ContentType != "image/jpeg" {
		t.Fatalf("deferred notification lost its image: %#v", attachments)
	}
}
