package repository

import (
	"context"

	"github.com/aivo/gateway/internal/database"
)

type OrgStats struct {
	TotalVolumeIDR    float64
	TotalTransactions int64
	AivoRevenueIDR    float64
}

type PlatformFinancials struct {
	TotalGTVIDR           float64
	NetRevenueIDR         float64
	SuccessRatePercentage float64
	ActiveOrganizations   float64
}

type StatsRepo struct {
	db *database.DB
}

func NewStatsRepo(db *database.DB) *StatsRepo {
	return &StatsRepo{db: db}
}

func (r *StatsRepo) GetOrgStats(ctx context.Context, orgID string) (*OrgStats, error) {
	const q = `
		SELECT
			COALESCE(SUM(gross_amount_idr::numeric), 0),
			COUNT(*),
			COALESCE(SUM(aivo_fee_idr::numeric), 0)
		FROM global_topups WHERE organization_id = $1`
	var s OrgStats
	err := r.db.Pool.QueryRow(ctx, q, orgID).Scan(&s.TotalVolumeIDR, &s.TotalTransactions, &s.AivoRevenueIDR)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StatsRepo) GetPlatformFinancials(ctx context.Context) (*PlatformFinancials, error) {
	const q = `
		SELECT
			COALESCE(SUM(gross_amount_idr::numeric), 0),
			COALESCE(SUM(aivo_fee_idr::numeric), 0),
			CASE WHEN COUNT(*) = 0 THEN 0
				ELSE 100.0 * COUNT(*) FILTER (WHERE status IN ('PAID','ON_CHAIN_EMITTED')) / COUNT(*)
			END,
			COUNT(DISTINCT organization_id)::float
		FROM global_topups`
	var f PlatformFinancials
	err := r.db.Pool.QueryRow(ctx, q).Scan(
		&f.TotalGTVIDR, &f.NetRevenueIDR, &f.SuccessRatePercentage, &f.ActiveOrganizations,
	)
	if err != nil {
		return nil, err
	}
	return &f, nil
}
