package main

import (
	"log"
	"rent-manage/config"
	"rent-manage/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/robfig/cron/v3"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	err = config.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Println("Database connected successfully")

	c := cron.New()
	_, err = c.AddFunc("0 0 9 * * *", func() {
		handlers.RunScheduledTasks()
	})
	if err != nil {
		log.Println("Failed to setup cron jobs:", err)
	}
	c.Start()
	log.Println("Scheduled tasks started")

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	{
		api.GET("/properties", handlers.GetProperties)
		api.POST("/properties", handlers.CreateProperty)
		api.PUT("/properties/:id", handlers.UpdateProperty)
		api.DELETE("/properties/:id", handlers.DeleteProperty)

		api.GET("/rooms", handlers.GetRooms)
		api.POST("/rooms", handlers.CreateRoom)
		api.PUT("/rooms/:id", handlers.UpdateRoom)
		api.DELETE("/rooms/:id", handlers.DeleteRoom)

		api.GET("/tenants", handlers.GetTenants)
		api.POST("/tenants", handlers.CreateTenant)
		api.PUT("/tenants/:id", handlers.UpdateTenant)
		api.DELETE("/tenants/:id", handlers.DeleteTenant)

		api.GET("/contracts", handlers.GetContracts)
		api.POST("/contracts", handlers.CreateContract)
		api.PUT("/contracts/:id", handlers.UpdateContract)
		api.GET("/contracts/:id/chain", handlers.GetContractChain)
		api.POST("/contracts/renew", handlers.RenewContract)
		api.POST("/contracts/calculate-settlement", handlers.CalculateSettlement)
		api.POST("/contracts/settle", handlers.SettleContract)
		api.GET("/contracts/:id/settlements", handlers.GetContractSettlements)

		api.POST("/contract-reminders/generate", handlers.GenerateContractReminders)
		api.GET("/contract-reminders/unread", handlers.GetUnreadReminders)
		api.PUT("/contract-reminders/:id/read", handlers.MarkReminderRead)

		api.GET("/bills", handlers.GetBills)
		api.POST("/bills", handlers.CreateBill)
		api.POST("/bills/generate", handlers.GenerateBill)
		api.POST("/bills/batch-generate", handlers.BatchGenerateBills)
		api.POST("/bills/:id/pay", handlers.PayBill)
		api.GET("/bills/:id/payments", handlers.GetBillPayments)

		api.GET("/repair-tickets", handlers.GetRepairTickets)
		api.POST("/repair-tickets", handlers.CreateRepairTicket)
		api.PUT("/repair-tickets/:id", handlers.UpdateRepairTicket)

		api.GET("/statistics", handlers.GetStatistics)
		api.GET("/monthly-stats", handlers.GetMonthlyStats)
		api.GET("/expenses", handlers.GetExpenses)
		api.POST("/expenses", handlers.CreateExpense)
	}

	log.Println("Server starting on :8080")
	r.Run(":8080")
}
