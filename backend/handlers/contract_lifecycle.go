package handlers

import (
	"log"
	"net/http"
	"rent-manage/config"
	"rent-manage/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GenerateContractReminders(c *gin.Context) {
	reminderDays := []int{30, 15, 7}
	reminderTypes := map[int]string{
		30: "30天到期提醒",
		15: "15天到期提醒",
		7:  "7天到期提醒",
	}

	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rows, err := tx.Query(`
		SELECT id, room_id, tenant_id, contract_number, end_date
		FROM contracts 
		WHERE status = 'active' 
		AND end_date >= CURRENT_DATE
		AND end_date <= CURRENT_DATE + INTERVAL '30 days'
	`)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type contractInfo struct {
		ID             int
		RoomID         int
		TenantID       int
		ContractNumber string
		EndDate        time.Time
	}

	var contracts []contractInfo
	for rows.Next() {
		var ci contractInfo
		err := rows.Scan(&ci.ID, &ci.RoomID, &ci.TenantID, &ci.ContractNumber, &ci.EndDate)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		contracts = append(contracts, ci)
	}

	generatedCount := 0
	today := time.Now()
	for _, ci := range contracts {
		daysUntilExpiration := int(ci.EndDate.Sub(today).Hours() / 24)

		for _, days := range reminderDays {
			if daysUntilExpiration <= days && daysUntilExpiration > 0 {
				var existingCount int
				err := tx.QueryRow(`
					SELECT COUNT(*) FROM contract_reminders 
					WHERE contract_id = $1 AND reminder_type = $2
				`, ci.ID, reminderTypes[days]).Scan(&existingCount)
				if err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}

				if existingCount == 0 {
					reminderDate := ci.EndDate.AddDate(0, 0, -days)
					_, err := tx.Exec(`
						INSERT INTO contract_reminders (contract_id, reminder_type, reminder_date)
						VALUES ($1, $2, $3)
					`, ci.ID, reminderTypes[days], reminderDate.Format("2006-01-02"))
					if err != nil {
						tx.Rollback()
						c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
						return
					}
					generatedCount++
				}
			}
		}
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{
		"message":          "提醒生成完成",
		"generated_count":  generatedCount,
		"processed_contracts": len(contracts),
	})
}

