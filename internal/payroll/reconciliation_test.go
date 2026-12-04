package payroll_test

import (
	"strings"
	"testing"

	"example.com/jkerp/erp/backend/internal/payroll"
)

func TestBuildJournalPreview_BalancedAndMekariCSV(t *testing.T) {
	batch, err := payroll.BuildJournalPreview(payroll.PayrollPeriodSummary{
		Period:       "2026-11",
		CostCenter:   "ENG-HQ",
		GrossSalary:  120_000_000,
		CompanyBPJS:  6_500_000,
		EmployeeBPJS: 3_600_000,
		PPh21Tax:     8_400_000,
	})
	if err != nil {
		t.Fatalf("BuildJournalPreview failed: %v", err)
	}
	if !batch.Balanced || batch.TotalDebit != 126_500_000 || batch.TotalCredit != 126_500_000 {
		t.Fatalf("expected balanced debit/credit 126500000, got debit=%d credit=%d", batch.TotalDebit, batch.TotalCredit)
	}

	csvBytes, err := payroll.RenderMekariJurnalCSV(batch, "2026-11-28")
	if err != nil {
		t.Fatalf("RenderMekariJurnalCSV failed: %v", err)
	}
	csvText := string(csvBytes)
	if !strings.Contains(csvText, "JV-PAY-202611") || !strings.Contains(csvText, "payroll-jurnal-2026-11") {
		t.Fatalf("unexpected CSV content:\n%s", csvText)
	}
}

func TestParseMekariJurnalReturnCSV_RowValidation(t *testing.T) {
	raw := "period,external_journal_ref,status\n2026-11,MJ-2026-00912,POSTED\nbad-period,,POSTED\n"
	rows, errs, err := payroll.ParseMekariJurnalReturnCSV(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("ParseMekariJurnalReturnCSV error: %v", err)
	}
	if len(rows) != 1 || rows[0].ExternalJournalRef != "MJ-2026-00912" {
		t.Fatalf("expected 1 valid row, got %+v", rows)
	}
	if len(errs) != 1 {
		t.Fatalf("expected 1 row validation error, got %v", errs)
	}
}

func TestCalculateIndonesiaPayrollTax_PPh21TERAndPPh23(t *testing.T) {
	cfg := payroll.DefaultPnPSettings()

	// Gross Rp 15,000,000, TK/0 (TER A -> 6.0%)
	res := payroll.CalculateIndonesiaPayrollTax(payroll.TaxCalcInput{
		GrossMonthly: 15_000_000,
		PTKPStatus:   "TK/0",
	}, cfg)

	if res.TERCategory != "A" || res.TERRatePct != 6.0 || res.PPh21Monthly != 900_000 {
		t.Fatalf("unexpected PPh 21 TER result: %+v", res)
	}
	if res.BPJSEmployee <= 0 || res.BPJSCompany <= 0 || res.NetTakeHomePay >= res.GrossMonthly {
		t.Fatalf("unexpected BPJS/Net THP result: %+v", res)
	}

	// PPh 23: 2% with NPWP, 4% without NPWP
	taxWith, netWith, pctWith := payroll.CalculatePPh23(10_000_000, true, 2.0)
	if pctWith != 2.0 || taxWith != 200_000 || netWith != 9_800_000 {
		t.Fatalf("unexpected PPh 23 with NPWP: tax=%d net=%d pct=%v", taxWith, netWith, pctWith)
	}
	taxNo, netNo, pctNo := payroll.CalculatePPh23(10_000_000, false, 2.0)
	if pctNo != 4.0 || taxNo != 400_000 || netNo != 9_600_000 {
		t.Fatalf("unexpected PPh 23 without NPWP: tax=%d net=%d pct=%v", taxNo, netNo, pctNo)
	}
}
