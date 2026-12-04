package payroll

import (
	"context"
	"math"
	"strings"

	"github.com/google/uuid"
)

type PnPSettings struct {
	CompanyCode        string  `json:"company_code"`
	BPJSKesCompanyPct  float64 `json:"bpjs_kes_company_pct"`
	BPJSKesEmployeePct float64 `json:"bpjs_kes_employee_pct"`
	BPJSJHTCompanyPct  float64 `json:"bpjs_jht_company_pct"`
	BPJSJHTEmployeePct float64 `json:"bpjs_jht_employee_pct"`
	BPJSJPCompanyPct   float64 `json:"bpjs_jp_company_pct"`
	BPJSJPEmployeePct  float64 `json:"bpjs_jp_employee_pct"`
	PPh21Method        string  `json:"pph21_method"`
	PPh23ServicePct    float64 `json:"pph23_service_pct"`
	DefaultCostCenter  string  `json:"default_cost_center"`
}

type TaxCalcInput struct {
	GrossMonthly int64  `json:"gross_monthly" binding:"gt=0"`
	PTKPStatus   string `json:"ptkp_status"` // TK/0, TK/1, K/0 -> TER A; TK/2, TK/3, K/1, K/2 -> TER B; K/3 -> TER C
}

type TaxCalcResult struct {
	GrossMonthly   int64   `json:"gross_monthly"`
	PTKPStatus     string  `json:"ptkp_status"`
	TERCategory    string  `json:"ter_category"`
	TERRatePct     float64 `json:"ter_rate_pct"`
	PPh21Monthly   int64   `json:"pph21_monthly"`
	BPJSCompany    int64   `json:"bpjs_company"`
	BPJSEmployee   int64   `json:"bpjs_employee"`
	NetTakeHomePay int64   `json:"net_take_home_pay"`
}

// CalculateIndonesiaPayrollTax computes monthly PPh 21 using PP 58/2023 TER brackets
// and standard Indonesia BPJS Kesehatan & Ketenagakerjaan (JHT + JP) caps.
func CalculateIndonesiaPayrollTax(in TaxCalcInput, cfg PnPSettings) TaxCalcResult {
	ptkp := strings.ToUpper(strings.TrimSpace(in.PTKPStatus))
	if ptkp == "" {
		ptkp = "TK/0"
	}

	terCat := "A"
	switch ptkp {
	case "TK/2", "TK/3", "K/1", "K/2":
		terCat = "B"
	case "K/3":
		terCat = "C"
	}

	rate := lookupTERRate(terCat, in.GrossMonthly)
	pph21 := int64(math.Round(float64(in.GrossMonthly) * (rate / 100.0)))

	// BPJS Kesehatan cap Rp 12,000,000; BPJS JP cap Rp 10,042,300
	kesBase := minInt64(in.GrossMonthly, 12_000_000)
	jpBase := minInt64(in.GrossMonthly, 10_042_300)

	bpjsCompany := int64(math.Round(
		float64(kesBase)*(cfg.BPJSKesCompanyPct/100.0) +
			float64(in.GrossMonthly)*(cfg.BPJSJHTCompanyPct/100.0) +
			float64(jpBase)*(cfg.BPJSJPCompanyPct/100.0),
	))
	bpjsEmployee := int64(math.Round(
		float64(kesBase)*(cfg.BPJSKesEmployeePct/100.0) +
			float64(in.GrossMonthly)*(cfg.BPJSJHTEmployeePct/100.0) +
			float64(jpBase)*(cfg.BPJSJPEmployeePct/100.0),
	))

	net := in.GrossMonthly - pph21 - bpjsEmployee
	if net < 0 {
		net = 0
	}

	return TaxCalcResult{
		GrossMonthly:   in.GrossMonthly,
		PTKPStatus:     ptkp,
		TERCategory:    terCat,
		TERRatePct:     rate,
		PPh21Monthly:   pph21,
		BPJSCompany:    bpjsCompany,
		BPJSEmployee:   bpjsEmployee,
		NetTakeHomePay: net,
	}
}

// CalculatePPh23 computes PPh 23 withholding tax for vendor service invoices (2% standard, 4% without NPWP).
func CalculatePPh23(grossAmount int64, hasNPWP bool, basePct float64) (taxAmount int64, netPayable int64, appliedPct float64) {
	if basePct <= 0 {
		basePct = 2.0
	}
	appliedPct = basePct
	if !hasNPWP {
		appliedPct = basePct * 2.0
	}
	taxAmount = int64(math.Round(float64(grossAmount) * (appliedPct / 100.0)))
	netPayable = grossAmount - taxAmount
	return
}

