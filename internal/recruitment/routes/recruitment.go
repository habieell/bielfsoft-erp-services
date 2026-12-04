package routes

import (
	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/internal/recruitment/controllers"
	middleware "example.com/jkerp/erp/backend/middlewares"
)

func RecruitmentRoute(rg *gin.RouterGroup) {
	ctl := controllers.NewRecruitmentController()
	token := new(middleware.TokenAuthMiddleware)

	// Public Career Portal (No authentication required)
	careers := rg.Group("/careers")
	{
		careers.GET("/jobs", ctl.ListPublicJobs)
		careers.POST("/jobs/:slug/apply", ctl.ApplyPublicJob)
	}

	// Internal Recruiter & HR ATS (Restricted to Admin / HR)
	rec := rg.Group("/recruitment")
	rec.Use(token.ValidateAdminOrHR())
	{
		rec.GET("/jobs", ctl.ListJobs)
		rec.POST("/jobs", ctl.CreateJob)
		rec.PATCH("/jobs/:id/status", ctl.UpdateJobStatus)
		rec.POST("/jobs/:id/import/glints-csv", ctl.ImportGlintsCSV)

		rec.GET("/applications", ctl.ListApplications)
		rec.PATCH("/applications/:id/stage", ctl.MoveStage)
		rec.POST("/applications/:id/hire", ctl.HireToOnboarding)
	}
}