func GetUnreadReminders(c *gin.Context) {
	rows, err := config.DB.Query(`
		SELECT cr.id, cr.contract_id, cr.reminder_type, cr.reminder_date, 
		       cr.is_read, cr.is_sent, cr.created_at,
		       c.contract_number, c.end_date,
		       r.room_number, t.name as tenant_name
		FROM contract_reminders cr
		JOIN contracts c ON cr.contract_id = c.id
		JOIN rooms r ON c.room_id = r.id
		JOIN tenants t ON c.tenant_id = t.id
		WHERE cr.is_read = false
		ORDER BY cr.reminder_date ASC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var reminders []models.ContractReminder
	for rows.Next() {
		var r models.ContractReminder
		var reminderDate, endDate time.Time
		err := rows.Scan(&r.ID, &r.ContractID, &r.ReminderType, &reminderDate,
			&r.IsRead, &r.IsSent, &r.CreatedAt,
			&r.ContractNumber, &endDate,
			&r.RoomNumber, &r.TenantName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		r.ReminderDate = reminderDate.Format("2006-01-02")
		r.EndDate = endDate.Format("2006-01-02")
		reminders = append(reminders, r)
	}

	c.JSON(http.StatusOK, reminders)
}

func MarkReminderRead(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	_, err := config.DB.Exec(`
		UPDATE contract_reminders SET is_read = true WHERE id = $1
	`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "标记已读成功"})
}

func GetContractChain(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var currentID *int
	err := config.DB.QueryRow(`
		SELECT previous_contract_id FROM contracts WHERE id = $1
	`, id).Scan(&currentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var chain []models.ContractChain
	visited := make(map[int]bool)

	for currentID != nil {
		if visited[*currentID] {
			break
		}
		visited[*currentID] = true

		var cc models.ContractChain
		var prevID *int
		var startDate, endDate time.Time
		err := config.DB.QueryRow(`
			SELECT id, contract_number, start_date, end_date, monthly_rent, 
			       deposit_amount, status, previous_contract_id
			FROM contracts WHERE id = $1
		`, *currentID).Scan(&cc.ID, &cc.ContractNumber, &startDate, &endDate,
			&cc.MonthlyRent, &cc.DepositAmount, &cc.Status, &prevID)
		if err != nil {
			break
		}
		cc.StartDate = startDate.Format("2006-01-02")
		cc.EndDate = endDate.Format("2006-01-02")
		cc.IsCurrent = (cc.ID == id)
		chain = append(chain, cc)
		currentID = prevID
	}

	var currentContract models.ContractChain
	var currPrevID *int
	var currStartDate, currEndDate time.Time
	err = config.DB.QueryRow(`
		SELECT id, contract_number, start_date, end_date, monthly_rent, 
		       deposit_amount, status, previous_contract_id
		FROM contracts WHERE id = $1
	`, id).Scan(&currentContract.ID, &currentContract.ContractNumber, &currStartDate,
		&currEndDate, &currentContract.MonthlyRent, &currentContract.DepositAmount,
		&currentContract.Status, &currPrevID)
	if err == nil {
		currentContract.StartDate = currStartDate.Format("2006-01-02")
		currentContract.EndDate = currEndDate.Format("2006-01-02")
		currentContract.IsCurrent = true
		chain = append([]models.ContractChain{currentContract}, chain...)
	}

	nextRows, err := config.DB.Query(`
		SELECT id, contract_number, start_date, end_date, monthly_rent, 
		       deposit_amount, status
		FROM contracts WHERE previous_contract_id = $1
	`, id)
	if err == nil {
		defer nextRows.Close()
		for nextRows.Next() {
			var cc models.ContractChain
			var startDate, endDate time.Time
			err := nextRows.Scan(&cc.ID, &cc.ContractNumber, &startDate, &endDate,
				&cc.MonthlyRent, &cc.DepositAmount, &cc.Status)
			if err == nil {
				cc.StartDate = startDate.Format("2006-01-02")
				cc.EndDate = endDate.Format("2006-01-02")
				cc.IsCurrent = false
				chain = append(chain, cc)
			}
		}
	}

	c.JSON(http.StatusOK, chain)
}

func RenewContract(c *gin.Context) {
	var req models.RenewContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var originalContract models.Contract
	err = tx.QueryRow(`
		SELECT id, room_id, tenant_id, contract_number, start_date, end_date, 
		       monthly_rent, deposit_amount, payment_cycle, deposit_type, status
		FROM contracts WHERE id = $1
	`, req.OriginalContractID).Scan(
		&originalContract.ID, &originalContract.RoomID, &originalContract.TenantID,
		&originalContract.ContractNumber, &originalContract.StartDate, &originalContract.EndDate,
		&originalContract.MonthlyRent, &originalContract.DepositAmount,
		&originalContract.PaymentCycle, &originalContract.DepositType, &originalContract.Status)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "原合同不存在: " + err.Error()})
		return
	}

	if originalContract.Status != "active" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "只有生效中的合同才能续签"})
		return
	}

	_, err = tx.Exec(`
		UPDATE contracts SET status = 'renewed' WHERE id = $1
	`, req.OriginalContractID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新原合同状态失败: " + err.Error()})
		return
	}

	newContractNumber := "CT" + time.Now().Format("20060102150405")
	var newContractID int
	err = tx.QueryRow(`
		INSERT INTO contracts (room_id, tenant_id, previous_contract_id, contract_number,
		                      start_date, end_date, monthly_rent, deposit_amount, 
		                      payment_cycle, deposit_type, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'pending_sign')
		RETURNING id
	`, originalContract.RoomID, originalContract.TenantID, req.OriginalContractID,
		newContractNumber, req.StartDate, req.EndDate, req.MonthlyRent,
		req.DepositAmount, req.PaymentCycle, originalContract.DepositType).
		Scan(&newContractID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建新合同失败: " + err.Error()})
		return
	}

	tx.Commit()

	c.JSON(http.StatusCreated, gin.H{
		"message":              "续签成功",
		"original_contract_id": req.OriginalContractID,
		"new_contract_id":      newContractID,
		"new_contract_number":  newContractNumber,
	})
}

func CalculateSettlement(c *gin.Context) {
	var req models.SettleContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var depositAmount float64
	err := config.DB.QueryRow(`
		SELECT deposit_amount FROM contracts WHERE id = $1
	`, req.ContractID).Scan(&depositAmount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var unpaidBills float64
	err = config.DB.QueryRow(`
		SELECT COALESCE(SUM(total_amount - paid_amount), 0)
		FROM bills 
		WHERE contract_id = $1 AND status IN ('pending', 'overdue', 'partial_paid')
	`, req.ContractID).Scan(&unpaidBills)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var repairCosts float64
	err = config.DB.QueryRow(`
		SELECT COALESCE(SUM(repair_cost), 0)
		FROM repair_tickets 
		WHERE contract_id = (SELECT contract_id FROM repair_tickets WHERE id = $1 LIMIT 1)
		AND charge_tenant = true AND status != 'closed'
	`, req.ContractID).Scan(&repairCosts)
	if err != nil {
		var roomID int
		err = config.DB.QueryRow(`
			SELECT room_id FROM contracts WHERE id = $1
		`, req.ContractID).Scan(&roomID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		err = config.DB.QueryRow(`
			SELECT COALESCE(SUM(COALESCE(repair_cost, 0)), 0)
			FROM repair_tickets 
			WHERE room_id = $1 AND charge_tenant = true 
			AND status IN ('completed', 'closed')
		`, roomID).Scan(&repairCosts)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	refundAmount := depositAmount - unpaidBills - req.DamageCompensation - repairCosts
	if refundAmount < 0 {
		refundAmount = 0
	}

	c.JSON(http.StatusOK, models.SettleCalculationResponse{
		DepositAmount:      depositAmount,
		UnpaidBills:        unpaidBills,
		DamageCompensation: req.DamageCompensation,
		RepairCosts:        repairCosts,
		RefundAmount:       refundAmount,
	})
}

func SettleContract(c *gin.Context) {
	var req models.SettleContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var contract models.Contract
	err = tx.QueryRow(`
		SELECT id, room_id, tenant_id, deposit_amount, status
		FROM contracts WHERE id = $1
	`, req.ContractID).Scan(&contract.ID, &contract.RoomID, &contract.TenantID,
		&contract.DepositAmount, &contract.Status)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "合同不存在: " + err.Error()})
		return
	}

	if contract.Status != "active" && contract.Status != "expired" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "只有生效中或已到期的合同才能退租"})
		return
	}

	var unpaidBills float64
	err = tx.QueryRow(`
		SELECT COALESCE(SUM(total_amount - paid_amount), 0)
		FROM bills 
		WHERE contract_id = $1 AND status IN ('pending', 'overdue', 'partial_paid')
	`, req.ContractID).Scan(&unpaidBills)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var repairCosts float64
	err = tx.QueryRow(`
		SELECT COALESCE(SUM(COALESCE(repair_cost, 0)), 0)
		FROM repair_tickets 
		WHERE room_id = $1 AND charge_tenant = true 
		AND status IN ('completed', 'closed')
	`, contract.RoomID).Scan(&repairCosts)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	refundAmount := contract.DepositAmount - unpaidBills - req.DamageCompensation - repairCosts
	if refundAmount < 0 {
		refundAmount = 0
	}

	_, err = tx.Exec(`
		UPDATE contracts SET status = 'terminated', deposit_returned = $1, 
			deposit_deduction_reason = $2
		WHERE id = $3
	`, refundAmount, req.Remarks, req.ContractID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新合同状态失败: " + err.Error()})
		return
	}

	var oldRoomStatus string
	err = tx.QueryRow("SELECT status FROM rooms WHERE id = $1", contract.RoomID).Scan(&oldRoomStatus)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	_, err = tx.Exec(`
		UPDATE rooms SET status = 'vacant', current_tenant_id = NULL WHERE id = $1
	`, contract.RoomID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新房间状态失败: " + err.Error()})
		return
	}

	_, err = tx.Exec(`
		INSERT INTO room_status_history (room_id, old_status, new_status, reason)
		VALUES ($1, $2, 'vacant', '租客退租')
	`, contract.RoomID, oldRoomStatus)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	settlementDate := time.Now().Format("2006-01-02")
	var settlementID int
	err = tx.QueryRow(`
		INSERT INTO settlement_records (
			contract_id, room_id, tenant_id, settlement_date, check_out_date,
			deposit_amount, unpaid_bills, damage_compensation, repair_costs, 
			refund_amount, remarks
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`, req.ContractID, contract.RoomID, contract.TenantID, settlementDate,
		req.CheckOutDate, contract.DepositAmount, unpaidBills, req.DamageCompensation,
		repairCosts, refundAmount, req.Remarks).Scan(&settlementID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建结算单失败: " + err.Error()})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message":         "退租结算完成",
		"settlement_id":   settlementID,
		"refund_amount":   refundAmount,
		"deposit_amount":  contract.DepositAmount,
		"unpaid_bills":    unpaidBills,
		"repair_costs":    repairCosts,
		"damage_compensation": req.DamageCompensation,
	})
}

func GetContractSettlements(c *gin.Context) {
	contractID, _ := strconv.Atoi(c.Param("id"))

	rows, err := config.DB.Query(`
		SELECT sr.id, sr.contract_id, sr.room_id, sr.tenant_id, 
		       sr.settlement_date, sr.check_out_date,
		       sr.deposit_amount, sr.unpaid_bills, sr.damage_compensation,
		       sr.repair_costs, sr.refund_amount, sr.remarks, sr.created_at,
		       c.contract_number, r.room_number, t.name as tenant_name
		FROM settlement_records sr
		JOIN contracts c ON sr.contract_id = c.id
		JOIN rooms r ON sr.room_id = r.id
		JOIN tenants t ON sr.tenant_id = t.id
		WHERE sr.contract_id = $1
		ORDER BY sr.created_at DESC
	`, contractID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var settlements []models.SettlementRecord
	for rows.Next() {
		var s models.SettlementRecord
		var settlementDate, checkOutDate time.Time
		err := rows.Scan(&s.ID, &s.ContractID, &s.RoomID, &s.TenantID,
			&settlementDate, &checkOutDate,
			&s.DepositAmount, &s.UnpaidBills, &s.DamageCompensation,
			&s.RepairCosts, &s.RefundAmount, &s.Remarks, &s.CreatedAt,
			&s.ContractNumber, &s.RoomNumber, &s.TenantName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		s.SettlementDate = settlementDate.Format("2006-01-02")
		s.CheckOutDate = checkOutDate.Format("2006-01-02")
		settlements = append(settlements, s)
	}

	c.JSON(http.StatusOK, settlements)
}

func BatchGenerateBills(c *gin.Context) {
	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rows, err := tx.Query(`
		SELECT c.id, c.room_id, c.tenant_id, c.monthly_rent, c.payment_cycle, c.start_date
		FROM contracts c
		WHERE c.status = 'active'
	`)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type activeContract struct {
		ID           int
		RoomID       int
		TenantID     int
		MonthlyRent  float64
		PaymentCycle string
		StartDate    time.Time
	}

	var contracts []activeContract
	for rows.Next() {
		var ac activeContract
		err := rows.Scan(&ac.ID, &ac.RoomID, &ac.TenantID, &ac.MonthlyRent, &ac.PaymentCycle, &ac.StartDate)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		contracts = append(contracts, ac)
	}

	cycleMonths := map[string]int{
		"monthly":     1,
		"quarterly":   3,
		"half_yearly": 6,
		"yearly":      12,
	}

	generatedCount := 0
	today := time.Now()
	for _, ac := range contracts {
		var lastBillingEnd time.Time
		err := tx.QueryRow(`
			SELECT billing_period_end 
			FROM bills 
			WHERE contract_id = $1 
			ORDER BY billing_period_end DESC 
			LIMIT 1
		`, ac.ID).Scan(&lastBillingEnd)

		var periodStart time.Time
		if err != nil {
			periodStart = ac.StartDate
		} else {
			periodStart = lastBillingEnd.AddDate(0, 0, 1)
		}

		months := cycleMonths[ac.PaymentCycle]
		if months == 0 {
			months = 1
		}
		periodEnd := periodStart.AddDate(0, months, -1)

		if periodStart.After(today) {
			continue
		}

		var existingCount int
		err = tx.QueryRow(`
			SELECT COUNT(*) FROM bills 
			WHERE contract_id = $1 
			AND billing_period_start = $2
		`, ac.ID, periodStart.Format("2006-01-02")).Scan(&existingCount)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if existingCount > 0 {
			continue
		}

		propertyFee, err := calculatePropertyFee(ac.RoomID)
		if err != nil {
			propertyFee = 0
		}

		rentAmount := ac.MonthlyRent * float64(months)
		totalAmount := rentAmount + propertyFee

		dueDate := periodStart.AddDate(0, 0, 7)
		billNumber := "BL" + time.Now().Format("20060102150405") + strconv.Itoa(ac.ID)

		_, err = tx.Exec(`
			INSERT INTO bills (
				room_id, tenant_id, contract_id, bill_number,
				billing_period_start, billing_period_end, due_date,
				rent_amount, water_amount, water_usage,
				electricity_amount, electricity_usage, property_fee,
				late_fee, total_amount, paid_amount, status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0, 0, 0, 0, $9, 0, $10, 0, 'pending')
		`, ac.RoomID, ac.TenantID, ac.ID, billNumber,
			periodStart.Format("2006-01-02"), periodEnd.Format("2006-01-02"),
			dueDate.Format("2006-01-02"), rentAmount, propertyFee, totalAmount)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "生成账单失败: " + err.Error()})
			return
		}
		generatedCount++
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message":         "批量生成账单完成",
		"generated_count": generatedCount,
		"total_contracts": len(contracts),
	})
}

func RunScheduledTasks() {
	log.Println("Running scheduled tasks...")
	generateRemindersInternal()
	batchGenerateBillsInternal()
	log.Println("Scheduled tasks completed")
}

func generateRemindersInternal() {
	reminderDays := []int{30, 15, 7}
	reminderTypes := map[int]string{
		30: "30天到期提醒",
		15: "15天到期提醒",
		7:  "7天到期提醒",
	}

	tx, err := config.DB.Begin()
	if err != nil {
		log.Println("Error starting transaction:", err)
		return
	}

	rows, err := tx.Query(`
		SELECT id, room_id, tenant_id, contract_number, end_date
		FROM contracts 
		WHERE status = 'active' 
		AND end_date >= CURRENT_DATE
		AND end_date <= CURRENT_DATE + INTERVAL '30 days'
	`)
	if err != nil {
		tx.Rollback()
		log.Println("Error querying contracts:", err)
		return
	}
	defer rows.Close()

	type contractInfo struct {
		ID             int
		RoomID         int
		TenantID       int
		ContractNumber string
		EndDate        time.Time
	}

	var contracts []contractInfo
	for rows.Next() {
		var ci contractInfo
		err := rows.Scan(&ci.ID, &ci.RoomID, &ci.TenantID, &ci.ContractNumber, &ci.EndDate)
		if err != nil {
			tx.Rollback()
			log.Println("Error scanning contract:", err)
			return
		}
		contracts = append(contracts, ci)
	}

	generatedCount := 0
	today := time.Now()
	for _, ci := range contracts {
		daysUntilExpiration := int(ci.EndDate.Sub(today).Hours() / 24)

		for _, days := range reminderDays {
			if daysUntilExpiration <= days && daysUntilExpiration > 0 {
				var existingCount int
				err := tx.QueryRow(`
					SELECT COUNT(*) FROM contract_reminders 
					WHERE contract_id = $1 AND reminder_type = $2
				`, ci.ID, reminderTypes[days]).Scan(&existingCount)
				if err != nil {
					tx.Rollback()
					log.Println("Error checking existing reminders:", err)
					return
				}

				if existingCount == 0 {
					reminderDate := ci.EndDate.AddDate(0, 0, -days)
					_, err := tx.Exec(`
						INSERT INTO contract_reminders (contract_id, reminder_type, reminder_date)
						VALUES ($1, $2, $3)
					`, ci.ID, reminderTypes[days], reminderDate.Format("2006-01-02"))
					if err != nil {
						tx.Rollback()
						log.Println("Error inserting reminder:", err)
						return
					}
					generatedCount++
				}
			}
		}
	}

	tx.Commit()
	log.Printf("Generated %d reminders for %d contracts\n", generatedCount, len(contracts))
}

func batchGenerateBillsInternal() {
	tx, err := config.DB.Begin()
	if err != nil {
		log.Println("Error starting transaction:", err)
		return
	}

	rows, err := tx.Query(`
		SELECT c.id, c.room_id, c.tenant_id, c.monthly_rent, c.payment_cycle, c.start_date
		FROM contracts c
		WHERE c.status = 'active'
	`)
	if err != nil {
		tx.Rollback()
		log.Println("Error querying contracts:", err)
		return
	}
	defer rows.Close()

	type activeContract struct {
		ID           int
		RoomID       int
		TenantID     int
		MonthlyRent  float64
		PaymentCycle string
		StartDate    time.Time
	}

	var contracts []activeContract
	for rows.Next() {
		var ac activeContract
		err := rows.Scan(&ac.ID, &ac.RoomID, &ac.TenantID, &ac.MonthlyRent, &ac.PaymentCycle, &ac.StartDate)
		if err != nil {
			tx.Rollback()
			log.Println("Error scanning contract:", err)
			return
		}
		contracts = append(contracts, ac)
	}

	cycleMonths := map[string]int{
		"monthly":     1,
		"quarterly":   3,
		"half_yearly": 6,
		"yearly":      12,
	}

	generatedCount := 0
	today := time.Now()
	for _, ac := range contracts {
		var lastBillingEnd time.Time
		err := tx.QueryRow(`
			SELECT billing_period_end 
			FROM bills 
			WHERE contract_id = $1 
			ORDER BY billing_period_end DESC 
			LIMIT 1
		`, ac.ID).Scan(&lastBillingEnd)

		var periodStart time.Time
		if err != nil {
			periodStart = ac.StartDate
		} else {
			periodStart = lastBillingEnd.AddDate(0, 0, 1)
		}

		months := cycleMonths[ac.PaymentCycle]
		if months == 0 {
			months = 1
		}
		periodEnd := periodStart.AddDate(0, months, -1)

		if periodStart.After(today) {
			continue
		}

		var existingCount int
		err = tx.QueryRow(`
			SELECT COUNT(*) FROM bills 
			WHERE contract_id = $1 
			AND billing_period_start = $2
		`, ac.ID, periodStart.Format("2006-01-02")).Scan(&existingCount)
		if err != nil {
			tx.Rollback()
			log.Println("Error checking existing bills:", err)
			return
		}
		if existingCount > 0 {
			continue
		}

		propertyFee, err := calculatePropertyFee(ac.RoomID)
		if err != nil {
			propertyFee = 0
		}

		rentAmount := ac.MonthlyRent * float64(months)
		totalAmount := rentAmount + propertyFee

		dueDate := periodStart.AddDate(0, 0, 7)
		billNumber := "BL" + time.Now().Format("20060102150405") + strconv.Itoa(ac.ID)

		_, err = tx.Exec(`
			INSERT INTO bills (
				room_id, tenant_id, contract_id, bill_number,
				billing_period_start, billing_period_end, due_date,
				rent_amount, water_amount, water_usage,
				electricity_amount, electricity_usage, property_fee,
				late_fee, total_amount, paid_amount, status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0, 0, 0, 0, $9, 0, $10, 0, 'pending')
		`, ac.RoomID, ac.TenantID, ac.ID, billNumber,
			periodStart.Format("2006-01-02"), periodEnd.Format("2006-01-02"),
			dueDate.Format("2006-01-02"), rentAmount, propertyFee, totalAmount)
		if err != nil {
			tx.Rollback()
			log.Println("Error inserting bill:", err)
			return
		}
		generatedCount++
	}

	tx.Commit()
	log.Printf("Generated %d bills for %d contracts\n", generatedCount, len(contracts))
}
