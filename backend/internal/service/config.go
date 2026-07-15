package service

import (
	"errors"
	"strconv"

	"queuesystem/backend/internal/model"

	"gorm.io/gorm"
)

type ConfigService struct {
	db *gorm.DB
}

func NewConfigService(db *gorm.DB) *ConfigService {
	return &ConfigService{db: db}
}

func (s *ConfigService) Get(key string) (string, error) {
	var cfg model.SystemConfig
	if err := s.db.Where("`key` = ?", key).First(&cfg).Error; err != nil {
		return "", err
	}
	return cfg.Value, nil
}

func (s *ConfigService) GetInt(key string, def int) int {
	v, err := s.Get(key)
	if err != nil {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func (s *ConfigService) GetInt64(key string, def int64) int64 {
	v, err := s.Get(key)
	if err != nil {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}

func (s *ConfigService) GetBool(key string, def bool) bool {
	v, err := s.Get(key)
	if err != nil {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

func (s *ConfigService) Set(key, value string) error {
	var cfg model.SystemConfig
	err := s.db.Where("`key` = ?", key).First(&cfg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return s.db.Create(&model.SystemConfig{Key: key, Value: value}).Error
	}
	if err != nil {
		return err
	}
	cfg.Value = value
	return s.db.Save(&cfg).Error
}

func (s *ConfigService) List() ([]model.SystemConfig, error) {
	var list []model.SystemConfig
	err := s.db.Order("`key` asc").Find(&list).Error
	return list, err
}

func (s *ConfigService) Map() (map[string]string, error) {
	list, err := s.List()
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(list))
	for _, c := range list {
		m[c.Key] = c.Value
	}
	return m, nil
}
