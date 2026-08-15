package handlers

import (
	"net/http"
	"rent-manage/config"
	"rent-manage/models"

	"github.com/gin-gonic/gin"
)

func GetStatistics(c *gin.Context) {
	var stats models.Statistics

	config.DB.QueryRow(`
		SELECT COUNT(*) as total_rooms,
		       SUM(CASE WHEN status = 'vacant' THEN 1 ELSE 0 END) as vacant_rooms,
		       SUM(CASE WHEN status = 'rented' THEN 1 ELSE 0 END) as rented_rooms
		FROM rooms
	`).Scan(&stats.TotalRooms, &stats.VacantRooms, &stats.RentedRooms)

	if stats.TotalRooms > 0 {
		stats.VacancyRate = float64(stats.VacantRooms) / float64(stats.TotalRooms) * 100
	}

	config.DB.QueryRow(`
		SELECT COALESCE(SUM(paid_amount), 0) as total_income
		FROM bills WHERE status = 'paid'
	`).Scan(&stats.TotalIncome)

	config.DB.QueryRow(`
		SELECT COALESCE(AVG(base_monthly_rent), 0) as avg_rent FROM rooms
	`).Scan(&stats.AverageRent)

	config.DB.QueryRow(`
		SELECT COALESCE(SUM(amount), 0) as total_expenses FROM expenses
	`).Scan(&stats.TotalExpenses)

	stats.NetIncome = stats.TotalIncome - stats.TotalExpenses

	var totalBills, paidBills int
	config.DB.QueryRow(`
		SELECT COUNT(*) as total,
		       SUM(CASE WHEN status = 'paid' THEN 1 ELSE 0 END) as paid
		FROM bills
	`).Scan(&totalBills, &paidBills)

	if totalBills > 0 {
		stats.RentCollectionRate = float64(paidBills) / float64(totalBills) * 100
	}

	c.JSON(http.StatusOK, stats)
}

func GetMonthlyStats(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT 
			TO_CHAR(date_trunc('month', b.created_at), 'YYYY-MM') as month,
			COALESCE(SUM(b.paid_amount), 0) as income,
			COALESCE((SELECT SUM(e.amount) FROM expenses e 
			 WHERE TO_CHAR(date_trunc('month', e.created_at), 'YYYY-MM') = 
			       TO_CHAR(date_trunc('month', b.created_at), 'YYYY-MM')), 0) as expense
		FROM bills b
		WHERE b.status = 'paid'
		GROUP BY TO_CHAR(date_trunc('month', b.created_at), 'YYYY-MM')
		ORDER BY month DESC LIMIT 12
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var data []models.MonthlyData
	for rows.Next() {
		var d models.MonthlyData
		err := rows.Scan(&d.Month, &d.Income, &d.Expense)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		data = append(data, d)
	}

	c.JSON(http.StatusOK, data)
}

func GetExpenses(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT id, property_id, room_id, category, amount, description, expense_date, created_at
		FROM expenses ORDER BY expense_date DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var e models.Expense
		err := rows.Scan(&e.ID, &e.PropertyID, &e.RoomID, &e.Category, &e.Amount, &e.Description, &e.ExpenseDate, &e.CreatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		expenses = append(expenses, e)
	}

	c.JSON(http.StatusOK, expenses)
}

func CreateExpense(c *gin.Context) {
	var e models.Expense
	if err := c.ShouldBindJSON(&e); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.QueryRow(`
		INSERT INTO expenses (property_id, room_id, category, amount, description, expense_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`, e.PropertyID, e.RoomID, e.Category, e.Amount, e.Description, e.ExpenseDate).
		Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, e)
}
