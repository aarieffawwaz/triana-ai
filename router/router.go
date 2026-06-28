package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/BeeCodingAI/triana-api/controllers"
)

func SetupRouter() *gin.Engine {
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true

	r := gin.Default()
	r.Use(cors.New(corsConfig))

	// register routes
	r.POST("/register", controllers.RegisterUser)
	r.POST("/verify-otp", controllers.VerifyOTP)

	// session routes
	r.GET("/session/:id", controllers.GetActiveSession)
	r.POST("/session/:id", controllers.GenerateSessionResponse)
	r.POST("/session/:id/diagnose", controllers.DoctorDiagnose)

	// queue routes
	r.GET("/queue/:doctor_id", controllers.GetCurrentQueue)

	// doctor routes
	r.GET("/doctor/:id", controllers.GetDoctorDetails)

	// user routes
	r.GET("/user/:id", controllers.GetUserDetails)

	// test routes
	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})

	return r
}
