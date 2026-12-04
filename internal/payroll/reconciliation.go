package payroll

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
)

var (
	ErrUnbalancedJournal = errors.New("unbalanced_journal_debit_credit")
	ErrAlreadyPosted     = errors.New("period_already_posted")
	ErrInvalidPeriod     = errors.New("invalid_period_format")
	ErrNotFound          = errors.New("not_found")
)

type PayrollPeriodSummary struct {
	Period            string `json:"period" binding:"required"` // YYYY-MM
	CostCenter        string `json:"cost_center"`
	GrossSalary       int64  `json:"gross_salary" binding:"gt=0"`
	CompanyBPJS       int64  `json:"company_bpjs" binding:"gte=0"`
	EmployeeBPJS      int64  `json:"employee_bpjs" binding:"gte=0"`
	PPh21Tax          int64  `json:"pph21_tax" binding:"gte=0"`
	AccountSalaryExp  string `json:"account_salary_exp"`  // default 6-10100
	AccountBPJSExp    string `json:"account_bpjs_exp"`    // default 6-10200
	AccountPPh21Pay   string `json:"account_pph21_pay"`   // default 2-10201
	AccountBPJSPay    string `json:"account_bpjs_pay"`    // default 2-10202
	AccountPayrollPay string `json:"account_payroll_pay"` // default 2-10100 (Net Take-Home Pay)
}

type JournalLine struct {
	AccountCode string `json:"account_code"`
	AccountName string `json:"account_name"`
	CostCenter  string `json:"cost_center"`
	Debit       int64  `json:"debit"`
	Credit      int64  `json:"credit"`
	Description string `json:"description"`
}

type JournalBatch struct {
	ID                 uuid.UUID     `json:"id"`
	Period             string        `json:"period"`
	IdempotencyKey     string        `json:"idempotency_key"`
	Status             string        `json:"status"`
	TotalDebit         int64         `json:"total_debit"`
	TotalCredit        int64         `json:"total_credit"`
	Balanced           bool          `json:"balanced"`
	ExternalSystem     string        `json:"external_system"`
	ExternalJournalRef *string       `json:"external_journal_ref,omitempty"`
	ExportedAt         *time.Time    `json:"exported_at,omitempty"`
	PostedAt           *time.Time    `json:"posted_at,omitempty"`
	Lines              []JournalLine `json:"lines"`
}

// BuildJournalPreview constructs a balanced double-entry journal from an aggregated payroll period
// without exposing individual employee salary records to Finance.
func BuildJournalPreview(in PayrollPeriodSummary) (JournalBatch, error) {
	period := strings.TrimSpace(in.Period)
	if len(period) != 7 || period[4] != '-' {
		return JournalBatch{}, ErrInvalidPeriod
	}
	netTakeHome := in.GrossSalary - in.EmployeeBPJS - in.PPh21Tax
	if netTakeHome < 0 {
		return JournalBatch{}, ErrUnbalancedJournal
	}

	accSalary := defaultStr(in.AccountSalaryExp, "6-10100")
	accBPJSExp := defaultStr(in.AccountBPJSExp, "6-10200")
	accPPh21 := defaultStr(in.AccountPPh21Pay, "2-10201")
	accBPJSPay := defaultStr(in.AccountBPJSPay, "2-10202")
	accNetPay := defaultStr(in.AccountPayrollPay, "2-10100")
	cc := defaultStr(in.CostCenter, "HQ-GENERAL")

	var lines []JournalLine
	add := func(code, name string, debit, credit int64, desc string) {
		if debit == 0 && credit == 0 {
			return
		}
		lines = append(lines, JournalLine{
			AccountCode: code,
			AccountName: name,
			CostCenter:  cc,
			Debit:       debit,
			Credit:      credit,
			Description: desc,
		})
	}

	// Debits (Expenses)
	add(accSalary, "Beban Gaji & Tunjangan", in.GrossSalary, 0, "Payroll "+period+" - Gross Salary")
	add(accBPJSExp, "Beban BPJS Perusahaan", in.CompanyBPJS, 0, "Payroll "+period+" - Company BPJS")

	// Credits (Liabilities / Payables)
	add(accPPh21, "Utang Pajak PPh 21", 0, in.PPh21Tax, "Payroll "+period+" - PPh 21 Withholding")
	add(accBPJSPay, "Utang BPJS Kesehatan & TK", 0, in.CompanyBPJS+in.EmployeeBPJS, "Payroll "+period+" - Total BPJS Payable")
	add(accNetPay, "Utang Gaji Karyawan (Net THP)", 0, netTakeHome, "Payroll "+period+" - Net Take-Home Pay")

	var totalDebit, totalCredit int64
	for _, l := range lines {
		totalDebit += l.Debit
		totalCredit += l.Credit
	}
	if totalDebit == 0 || totalDebit != totalCredit {
		return JournalBatch{}, ErrUnbalancedJournal
	}

	return JournalBatch{
		Period:         period,
		IdempotencyKey: "payroll-jurnal-" + period,
		Status:         "APPROVED",
		TotalDebit:     totalDebit,
		TotalCredit:    totalCredit,
		Balanced:       true,
		ExternalSystem: "MEKARI_JURNAL",
		Lines:          lines,
	}, nil
}

