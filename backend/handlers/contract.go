package handlers

import (
	"net/http"
	"rent-manage/config"
	"rent-manage/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetContracts(c *gin.Context) {
	status := c.Query("status")
	query := `
		SELECT c.id, c.room_id, c.tenant_id, c.previous_contract_id, c.contract_number,
		       c.start_date, c.end_date, c.monthly_rent, c.deposit_amount, c.payment_cycle,
		       c.deposit_type, c.status, c.signed_at, c.deposit_returned, 
		       c.deposit_deduction_reason, c.created_at, c.updated_at,
		       r.room_number, t.name as tenant_name
		FROM contracts c
		LEFT JOIN rooms r ON c.room_id = r.id
		LEFT JOIN tenants t ON c.tenant_id = t.id
	`
	var args []interface{}
	if status != "" {
		query += " WHERE c.status = $1"
		args = append(args, status)
	}
	query += " ORDER BY c.end_date DESC"

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var contracts []models.Contract
	for rows.Next() {
		var ct models.Contract
		err := rows.Scan(&ct.ID, &ct.RoomID, &ct.TenantID, &ct.PreviousContractID, &ct.ContractNumber,
			&ct.StartDate, &ct.EndDate, &ct.MonthlyRent, &ct.DepositAmount, &ct.PaymentCycle,
			&ct.DepositType, &ct.Status, &ct.SignedAt, &ct.DepositReturned,
			&ct.DepositDeductionReason, &ct.CreatedAt, &ct.UpdatedAt,
			&ct.RoomNumber, &ct.TenantName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		endDate, _ := time.Parse("2006-01-02", ct.EndDate)
		ct.DaysUntilExpiration = int(time.Until(endDate).Hours() / 24)

		contracts = append(contracts, ct)
	}

	c.JSON(http.StatusOK, contracts)
}

func CreateContract(c *gin.Context) {
	var contract models.Contract
	if err := c.ShouldBindJSON(&contract); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var existingCount int
	err := config.DB.QueryRow(`
		SELECT COUNT(*) FROM contracts 
		WHERE tenant_id = $1 
		AND status IN ('active', 'pending_sign')
		AND end_date > CURRENT_DATE
	`, contract.TenantID).Scan(&existingCount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existingCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该租客已有生效中的合同，一个租客同一时间只能租一个房间"})
		return
	}

	var roomExistingCount int
	err = config.DB.QueryRow(`
		SELECT COUNT(*) FROM contracts 
		WHERE room_id = $1 
		AND status IN ('active', 'pending_sign')
		AND end_date > CURRENT_DATE
	`, contract.RoomID).Scan(&roomExistingCount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if roomExistingCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该房间已有生效中的合同"})
		return
	}

	contract.ContractNumber = "CT" + time.Now().Format("20060102150405")
	contract.Status = "pending_sign"

	err = config.DB.QueryRow(`
		INSERT INTO contracts (room_id, tenant_id, previous_contract_id, contract_number,
		                      start_date, end_date, monthly_rent, deposit_amount, 
		                      payment_cycle, deposit_type, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`, contract.RoomID, contract.TenantID, contract.PreviousContractID, contract.ContractNumber,
		contract.StartDate, contract.EndDate, contract.MonthlyRent, contract.DepositAmount,
		contract.PaymentCycle, contract.DepositType, contract.Status).
		Scan(&contract.ID, &contract.CreatedAt, &contract.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, contract)
}

func UpdateContract(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var contract models.Contract
	if err := c.ShouldBindJSON(&contract); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var oldStatus string
	var oldTenantID int
	err := config.DB.QueryRow(`
		SELECT status, tenant_id FROM contracts WHERE id = $1
	`, id).Scan(&oldStatus, &oldTenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if contract.Status == "active" && oldStatus != "active" {
		var existingCount int
		err := config.DB.QueryRow(`
			SELECT COUNT(*) FROM contracts 
			WHERE tenant_id = $1 
			AND status = 'active'
			AND id != $2
		`, contract.TenantID, id).Scan(&existingCount)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if existingCount > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "该租客已有生效中的合同，一个租客同一时间只能租一个房间"})
			return
		}
	}

	_, err = config.DB.Exec(`
		UPDATE contracts SET start_date = $1, end_date = $2, monthly_rent = $3, 
		                    deposit_amount = $4, payment_cycle = $5, deposit_type = $6, status = $7
		WHERE id = $8
	`, contract.StartDate, contract.EndDate, contract.MonthlyRent, contract.DepositAmount,
		contract.PaymentCycle, contract.DepositType, contract.Status, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if contract.Status == "active" && oldStatus != "active" {
		var oldRoomStatus string
		err := config.DB.QueryRow("SELECT status FROM rooms WHERE id = $1", contract.RoomID).Scan(&oldRoomStatus)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err = config.DB.Exec(`
			UPDATE rooms SET current_tenant_id = $1, status = 'rented' WHERE id = $2
		`, contract.TenantID, contract.RoomID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err = config.DB.Exec(`
			INSERT INTO room_status_history (room_id, old_status, new_status, reason)
			VALUES ($1, $2, 'rented', '合同生效，租客入住')
		`, contract.RoomID, oldRoomStatus)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

	} else if (contract.Status == "terminated" || contract.Status == "expired") && (oldStatus == "active" || oldStatus == "pending_sign") {
		var oldRoomStatus string
		err := config.DB.QueryRow("SELECT status FROM rooms WHERE id = $1", contract.RoomID).Scan(&oldRoomStatus)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err = config.DB.Exec(`
			UPDATE rooms SET current_tenant_id = NULL, status = 'vacant' WHERE id = $1
		`, contract.RoomID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		reason := "合同"
		if contract.Status == "terminated" {
			reason = "合同提前退租"
		} else {
			reason = "合同到期"
		}
		_, err = config.DB.Exec(`
			INSERT INTO room_status_history (room_id, old_status, new_status, reason)
			VALUES ($1, $2, 'vacant', $3)
		`, contract.RoomID, oldRoomStatus, reason)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}
