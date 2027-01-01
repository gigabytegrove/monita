package database

import (
	"errors"

	"github.com/gigabytegrove/monita/model"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func (d *GormDatabase) StoreChannelToken(
	id uint,
	expectedToken string,
	encrypted string,
) error {
	result := d.DB.Session(
		&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)},
	).Model(&model.Application{}).
		Where("id = ? AND token = ?", id, expectedToken).
		Update("token_encrypted", encrypted)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("channel token changed")
	}
	return nil
}

func (d *GormDatabase) RotateChannelToken(
	id uint,
	expectedToken string,
	publicToken string,
	encrypted string,
) error {
	result := d.DB.Session(
		&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)},
	).Model(&model.Application{}).
		Where("id = ? AND token = ?", id, expectedToken).
		Updates(map[string]interface{}{
			"token":           publicToken,
			"token_encrypted": encrypted,
			"last_used":       nil,
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("channel token changed")
	}
	return nil
}
