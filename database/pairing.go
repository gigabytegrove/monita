package database

import (
	"errors"
	"sort"
	"time"

	"github.com/gigabytegrove/monita/model"
	"gorm.io/gorm"
)

const publicURLSetting = "public_url"

// ErrSetupComplete is returned when an administrator already exists.
var ErrSetupComplete = errors.New("setup is already complete")

// CreatePairingCode stores a new code and removes the user's older unused ones.
func (d *GormDatabase) CreatePairingCode(item *model.PairingCode) error {
	return d.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("(user_id = ? AND used_at IS NULL) OR expires_at < ?", item.UserID, time.Now().Add(-24*time.Hour)).
			Delete(&model.PairingCode{}).Error; err != nil {
			return err
		}
		return tx.Create(item).Error
	})
}

// GetPairingCode returns one of the user's codes or nil.
func (d *GormDatabase) GetPairingCode(userID, id uint) (*model.PairingCode, error) {
	item := new(model.PairingCode)
	err := d.DB.Where("id = ? AND user_id = ?", id, userID).First(item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return item, err
}

// DeletePairingCode cancels one of the user's unused codes.
func (d *GormDatabase) DeletePairingCode(userID, id uint) error {
	return d.DB.Where("id = ? AND user_id = ? AND used_at IS NULL", id, userID).Delete(&model.PairingCode{}).Error
}

// RedeemPairingCode consumes a valid code exactly once and creates the client in
// the same transaction. It returns nil when the code is unknown, used or expired.
func (d *GormDatabase) RedeemPairingCode(codeHash string, now time.Time, client *model.Client) (*model.PairingCode, error) {
	var redeemed *model.PairingCode
	err := d.DB.Transaction(func(tx *gorm.DB) error {
		item := new(model.PairingCode)
		err := tx.Where("code_hash = ? AND used_at IS NULL AND expires_at > ?", codeHash, now).First(item).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		claim := tx.Model(&model.PairingCode{}).Where("id = ? AND used_at IS NULL", item.ID).Update("used_at", now)
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected != 1 {
			return nil
		}
		client.UserID = item.UserID
		client.MFAAuthenticated = item.MFAAuthenticated
		if err := tx.Create(client).Error; err != nil {
			return err
		}
		item.UsedAt = &now
		item.ClientID, item.ClientName, item.ClientKind = client.ID, client.Name, client.Kind
		if err := tx.Save(item).Error; err != nil {
			return err
		}
		redeemed = item
		return nil
	})
	return redeemed, err
}

// UpdateClientApp records which app and version uses a client.
func (d *GormDatabase) UpdateClientApp(id uint, kind, version string) error {
	return d.DB.Model(&model.Client{}).Where("id = ?", id).
		Updates(map[string]any{"kind": kind, "app_version": version}).Error
}

// SetupRequired reports whether no administrator exists yet.
func (d *GormDatabase) SetupRequired() (bool, error) {
	var count int64
	err := d.DB.Model(&model.User{}).Where("admin = ?", true).Count(&count).Error
	return count == 0, err
}

// CompleteSetup creates the owner. It fails when an administrator already exists.
func (d *GormDatabase) CompleteSetup(owner *model.User, publicURL string) error {
	return d.DB.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.User{}).Where("admin = ?", true).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrSetupComplete
		}
		owner.Admin = true
		if err := tx.Create(owner).Error; err != nil {
			return err
		}
		if publicURL == "" {
			return nil
		}
		return tx.Save(&model.SystemSetting{Key: publicURLSetting, Value: publicURL}).Error
	})
}

