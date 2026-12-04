package routes

import (
	"log"
	"os"

	middleware "example.com/jkerp/erp/backend/middlewares"
	"example.com/jkerp/erp/backend/utils"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"

	activityLogRoute "example.com/jkerp/erp/backend/internal/activity_log/routes"
	assetsRoute "example.com/jkerp/erp/backend/internal/assets/routes"
	attendanceRoute "example.com/jkerp/erp/backend/internal/attendance/routes"
	authRoute "example.com/jkerp/erp/backend/internal/auth/routes"
	BookRoute "example.com/jkerp/erp/backend/internal/book/routes"
	bucketRoute "example.com/jkerp/erp/backend/internal/bucket/routes"
	calendarRoute "example.com/jkerp/erp/backend/internal/calendar/routes"
	companyRoute "example.com/jkerp/erp/backend/internal/company/routes"
	contractRoute "example.com/jkerp/erp/backend/internal/contract/routes"
	mailerroutes "example.com/jkerp/erp/backend/internal/mailer/routes"
	payrollRoute "example.com/jkerp/erp/backend/internal/payroll"
	recruitmentRoute "example.com/jkerp/erp/backend/internal/recruitment/routes"
	summaryRoute "example.com/jkerp/erp/backend/internal/summary/routes"
	userRoute "example.com/jkerp/erp/backend/internal/user/routes"
)

var router = gin.Default()

// Run will start the server
func Run() {
	utils.InitFileLogger()
	defer utils.CloseFileLogger()

	_ = router.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	utilsMid := new(middleware.UtilsMiddleware)

	router.Use(middleware.ErrorLogger())
	router.Use(utilsMid.RequestIDMiddleware())
	router.Use(utilsMid.CORSMiddleware())
	router.Use(gzip.Gzip(gzip.DefaultCompression))

	addGlobalRoutes(router)
	getRoutes()

	port := utils.Env("PORT", "9001")
	address := utils.Env("BIND_ADDRESS", "") + ":" + port
	log.Printf("\nPORT: %s\nENV: %s\nSSL: %s\nVersion: %s\n",
		port, utils.Env("ENV", "LOCAL"), utils.Env("SSL", "FALSE"), utils.Env("API_VERSION", "dev"),
	)

	if os.Getenv("SSL") == "TRUE" {
		if err := router.RunTLS(address, "./cert/myCA.cer", "./cert/myCA.key"); err != nil {
			log.Fatalf("failed to start HTTPS: %v", err)
		}
		return
	}
	if err := router.Run(address); err != nil {
		log.Fatalf("failed to start HTTP: %v", err)
	}
}

// getRoutes will create our routes of our entire application
func getRoutes() {
	v1 := router.Group("/v1")

	// bucket
	bucketRoute.BucketRoute(v1)

	// sc auth
	authRoute.AuthRoute(v1)

	// sc company
	companyRoute.CompanyRoute(v1)
	companyRoute.OfficeRoute(v1)
	companyRoute.OfficeAddressRoute(v1)
	companyRoute.DepartmentRoute(v1)
	companyRoute.WorkScheduleRoute(v1)
	companyRoute.WorkScheduleDayRoute(v1)
	companyRoute.PositionLevelRoute(v1)
	companyRoute.PositionRoute(v1)
	companyRoute.JobdeskRoute(v1)

	// sc user
	userRoute.UserRoute(v1)
	userRoute.AddressRoute(v1)
	userRoute.EducationRoute(v1)
	userRoute.DocumentRoute(v1)
	userRoute.FamilyRoute(v1)
	userRoute.ContactRoute(v1)
	userRoute.StatusRoute(v1)

	// sc contract
	contractRoute.ContractRoute(v1)
	contractRoute.ContractComponentRoute(v1)
	contractRoute.ComponentTypeRoute(v1)

	// sc attendance
	attendanceRoute.AttendanceRoute(v1)
	attendanceRoute.RequestTypeRoute(v1)
	attendanceRoute.LeaveRoute(v1)
	attendanceRoute.PermitRoute(v1)
	attendanceRoute.BusinessTripEmployeeRoute(v1)
	attendanceRoute.BusinessTripHRRoute(v1)
	attendanceRoute.BusinessTripFinanceRoute(v1)
	attendanceRoute.PublicRoute(v1)
	attendanceRoute.AnnualLeaveBalanceRoute(v1)
	attendanceRoute.CompensationEmployeeRoute(v1)
	attendanceRoute.CompensationOwnerRoute(v1)
	attendanceRoute.CompensationHRRoute(v1)
	attendanceRoute.BusinessTripAdminRoute(v1)
	attendanceRoute.AttendanceCorrectionRoute(v1)

	// sc calendar
	calendarRoute.CalendarRoute(v1)

	// sc assets
	assetsRoute.AssetSummaryRoute(v1)
	assetsRoute.AssetCategoryRoute(v1)
	assetsRoute.AssetRoute(v1)
	assetsRoute.AssetFileRoute(v1)
	assetsRoute.AssetAssignmentRoute(v1)
	assetsRoute.VehicleRoute(v1)
	assetsRoute.VehicleUsageRoute(v1)

	// activity log
	activityLogRoute.ActivityLogRoute(v1)

	// summary
	summaryRoute.SummaryRoute(v1)

	// mailer
	mailerroutes.MailerRoute(v1)

	// book
	BookRoute.BookMeetingRoomRoute(v1)
	BookRoute.BookMeetingRoomBookRoute(v1)

	// sc recruitment (Public Career Portal + Recruiter ATS + Glints CSV)
	recruitmentRoute.RecruitmentRoute(v1)

	// sc payroll (Payroll <-> Finance / Mekari Jurnal Reconciliation)
	payrollRoute.ReconciliationRoute(v1)
}
