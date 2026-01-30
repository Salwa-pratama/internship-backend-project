package stats

type PackageStatsResponse struct {
    TotalPackages   int `json:"total_packages"`
    ActivePackages  int `json:"active_packages"`
    TotalSoldCount  int `json:"total_sold_count"`
}