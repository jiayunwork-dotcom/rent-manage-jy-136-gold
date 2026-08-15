package handlers

import (
	"net/http"
	"rent-manage/config"
	"rent-manage/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetRepairTickets(c *gin.Context) {
	status := c.Query("status")
	query := `
		SELECT rt.id, rt.room_id, rt.tenant_id, rt.title, rt.description,
		       rt.status, rt.repair_cost, rt.charge_tenant, rt.assigned_to,
		       rt.scheduled_at, rt.completed_at, rt.created_at, rt.updated_at,
		       r.room_number, t.name as tenant_name
		FROM repair_tickets rt
		LEFT JOIN rooms r ON rt.room_id = r.id
		LEFT JOIN tenants t ON rt.tenant_id = t.id
	`
	var args []interface{}
	if status != "" {
		query += " WHERE rt.status = $1"
		args = append(args, status)
	}
	query += " ORDER BY rt.created_at DESC"

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var tickets []models.RepairTicket
	for rows.Next() {
		var t models.RepairTicket
		err := rows.Scan(&t.ID, &t.RoomID, &t.TenantID, &t.Title, &t.Description,
			&t.Status, &t.RepairCost, &t.ChargeTenant, &t.AssignedTo,
			&t.ScheduledAt, &t.CompletedAt, &t.CreatedAt, &t.UpdatedAt,
			&t.RoomNumber, &t.TenantName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		tickets = append(tickets, t)
	}

	c.JSON(http.StatusOK, tickets)
}

func CreateRepairTicket(c *gin.Context) {
	var t models.RepairTicket
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	t.Status = "submitted"
	t.ChargeTenant = false

	err := config.DB.QueryRow(`
		INSERT INTO repair_tickets (room_id, tenant_id, title, description, status, charge_tenant)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`, t.RoomID, t.TenantID, t.Title, t.Description, t.Status, t.ChargeTenant).
		Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, t)
}

func UpdateRepairTicket(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var t models.RepairTicket
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(`
		UPDATE repair_tickets SET status = $1, repair_cost = $2, 
		                          charge_tenant = $3, assigned_to = $4,
		                          scheduled_at = $5, completed_at = $6
		WHERE id = $7
	`, t.Status, t.RepairCost, t.ChargeTenant, t.AssignedTo,
		t.ScheduledAt, t.CompletedAt, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}
