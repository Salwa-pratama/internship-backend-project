package stats

type StatsService struct {
    Repo *StatsRepository
}

func (s *StatsService) GetPackageStats() (PackageStatsResponse, error) {
    return s.Repo.GetStats()
}