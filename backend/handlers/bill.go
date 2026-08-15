package handlers

import (
	"net/http"
	"rent-manage/config"
	"rent-manage/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	LateFeeRate = 0.005
	LateFeeCap  = 0.3
)

func calculateLateFee(dueDate string, totalAmount, paidAmount float64) float64 {
	due, err := ParseBillDate(dueDate)
	if err != nil {
		return 0
	}
	return CalculateLateFeeAt(due, time.Now(), totalAmount, paidAmount)
}

func calculateUtilityBill(usage float64, utilityType string) (float64, error) {
	rows, err := config.DB.Query(`
		SELECT min_usage, COALESCE(max_usage, 0), price_per_unit
		FROM utility_pricing WHERE type = $1 ORDER BY tier
	`, utilityType)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var total float64
	for rows.Next() {
		var minUsage, maxUsage, pricePerUnit float64
		err := rows.Scan(&minUsage, &maxUsage, &pricePerUnit)
		if err != nil {
			return 0, err
		}
		if usage <= minUsage {
			continue
		}
		usageInTier := UsageInTier(usage, minUsage, maxUsage)
		total += usageInTier * pricePerUnit
	}
	return total, nil
}

func calculatePropertyFee(roomID int) (float64, error) {
	var roomArea, totalArea float64
	var propertyFeeTotal float64

	err := config.DB.QueryRow(`
		SELECT r.area, p.total_area, p.property_fee_total
		FROM rooms r
		JOIN properties p ON r.property_id = p.id
		WHERE r.id = $1
	`, roomID).Scan(&roomArea, &totalArea, &propertyFeeTotal)
	if err != nil {
		return 0, err
	}

	if totalArea <= 0 {
		return 0, nil
	}

	return propertyFeeTotal * (roomArea / totalArea), nil
}

func GetBills(c *gin.Context) {
	status := c.Query("status")

	_, err := config.DB.Exec(`
		UPDATE bills SET late_fee = CASE
			WHEN status IN ('pending', 'overdue', 'partial_paid') 
			THEN LEAST(
				GREATEST(0, (total_amount - paid_amount) * $1 * GREATEST(0, 
					(CURRENT_DATE - due_date)::integer
				)),
				(total_amount - paid_amount) * $2
			)
			ELSE late_fee
		END,
		status = CASE
			WHEN status IN ('pending', 'partial_paid') 
			AND due_date < CURRENT_DATE 
			AND paid_amount < total_amount THEN 'overdue'::bill_status
			ELSE status
		END
	`, LateFeeRate, LateFeeCap)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	query := `
		SELECT b.id, b.room_id, b.tenant_id, b.contract_id, b.bill_number,
		       b.billing_period_start, b.billing_period_end, b.due_date,
		       b.rent_amount, b.water_amount, b.water_usage,
		       b.electricity_amount, b.electricity_usage, b.property_fee,
		       b.late_fee, b.total_amount, b.paid_amount, b.status,
		       b.created_at, b.updated_at, r.room_number, t.name as tenant_name
		FROM bills b
		LEFT JOIN rooms r ON b.room_id = r.id
		LEFT JOIN tenants t ON b.tenant_id = t.id
	`
	var args []interface{}
	if status != "" {
		query += " WHERE b.status = $1"
		args = append(args, status)
	}
	query += " ORDER BY b.due_date DESC"

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var bills []models.Bill
	for rows.Next() {
		var b models.Bill
		err := rows.Scan(&b.ID, &b.RoomID, &b.TenantID, &b.ContractID, &b.BillNumber,
			&b.BillingPeriodStart, &b.BillingPeriodEnd, &b.DueDate,
			&b.RentAmount, &b.WaterAmount, &b.WaterUsage,
			&b.ElectricityAmount, &b.ElectricityUsage, &b.PropertyFee,
			&b.LateFee, &b.TotalAmount, &b.PaidAmount, &b.Status,
			&b.CreatedAt, &b.UpdatedAt, &b.RoomNumber, &b.TenantName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		b.RemainingAmount = b.TotalAmount - b.PaidAmount

		dueDate, _ := time.Parse("2006-01-02", b.DueDate)
		if b.Status == "pending" || b.Status == "overdue" || b.Status == "partial_paid" {
			b.DaysOverdue = int(time.Since(dueDate).Hours() / 24)
		}

		bills = append(bills, b)
	}

	c.JSON(http.StatusOK, bills)
}

type GenerateBillRequest struct {
	RoomID               int    `json:"room_id"`
	ContractID           int    `json:"contract_id"`
	BillingPeriodStart   string `json:"billing_period_start"`
	BillingPeriodEnd     string `json:"billing_period_end"`
	DueDate              string `json:"due_date"`
	WaterUsage           float64 `json:"water_usage"`
	ElectricityUsage     float64 `json:"electricity_usage"`
}

func GenerateBill(c *gin.Context) {
	var req GenerateBillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var tenantID int
	var monthlyRent float64
	err := config.DB.QueryRow(`
		SELECT c.tenant_id, c.monthly_rent
		FROM contracts c WHERE c.id = $1
	`, req.ContractID).Scan(&tenantID, &monthlyRent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	waterAmount, err := calculateUtilityBill(req.WaterUsage, "water")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "计算水费失败: " + err.Error()})
		return
	}

	electricityAmount, err := calculateUtilityBill(req.ElectricityUsage, "electricity")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "计算电费失败: " + err.Error()})
		return
	}

	propertyFee, err := calculatePropertyFee(req.RoomID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "计算物业费失败: " + err.Error()})
		return
	}

	startDate, _ := time.Parse("2006-01-02", req.BillingPeriodStart)
	endDate, _ := time.Parse("2006-01-02", req.BillingPeriodEnd)
	daysInPeriod := endDate.Sub(startDate).Hours() / 24
	rentAmount := ProrateByDays(monthlyRent, daysInPeriod)
	propertyFee = ProrateByDays(propertyFee, daysInPeriod)

	totalAmount := rentAmount + waterAmount + electricityAmount + propertyFee

	billNumber := "BL" + time.Now().Format("20060102150405")

	var billID int
	err = config.DB.QueryRow(`
		INSERT INTO bills (room_id, tenant_id, contract_id, bill_number,
		                  billing_period_start, billing_period_end, due_date,
		                  rent_amount, water_amount, water_usage,
		                  electricity_amount, electricity_usage, property_fee,
		                  late_fee, total_amount, paid_amount, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, 0, $14, 0, 'pending')
		RETURNING id
	`, req.RoomID, tenantID, req.ContractID, billNumber,
		req.BillingPeriodStart, req.BillingPeriodEnd, req.DueDate,
		rentAmount, waterAmount, req.WaterUsage,
		electricityAmount, req.ElectricityUsage, propertyFee, totalAmount).
		Scan(&billID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	_, err = config.DB.Exec(`
		UPDATE rooms SET last_water_reading = last_water_reading + $1,
		                last_electricity_reading = last_electricity_reading + $2
		WHERE id = $3
	`, req.WaterUsage, req.ElectricityUsage, req.RoomID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新水电表读数失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":                 billID,
		"bill_number":        billNumber,
		"rent_amount":        rentAmount,
		"water_amount":       waterAmount,
		"electricity_amount": electricityAmount,
		"property_fee":       propertyFee,
		"total_amount":       totalAmount,
	})
}