// GetPublicURL returns the address people use to reach this server, if set.
func (d *GormDatabase) GetPublicURL() (string, error) {
	item := new(model.SystemSetting)
	err := d.DB.Where(&model.SystemSetting{Key: publicURLSetting}).First(item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return item.Value, err
}

// SetPublicURL stores the address people use to reach this server.
func (d *GormDatabase) SetPublicURL(value string) error {
	return d.DB.Save(&model.SystemSetting{Key: publicURLSetting, Value: value}).Error
}

// GetUpcoming lists pending escalations, schedules and the digest for one user.
func (d *GormDatabase) GetUpcoming(userID uint, now time.Time) ([]*model.UpcomingItem, error) {
	items := []*model.UpcomingItem{}
	var escalations []struct {
		DueAt       time.Time
		MessageID   uint
		Title       string
		Message     string
		ChannelID   uint
		ChannelName string
		RuleID      uint
	}
	if err := d.DB.Table("escalation_states AS es").
		Select("es.due_at, m.id AS message_id, m.title, m.message, a.id AS channel_id, a.name AS channel_name, es.rule_id").
		Joins("JOIN escalation_rules AS er ON er.id = es.rule_id AND er.enabled = ?", true).
		Joins("JOIN messages AS m ON m.id = es.message_id").
		Joins("JOIN applications AS a ON a.id = m.application_id").
		Joins("JOIN application_memberships AS am ON am.application_id = a.id AND am.user_id = ?", userID).
		Where("es.completed = ?", false).
		Where("NOT EXISTS (SELECT 1 FROM message_acknowledgements ma WHERE ma.message_id = m.id OR (m.root_message_id <> 0 AND ma.message_id = m.root_message_id))").
		Order("es.due_at ASC").Limit(20).Scan(&escalations).Error; err != nil {
		return nil, err
	}
	for _, row := range escalations {
		rule, err := d.GetEscalationRuleByID(row.RuleID)
		if err != nil {
			return nil, err
		}
		title := row.Title
		if title == "" {
			title = row.Message
		}
		items = append(items, &model.UpcomingItem{
			Type: "escalation", At: row.DueAt, Title: title, ChannelID: row.ChannelID,
			ChannelName: row.ChannelName, MessageID: row.MessageID, Target: d.escalationTargetName(rule),
		})
	}

	var schedules []struct {
		NextRunAt   time.Time
		Name        string
		Title       string
		ChannelID   uint
		ChannelName string
	}
	if err := d.DB.Table("scheduled_notifications AS sn").
		Select("sn.next_run_at, sn.name, sn.title, a.id AS channel_id, a.name AS channel_name").
		Joins("JOIN applications AS a ON a.id = sn.application_id").
		Joins("JOIN application_memberships AS am ON am.application_id = a.id AND am.user_id = ?", userID).
		Where("sn.enabled = ? AND sn.next_run_at IS NOT NULL AND sn.next_run_at < ?", true, now.AddDate(0, 0, 7)).
		Order("sn.next_run_at ASC").Limit(10).Scan(&schedules).Error; err != nil {
		return nil, err
	}
	for _, row := range schedules {
		title := row.Name
		if title == "" {
			title = row.Title
		}
		items = append(items, &model.UpcomingItem{
			Type: "schedule", At: row.NextRunAt, Title: title, ChannelID: row.ChannelID, ChannelName: row.ChannelName,
		})
	}

	digest := new(model.DigestPolicy)
	err := d.DB.Where("user_id = ? AND enabled = ? AND next_run_at IS NOT NULL", userID, true).First(digest).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil {
		var count int64
		if err := d.DB.Model(&model.DigestItem{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
			return nil, err
		}
		items = append(items, &model.UpcomingItem{Type: "digest", At: *digest.NextRunAt, Title: "Your digest", Count: count})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].At.Before(items[j].At) })
	return items, nil
}

func (d *GormDatabase) escalationTargetName(rule *model.EscalationRule) string {
	if rule == nil {
		return ""
	}
	id, target := rule.TargetID, any(&model.Application{})
	name := "name"
	switch rule.TargetType {
	case "group":
		target = &model.UserGroup{}
	case "user":
		target, name = &model.User{}, "COALESCE(NULLIF(display_name, ''), name)"
	default:
		if id == 0 {
			id = rule.TargetApplicationID
		}
	}
	var result string
	d.DB.Model(target).Select(name).Where("id = ?", id).Limit(1).Scan(&result)
	return result
}
