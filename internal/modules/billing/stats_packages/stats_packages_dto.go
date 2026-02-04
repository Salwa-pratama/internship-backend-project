package stats_packages


type PackageStatisticsResponse struct {
	TotalPackages  int64 `json:"total_packages"`
	ActivePackages int64 `json:"active_packages"`
	TotalSoldCount int64 `json:"total_sold_count"`
}