func lookupTERRate(cat string, gross int64) float64 {
	// Representative PP 58/2023 TER progressive brackets
	switch cat {
	case "C":
		switch {
		case gross <= 6_600_000:
			return 0.0
		case gross <= 10_950_000:
			return 1.5
		case gross <= 17_050_000:
			return 5.0
		case gross <= 26_600_000:
			return 9.0
		case gross <= 41_400_000:
			return 15.0
		default:
			return 21.0
		}
	case "B":
		switch {
		case gross <= 6_200_000:
			return 0.0
		case gross <= 10_750_000:
			return 2.0
		case gross <= 16_400_000:
			return 6.0
		case gross <= 26_000_000:
			return 10.0
		case gross <= 40_000_000:
			return 16.0
		default:
			return 22.0
		}
	default: // Category A (TK/0, TK/1, K/0)
		switch {
		case gross <= 5_400_000:
			return 0.0
		case gross <= 7_500_000:
			return 1.25
		case gross <= 10_050_000:
			return 2.5
		case gross <= 15_100_000:
			return 6.0
		case gross <= 25_000_000:
			return 10.0
		case gross <= 38_000_000:
			return 15.0
		default:
			return 21.0
		}
	}
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func DefaultPnPSettings() PnPSettings {
	return PnPSettings{
		CompanyCode:        "DEFAULT",
		BPJSKesCompanyPct:  4.0,
		BPJSKesEmployeePct: 1.0,
		BPJSJHTCompanyPct:  3.7,
		BPJSJHTEmployeePct: 2.0,
		BPJSJPCompanyPct:   2.0,
		BPJSJPEmployeePct:  1.0,
		PPh21Method:        "TER_2024",
		PPh23ServicePct:    2.0,
		DefaultCostCenter:  "HQ-GENERAL",
	}
}

func (m *ReconciliationModel) GetPnPSettings(ctx context.Context) (PnPSettings, error) {
	cfg := DefaultPnPSettings()
	err := m.dbConn().QueryRowContext(ctx, `
		SELECT company_code, bpjs_kes_company_pct, bpjs_kes_employee_pct,
		       bpjs_jht_company_pct, bpjs_jht_employee_pct, bpjs_jp_company_pct,
		       bpjs_jp_employee_pct, pph21_method, pph23_service_pct, default_cost_center
		FROM sc_payroll.pnp_settings
		WHERE company_code = 'DEFAULT'
		LIMIT 1
	`).Scan(
		&cfg.CompanyCode, &cfg.BPJSKesCompanyPct, &cfg.BPJSKesEmployeePct,
		&cfg.BPJSJHTCompanyPct, &cfg.BPJSJHTEmployeePct, &cfg.BPJSJPCompanyPct,
		&cfg.BPJSJPEmployeePct, &cfg.PPh21Method, &cfg.PPh23ServicePct, &cfg.DefaultCostCenter,
	)
	if err != nil {
		return DefaultPnPSettings(), nil
	}
	return cfg, nil
}

func (m *ReconciliationModel) UpdatePnPSettings(ctx context.Context, in PnPSettings, actorID uuid.UUID) (PnPSettings, error) {
	if in.CompanyCode == "" {
		in.CompanyCode = "DEFAULT"
	}
	if in.PPh21Method == "" {
		in.PPh21Method = "TER_2024"
	}
	if in.DefaultCostCenter == "" {
		in.DefaultCostCenter = "HQ-GENERAL"
	}
	_, err := m.dbConn().ExecContext(ctx, `
		INSERT INTO sc_payroll.pnp_settings
			(company_code, bpjs_kes_company_pct, bpjs_kes_employee_pct, bpjs_jht_company_pct, bpjs_jht_employee_pct, bpjs_jp_company_pct, bpjs_jp_employee_pct, pph21_method, pph23_service_pct, default_cost_center, updated_by, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW())
		ON CONFLICT (company_code) DO UPDATE
		SET bpjs_kes_company_pct = EXCLUDED.bpjs_kes_company_pct,
		    bpjs_kes_employee_pct = EXCLUDED.bpjs_kes_employee_pct,
		    bpjs_jht_company_pct = EXCLUDED.bpjs_jht_company_pct,
		    bpjs_jht_employee_pct = EXCLUDED.bpjs_jht_employee_pct,
		    bpjs_jp_company_pct = EXCLUDED.bpjs_jp_company_pct,
		    bpjs_jp_employee_pct = EXCLUDED.bpjs_jp_employee_pct,
		    pph21_method = EXCLUDED.pph21_method,
		    pph23_service_pct = EXCLUDED.pph23_service_pct,
		    default_cost_center = EXCLUDED.default_cost_center,
		    updated_by = EXCLUDED.updated_by,
		    updated_at = NOW()
	`, in.CompanyCode, in.BPJSKesCompanyPct, in.BPJSKesEmployeePct,
		in.BPJSJHTCompanyPct, in.BPJSJHTEmployeePct, in.BPJSJPCompanyPct,
		in.BPJSJPEmployeePct, in.PPh21Method, in.PPh23ServicePct, in.DefaultCostCenter, actorID)
	return in, err
}

func (m *ReconciliationModel) ListJournalBatches(ctx context.Context) ([]JournalBatch, error) {
	rows, err := m.dbConn().QueryContext(ctx, `
		SELECT id, period, idempotency_key, status, total_debit, total_credit,
		       external_system, external_journal_ref, exported_at, posted_at
		FROM sc_payroll.journal_batches
		ORDER BY period DESC
		LIMIT 24
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var list []JournalBatch
	for rows.Next() {
		var b JournalBatch
		if err := rows.Scan(
			&b.ID, &b.Period, &b.IdempotencyKey, &b.Status, &b.TotalDebit, &b.TotalCredit,
			&b.ExternalSystem, &b.ExternalJournalRef, &b.ExportedAt, &b.PostedAt,
		); err != nil {
			return nil, err
		}
		b.Balanced = b.TotalDebit == b.TotalCredit
		list = append(list, b)
	}
	return list, rows.Err()
}
