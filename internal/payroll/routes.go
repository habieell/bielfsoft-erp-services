package payroll

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	middleware "example.com/jkerp/erp/backend/middlewares"
	"example.com/jkerp/erp/backend/utils"
)

func ReconciliationRoute(rg *gin.RouterGroup) {
	token := new(middleware.TokenAuthMiddleware)
	model := NewReconciliationModel()

	grp := rg.Group("/payroll-reconciliation")
	grp.Use(token.ValidateAdminOrHR())
	{
		grp.GET("/batches", func(c *gin.Context) {
			list, err := model.ListJournalBatches(c.Request.Context())
			if err != nil {
				utils.FailErr(c, http.StatusInternalServerError, "Gagal memuat riwayat batch payroll", err)
				return
			}
			utils.StandarizedResponse(c, false, http.StatusOK, "Daftar batch jurnal payroll", list)
		})

		grp.GET("/pnp-settings", func(c *gin.Context) {
			cfg, err := model.GetPnPSettings(c.Request.Context())
			if err != nil {
				utils.FailErr(c, http.StatusInternalServerError, "Gagal memuat konfigurasi PnP", err)
				return
			}
			utils.StandarizedResponse(c, false, http.StatusOK, "Konfigurasi PnP aktif", cfg)
		})

		grp.PUT("/pnp-settings", func(c *gin.Context) {
			var in PnPSettings
			if err := c.ShouldBindJSON(&in); err != nil {
				utils.FailErr(c, http.StatusBadRequest, "Payload PnP tidak valid", err)
				return
			}
			actorID, _ := utils.GetUserID(c)
			saved, err := model.UpdatePnPSettings(c.Request.Context(), in, actorID)
			if err != nil {
				utils.FailErr(c, http.StatusInternalServerError, "Gagal menyimpan konfigurasi PnP", err)
				return
			}
			utils.StandarizedResponse(c, false, http.StatusOK, "Konfigurasi PnP tersimpan di PostgreSQL", saved)
		})

		grp.POST("/calculate-tax", func(c *gin.Context) {
			var in TaxCalcInput
			if err := c.ShouldBindJSON(&in); err != nil {
				utils.FailErr(c, http.StatusBadRequest, "Input kalkulasi pajak tidak valid", err)
				return
			}
			cfg, _ := model.GetPnPSettings(c.Request.Context())
			res := CalculateIndonesiaPayrollTax(in, cfg)
			utils.StandarizedResponse(c, false, http.StatusOK, "Hasil kalkulasi PPh 21 TER & BPJS", res)
		})

		grp.POST("/preview", func(c *gin.Context) {
			var in PayrollPeriodSummary
			if err := c.ShouldBindJSON(&in); err != nil {
				utils.FailErr(c, http.StatusBadRequest, "Data payroll periode tidak valid", err)
				return
			}
			batch, err := BuildJournalPreview(in)
			if err != nil {
				utils.FailErr(c, http.StatusUnprocessableEntity, "Jurnal tidak seimbang atau periode tidak valid", err)
				return
			}
			utils.StandarizedResponse(c, false, http.StatusOK, "Pratinjau jurnal payroll seimbang", batch)
		})

		grp.POST("/export-jurnal-csv", func(c *gin.Context) {
			var in PayrollPeriodSummary
			if err := c.ShouldBindJSON(&in); err != nil {
				utils.FailErr(c, http.StatusBadRequest, "Data payroll periode tidak valid", err)
				return
			}
			batch, err := BuildJournalPreview(in)
			if err != nil {
				utils.FailErr(c, http.StatusUnprocessableEntity, "Jurnal tidak seimbang", err)
				return
			}
			actorID, _ := utils.GetUserID(c)
			saved, alreadyExported, err := model.UpsertExportBatch(c.Request.Context(), batch, actorID)
			if err != nil {
				utils.FailErr(c, http.StatusInternalServerError, "Gagal menyimpan batch ekspor jurnal", err)
				return
			}
			csvBytes, err := RenderMekariJurnalCSV(saved, c.Query("tx_date"))
			if err != nil {
				utils.FailErr(c, http.StatusInternalServerError, "Gagal membuat CSV Mekari Jurnal", err)
				return
			}
			if alreadyExported {
				c.Header("X-ERP-Idempotent-Reexport", "true")
			}
			c.Header("Content-Disposition", `attachment; filename="mekari-jurnal-payroll-`+saved.Period+`.csv"`)
			c.Data(http.StatusOK, "text/csv; charset=utf-8", csvBytes)
		})

		grp.POST("/import-jurnal-ref", func(c *gin.Context) {
			file, _, err := c.Request.FormFile("file")
			if err != nil {
				utils.FailErr(c, http.StatusBadRequest, "File CSV konfirmasi Mekari Jurnal wajib diunggah", err)
				return
			}
			defer func() { _ = file.Close() }()

			rows, rowErrs, err := ParseMekariJurnalReturnCSV(file)
			if err != nil {
				utils.FailErr(c, http.StatusBadRequest, "Gagal membaca CSV konfirmasi", err)
				return
			}
			reconciled := 0
			for _, r := range rows {
				if err := model.ReconcileExternalRef(c.Request.Context(), r.Period, r.ExternalJournalRef); err != nil {
					if errors.Is(err, ErrNotFound) {
						rowErrs = append(rowErrs, "period "+r.Period+": belum ada batch ekspor di ERP")
					} else {
						rowErrs = append(rowErrs, "period "+r.Period+": "+err.Error())
					}
					continue
				}
				reconciled++
			}
			utils.StandarizedResponse(c, false, http.StatusOK, "Rekonsiliasi referensi Mekari Jurnal selesai", gin.H{
				"reconciled": reconciled,
				"row_errors": rowErrs,
			})
		})
	}
}
