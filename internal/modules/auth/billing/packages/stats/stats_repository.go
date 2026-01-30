package stats

import "gorm.io/gorm"

type StatsRepository struct {
    DB *gorm.DB
}

func (r *StatsRepository) GetStats() (PackageStatsResponse, error) {
    var totalPackages int64
    var activePackages int64
    var totalSold int64

    r.DB.Table("packages").Count(&totalPackages)
    r.DB.Table("packages").Where("is_active = ?", true).Count(&activePackages)
    r.DB.Table("packages").Select("SUM(sold_count)").Scan(&totalSold)

    return PackageStatsResponse{
        TotalPackages:  int(totalPackages),
        ActivePackages: int(activePackages),
        TotalSoldCount: int(totalSold),
    }, nil
}