func CreateBill(c *gin.Context) {
	var bill models.Bill
	if err := c.ShouldBindJSON(&bill); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bill.BillNumber = "BL" + time.Now().Format("20060102150405")
	bill.TotalAmount = bill.RentAmount + bill.WaterAmount + bill.ElectricityAmount + bill.PropertyFee + bill.LateFee
	bill.PaidAmount = 0
	bill.Status = "pending"

	err := config.DB.QueryRow(`
		INSERT INTO bills (room_id, tenant_id, contract_id, bill_number,
		                  billing_period_start, billing_period_end, due_date,
		                  rent_amount, water_amount, water_usage,
		                  electricity_amount, electricity_usage, property_fee,
		                  late_fee, total_amount, paid_amount, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id, created_at, updated_at
	`, bill.RoomID, bill.TenantID, bill.ContractID, bill.BillNumber,
		bill.BillingPeriodStart, bill.BillingPeriodEnd, bill.DueDate,
		bill.RentAmount, bill.WaterAmount, bill.WaterUsage,
		bill.ElectricityAmount, bill.ElectricityUsage, bill.PropertyFee,
		bill.LateFee, bill.TotalAmount, bill.PaidAmount, bill.Status).
		Scan(&bill.ID, &bill.CreatedAt, &bill.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, bill)
}

func PayBill(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var payment models.BillPayment
	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var totalPaid, totalAmount, lateFee float64
	var currentStatus string
	err = tx.QueryRow(`
		SELECT paid_amount, total_amount, status, late_fee FROM bills WHERE id = $1
	`, id).Scan(&totalPaid, &totalAmount, &currentStatus, &lateFee)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	dueDate, _ := time.Parse("2006-01-02", "2026-01-01")
	var billDueDate string
	tx.QueryRow("SELECT due_date FROM bills WHERE id = $1", id).Scan(&billDueDate)
	dueDate, _ = time.Parse("2006-01-02", billDueDate)
	daysOverdue := int(time.Since(dueDate).Hours() / 24)
	if daysOverdue > 0 && currentStatus != "paid" {
		remaining := totalAmount - totalPaid
		calculatedLateFee := remaining * LateFeeRate * float64(daysOverdue)
		maxLateFee := remaining * LateFeeCap
		if calculatedLateFee > maxLateFee {
			lateFee = maxLateFee
		} else {
			lateFee = calculatedLateFee
		}
		_, err = tx.Exec("UPDATE bills SET late_fee = $1, total_amount = $2 + rent_amount + water_amount + electricity_amount + property_fee WHERE id = $3",
			lateFee, lateFee, id)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	_, err = tx.Exec(`
		INSERT INTO bill_payments (bill_id, amount, payment_method, payment_note)
		VALUES ($1, $2, $3, $4)
	`, id, payment.Amount, payment.PaymentMethod, payment.PaymentNote)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var newTotalPaid, newTotalAmount float64
	err = tx.QueryRow(`
		UPDATE bills SET paid_amount = paid_amount + $1 WHERE id = $2
		RETURNING paid_amount, total_amount
	`, payment.Amount, id).Scan(&newTotalPaid, &newTotalAmount)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var newStatus string
	if newTotalPaid >= newTotalAmount {
		newStatus = "paid"
	} else if newTotalPaid > 0 {
		newStatus = "partial_paid"
	}
	if newStatus != "" {
		_, err = tx.Exec("UPDATE bills SET status = $1 WHERE id = $2", newStatus, id)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": "支付成功"})
}

func GetBillPayments(c *gin.Context) {
	billID, _ := strconv.Atoi(c.Param("id"))
	rows, err := config.DB.Query(`
		SELECT id, bill_id, amount, payment_method, payment_note, paid_at
		FROM bill_payments WHERE bill_id = $1 ORDER BY paid_at DESC
	`, billID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var payments []models.BillPayment
	for rows.Next() {
		var p models.BillPayment
		err := rows.Scan(&p.ID, &p.BillID, &p.Amount, &p.PaymentMethod, &p.PaymentNote, &p.PaidAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		payments = append(payments, p)
	}

	c.JSON(http.StatusOK, payments)
}
