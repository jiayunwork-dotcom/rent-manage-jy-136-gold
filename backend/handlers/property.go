package handlers

import (
	"net/http"
	"rent-manage/config"
	"rent-manage/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetProperties(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT id, name, address, total_area, property_fee_total, created_at, updated_at
		FROM properties ORDER BY id
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var properties []models.Property
	for rows.Next() {
		var p models.Property
		err := rows.Scan(&p.ID, &p.Name, &p.Address, &p.TotalArea, &p.PropertyFeeTotal, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		properties = append(properties, p)
	}

	c.JSON(http.StatusOK, properties)
}

func CreateProperty(c *gin.Context) {
	var p models.Property
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.QueryRow(`
		INSERT INTO properties (name, address, total_area, property_fee_total)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`, p.Name, p.Address, p.TotalArea, p.PropertyFeeTotal).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, p)
}

func UpdateProperty(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var p models.Property
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := config.DB.Exec(`
		UPDATE properties SET name = $1, address = $2, total_area = $3, property_fee_total = $4
		WHERE id = $5
	`, p.Name, p.Address, p.TotalArea, p.PropertyFeeTotal, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func DeleteProperty(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	_, err := config.DB.Exec("DELETE FROM properties WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
