package handlers

import (
	"net/http"
	"rent-manage/config"
	"rent-manage/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetRooms(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT r.id, r.property_id, r.room_number, r.area, r.orientation, 
		       r.has_private_bathroom, r.furniture_list, r.base_monthly_rent, 
		       r.status, r.current_tenant_id, r.last_water_reading, 
		       r.last_electricity_reading, r.created_at, r.updated_at,
		       p.name as property_name, t.name as tenant_name
		FROM rooms r
		LEFT JOIN properties p ON r.property_id = p.id
		LEFT JOIN tenants t ON r.current_tenant_id = t.id
		ORDER BY r.id
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var rooms []models.Room
	for rows.Next() {
		var r models.Room
		err := rows.Scan(&r.ID, &r.PropertyID, &r.RoomNumber, &r.Area, &r.Orientation,
			&r.HasPrivateBathroom, &r.FurnitureList, &r.BaseMonthlyRent,
			&r.Status, &r.CurrentTenantID, &r.LastWaterReading,
			&r.LastElectricityReading, &r.CreatedAt, &r.UpdatedAt,
			&r.PropertyName, &r.CurrentTenantName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		rooms = append(rooms, r)
	}

	c.JSON(http.StatusOK, rooms)
}

func CreateRoom(c *gin.Context) {
	var r models.Room
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.QueryRow(`
		INSERT INTO rooms (property_id, room_number, area, orientation, 
		                  has_private_bathroom, furniture_list, base_monthly_rent, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'vacant')
		RETURNING id, created_at, updated_at
	`, r.PropertyID, r.RoomNumber, r.Area, r.Orientation,
		r.HasPrivateBathroom, r.FurnitureList, r.BaseMonthlyRent).
		Scan(&r.ID, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, r)
}

func UpdateRoom(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var r models.Room
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(`
		UPDATE rooms SET property_id = $1, room_number = $2, area = $3, 
		                orientation = $4, has_private_bathroom = $5, 
		                furniture_list = $6, base_monthly_rent = $7, status = $8
		WHERE id = $9
	`, r.PropertyID, r.RoomNumber, r.Area, r.Orientation,
		r.HasPrivateBathroom, r.FurnitureList, r.BaseMonthlyRent, r.Status, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func DeleteRoom(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	_, err := config.DB.Exec("DELETE FROM rooms WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
