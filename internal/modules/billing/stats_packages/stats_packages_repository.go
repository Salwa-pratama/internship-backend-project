package stats_packages

import "gorm.io/gorm"

type StatsRepository interface {
	CountAll() (int64, error)
	CountActive() (int64, error)
	SumSoldCount() (int64, error)
}

type statsRepository struct {
	db *gorm.DB
}

func NewStatsRepository(db *gorm.DB) StatsRepository {
	return &statsRepository{
		db: db,
	}
}

func (r *statsRepository) CountAll() (int64, error) {
	var count int64
	err := r.db.Table("packages").Count(&count).Error
	return count, err
}

func (r *statsRepository) CountActive() (int64, error) {
	var count int64
	err := r.db.Table("packages").
		Where("status = ?", "ACTIVE").
		Count(&count).Error
	return count, err
}

func (r *statsRepository) SumSoldCount() (int64, error) {
	var total int64
	err := r.db.Table("packages").
		Select("COALESCE(SUM(sold_count), 0)").
		Scan(&total).Error
	return total, err
}