// RenderMekariJurnalCSV exports the balanced journal batch into Mekari Jurnal's General Journal CSV format.
func RenderMekariJurnalCSV(batch JournalBatch, txDate string) ([]byte, error) {
	if batch.TotalDebit != batch.TotalCredit || batch.TotalDebit == 0 {
		return nil, ErrUnbalancedJournal
	}
	if strings.TrimSpace(txDate) == "" {
		txDate = batch.Period + "-28"
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"*JournalNumber", "*TransactionDate", "*AccountCode", "AccountName",
		"Description", "Debit", "Credit", "Tags", "ERPPeriodRef",
	})

	jNum := "JV-PAY-" + strings.ReplaceAll(batch.Period, "-", "")
	for _, l := range batch.Lines {
		_ = w.Write([]string{
			jNum,
			txDate,
			l.AccountCode,
			l.AccountName,
			l.Description,
			strconv.FormatInt(l.Debit, 10),
			strconv.FormatInt(l.Credit, 10),
			l.CostCenter,
			batch.IdempotencyKey,
		})
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

type JurnalReturnRow struct {
	Period             string `json:"period"`
	ExternalJournalRef string `json:"external_journal_ref"`
	Status             string `json:"status"`
}

// ParseMekariJurnalReturnCSV parses Finance's exported confirmation file from Mekari Jurnal
// with per-row validation to reconcile external journal references back to ERP payroll periods.
func ParseMekariJurnalReturnCSV(r io.Reader) ([]JurnalReturnRow, []string, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	headers, err := cr.Read()
	if err != nil {
		return nil, nil, err
	}
	col := map[string]int{}
	for i, h := range headers {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(rec []string, keys ...string) string {
		for _, k := range keys {
			if idx, ok := col[k]; ok && idx < len(rec) {
				return strings.TrimSpace(rec[idx])
			}
		}
		return ""
	}

	var rows []JurnalReturnRow
	var rowErrors []string
	lineNo := 1
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		lineNo++
		if err != nil {
			rowErrors = append(rowErrors, fmt.Sprintf("row %d: %v", lineNo, err))
			continue
		}
		period := get(rec, "period", "payroll_period")
		ref := get(rec, "external_journal_ref", "journal_number", "jurnal_ref")
		status := strings.ToUpper(defaultStr(get(rec, "status"), "POSTED"))
		if len(period) != 7 || period[4] != '-' || ref == "" {
			rowErrors = append(rowErrors, fmt.Sprintf("row %d: period (YYYY-MM) and external_journal_ref are required", lineNo))
			continue
		}
		rows = append(rows, JurnalReturnRow{
			Period:             period,
			ExternalJournalRef: ref,
			Status:             status,
		})
	}
	return rows, rowErrors, nil
}

type ReconciliationModel struct {
	sqlDB *sql.DB
}

func NewReconciliationModel(customDB ...*sql.DB) *ReconciliationModel {
	var conn *sql.DB
	if len(customDB) > 0 && customDB[0] != nil {
		conn = customDB[0]
	}
	return &ReconciliationModel{sqlDB: conn}
}

func (m *ReconciliationModel) dbConn() *sql.DB {
	if m.sqlDB != nil {
		return m.sqlDB
	}
	return db.GetDB().Db
}

// UpsertExportBatch idempotently persists a balanced payroll journal batch for a period.
// Re-exporting the same period returns the existing batch rather than creating a duplicate journal.
func (m *ReconciliationModel) UpsertExportBatch(ctx context.Context, batch JournalBatch, actorID uuid.UUID) (JournalBatch, bool, error) {
	if batch.TotalDebit != batch.TotalCredit || batch.TotalDebit == 0 {
		return JournalBatch{}, false, ErrUnbalancedJournal
	}
	tx, err := m.dbConn().BeginTx(ctx, nil)
	if err != nil {
		return JournalBatch{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	var existingID uuid.UUID
	var existingStatus string
	var existingRef *string
	err = tx.QueryRowContext(ctx, `
		SELECT id, status, external_journal_ref
		FROM sc_payroll.journal_batches
		WHERE period = $1
		FOR UPDATE
	`, batch.Period).Scan(&existingID, &existingStatus, &existingRef)
	if err == nil {
		// Idempotent: already exported/posted for this period — never duplicate!
		batch.ID = existingID
		batch.Status = existingStatus
		batch.ExternalJournalRef = existingRef
		return batch, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return JournalBatch{}, false, err
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO sc_payroll.journal_batches
			(period, idempotency_key, status, total_debit, total_credit, external_system, exported_at, created_by)
		VALUES ($1,$2,'EXPORTED',$3,$4,$5,NOW(),$6)
		RETURNING id, status, exported_at
	`, batch.Period, batch.IdempotencyKey, batch.TotalDebit, batch.TotalCredit, batch.ExternalSystem, actorID).Scan(
		&batch.ID, &batch.Status, &batch.ExportedAt,
	)
	if err != nil {
		return JournalBatch{}, false, err
	}

	for _, l := range batch.Lines {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sc_payroll.journal_lines (batch_id, account_code, account_name, cost_center, debit, credit, description)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`, batch.ID, l.AccountCode, l.AccountName, l.CostCenter, l.Debit, l.Credit, l.Description); err != nil {
			return JournalBatch{}, false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return JournalBatch{}, false, err
	}
	return batch, false, nil
}

// ReconcileExternalRef links a Mekari Jurnal reference back to an exported payroll batch idempotently.
func (m *ReconciliationModel) ReconcileExternalRef(ctx context.Context, period, externalRef string) error {
	res, err := m.dbConn().ExecContext(ctx, `
		UPDATE sc_payroll.journal_batches
		SET external_journal_ref = $2,
		    status = 'POSTED',
		    posted_at = COALESCE(posted_at, NOW()),
		    updated_at = NOW()
		WHERE period = $1
	`, strings.TrimSpace(period), strings.TrimSpace(externalRef))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func defaultStr(v, fallback string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	return fallback
}
