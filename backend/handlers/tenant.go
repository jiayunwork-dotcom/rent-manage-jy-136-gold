package handlers

import (
	"net/http"
	"rent-manage/config"
	"rent-manage/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetTenants(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT t.id, t.name, t.id_card, t.phone, t.emergency_contact, 
		       t.emergency_phone, t.work_unit, t.created_at, t.updated_at,
		       r.id as room_id, r.room_number
		FROM tenants t
		LEFT JOIN rooms r ON t.id = r.current_tenant_id
		ORDER BY t.id
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var tenants []models.Tenant
	for rows.Next() {
		var t models.Tenant
		err := rows.Scan(&t.ID, &t.Name, &t.IDCard, &t.Phone, &t.EmergencyContact,
			&t.EmergencyPhone, &t.WorkUnit, &t.CreatedAt, &t.UpdatedAt,
			&t.CurrentRoomID, &t.CurrentRoomNumber)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		tenants = append(tenants, t)
	}

	c.JSON(http.StatusOK, tenants)
}

func CreateTenant(c *gin.Context) {
	var t models.Tenant
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.QueryRow(`
		INSERT INTO tenants (name, id_card, phone, emergency_contact, emergency_phone, work_unit)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`, t.Name, t.IDCard, t.Phone, t.EmergencyContact, t.EmergencyPhone, t.WorkUnit).
		Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, t)
}

func UpdateTenant(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var t models.Tenant
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(`
		UPDATE tenants SET name = $1, id_card = $2, phone = $3, 
		                  emergency_contact = $4, emergency_phone = $5, work_unit = $6
		WHERE id = $7
	`, t.Name, t.IDCard, t.Phone, t.EmergencyContact, t.EmergencyPhone, t.WorkUnit, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func DeleteTenant(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	_, err := config.DB.Exec("DELETE FROM tenants WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
