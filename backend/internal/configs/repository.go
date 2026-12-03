package configs

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(config *Config) error {
	return r.db.Create(config).Error
}

func (r *Repository) CountByUser(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&Config{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *Repository) CreateIfBelowLimit(config *Config, limit int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&Config{}).Where("user_id = ?", config.UserID).Count(&count).Error; err != nil {
			return err
		}
		if count >= int64(limit) {
			return ErrConfigLimitReached
		}
		return tx.Create(config).Error
	})
}

func (r *Repository) GetByID(id uint) (*Config, error) {
	var config Config

	if err := r.db.
		Preload("User").
		Preload("Endpoint").
		Preload("ConfigType").
		First(&config, id).Error; err != nil {
		return nil, err
	}

	return &config, nil
}

func (r *Repository) List() ([]Config, error) {
	var configs []Config

	if err := r.db.
		Preload("User").
		Preload("Endpoint").
		Preload("ConfigType").
		Order("id").
		Find(&configs).Error; err != nil {
		return nil, err
	}

	return configs, nil
}

func (r *Repository) ListByUser(userID uint) ([]Config, error) {
	var configs []Config

	err := r.db.
		Preload("User").
		Preload("Endpoint").
		Preload("ConfigType").
		Where("user_id = ?", userID).
		Order("id").
		Find(&configs).Error

	return configs, err
}

func (r *Repository) Update(config *Config) error {
	return r.db.Save(config).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Config{}, id).Error
}

func (r *Repository) MoveToEndpoint(configIDs []uint, endpointID uint) error {
	if len(configIDs) == 0 {
		return nil
	}
	return r.db.Model(&Config{}).
		Where("id IN ?", configIDs).
		Update("endpoint_id", endpointID).Error
}
