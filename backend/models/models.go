package models

import (
	"time"
)

type Property struct {
	ID              int       `json:"id"`
	Name            string    `json:"name"`
	Address         string    `json:"address"`
	TotalArea       float64   `json:"total_area"`
	PropertyFeeTotal float64  `json:"property_fee_total"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Room struct {
	ID                    int       `json:"id"`
	PropertyID            int       `json:"property_id"`
	RoomNumber            string    `json:"room_number"`
	Area                  float64   `json:"area"`
	Orientation           string    `json:"orientation"`
	HasPrivateBathroom    bool      `json:"has_private_bathroom"`
	FurnitureList         string    `json:"furniture_list"`
	BaseMonthlyRent       float64   `json:"base_monthly_rent"`
	Status                string    `json:"status"`
	CurrentTenantID       *int      `json:"current_tenant_id"`
	CurrentTenantName     *string   `json:"current_tenant_name,omitempty"`
	LastWaterReading      float64   `json:"last_water_reading"`
	LastElectricityReading float64  `json:"last_electricity_reading"`
	PropertyName          string    `json:"property_name,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type Tenant struct {
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	IDCard           string    `json:"id_card"`
	Phone            string    `json:"phone"`
	EmergencyContact string    `json:"emergency_contact"`
	EmergencyPhone   string    `json:"emergency_phone"`
	WorkUnit         string    `json:"work_unit"`
	CurrentRoomID    *int      `json:"current_room_id,omitempty"`
	CurrentRoomNumber *string   `json:"current_room_number,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Contract struct {
	ID                    int       `json:"id"`
	RoomID                int       `json:"room_id"`
	TenantID              int       `json:"tenant_id"`
	PreviousContractID    *int      `json:"previous_contract_id"`
	ContractNumber        string    `json:"contract_number"`
	StartDate             string    `json:"start_date"`
	EndDate               string    `json:"end_date"`
	MonthlyRent           float64   `json:"monthly_rent"`
	DepositAmount         float64   `json:"deposit_amount"`
	PaymentCycle          string    `json:"payment_cycle"`
	DepositType           string    `json:"deposit_type"`
	Status                string    `json:"status"`
	SignedAt              *time.Time `json:"signed_at"`
	DepositReturned       float64   `json:"deposit_returned"`
	DepositDeductionReason string    `json:"deposit_deduction_reason"`
	RoomNumber            string    `json:"room_number,omitempty"`
	TenantName            string    `json:"tenant_name,omitempty"`
	DaysUntilExpiration   int       `json:"days_until_expiration,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type Bill struct {
	ID                  int       `json:"id"`
	RoomID              int       `json:"room_id"`
	TenantID            int       `json:"tenant_id"`
	ContractID          int       `json:"contract_id"`
	BillNumber          string    `json:"bill_number"`
	BillingPeriodStart  string    `json:"billing_period_start"`
	BillingPeriodEnd    string    `json:"billing_period_end"`
	DueDate             string    `json:"due_date"`
	RentAmount          float64   `json:"rent_amount"`
	WaterAmount         float64   `json:"water_amount"`
	WaterUsage          float64   `json:"water_usage"`
	ElectricityAmount   float64   `json:"electricity_amount"`
	ElectricityUsage    float64   `json:"electricity_usage"`
	PropertyFee         float64   `json:"property_fee"`
	LateFee             float64   `json:"late_fee"`
	TotalAmount         float64   `json:"total_amount"`
	PaidAmount          float64   `json:"paid_amount"`
	RemainingAmount     float64   `json:"remaining_amount"`
	Status              string    `json:"status"`
	RoomNumber          string    `json:"room_number,omitempty"`
	TenantName          string    `json:"tenant_name,omitempty"`
	DaysOverdue         int       `json:"days_overdue,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type BillPayment struct {
	ID            int       `json:"id"`
	BillID        int       `json:"bill_id"`
	Amount        float64   `json:"amount"`
	PaymentMethod string    `json:"payment_method"`
	PaymentNote   string    `json:"payment_note"`
	PaidAt        time.Time `json:"paid_at"`
}

type Expense struct {
	ID          int       `json:"id"`
	PropertyID  *int      `json:"property_id"`
	RoomID      *int      `json:"room_id"`
	Category    string    `json:"category"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	ExpenseDate string    `json:"expense_date"`
	CreatedAt   time.Time `json:"created_at"`
}

type RepairTicket struct {
	ID          int       `json:"id"`
	RoomID      int       `json:"room_id"`
	TenantID    int       `json:"tenant_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	RepairCost  *float64  `json:"repair_cost"`
	ChargeTenant bool     `json:"charge_tenant"`
	AssignedTo  string    `json:"assigned_to"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	CompletedAt *time.Time `json:"completed_at"`
	RoomNumber  string    `json:"room_number,omitempty"`
	TenantName  string    `json:"tenant_name,omitempty"`
	Photos      []string  `json:"photos,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Statistics struct {
	TotalIncome     float64 `json:"total_income"`
	TotalExpenses   float64 `json:"total_expenses"`
	NetIncome       float64 `json:"net_income"`
	VacancyRate     float64 `json:"vacancy_rate"`
	AverageRent     float64 `json:"average_rent"`
	RentCollectionRate float64 `json:"rent_collection_rate"`
	TotalRooms      int     `json:"total_rooms"`
	VacantRooms     int     `json:"vacant_rooms"`
	RentedRooms     int     `json:"rented_rooms"`
}

type MonthlyData struct {
	Month   string  `json:"month"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

type ContractReminder struct {
	ID             int       `json:"id"`
	ContractID     int       `json:"contract_id"`
	ReminderType   string    `json:"reminder_type"`
	ReminderDate   string    `json:"reminder_date"`
	IsRead         bool      `json:"is_read"`
	IsSent         bool      `json:"is_sent"`
	ContractNumber string    `json:"contract_number,omitempty"`
	RoomNumber     string    `json:"room_number,omitempty"`
	TenantName     string    `json:"tenant_name,omitempty"`
	EndDate        string    `json:"end_date,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type SettlementRecord struct {
	ID                  int       `json:"id"`
	ContractID          int       `json:"contract_id"`
	RoomID              int       `json:"room_id"`
	TenantID            int       `json:"tenant_id"`
	SettlementDate      string    `json:"settlement_date"`
	CheckOutDate        string    `json:"check_out_date"`
	DepositAmount       float64   `json:"deposit_amount"`
	UnpaidBills         float64   `json:"unpaid_bills"`
	DamageCompensation  float64   `json:"damage_compensation"`
	RepairCosts         float64   `json:"repair_costs"`
	RefundAmount        float64   `json:"refund_amount"`
	Remarks             string    `json:"remarks"`
	ContractNumber      string    `json:"contract_number,omitempty"`
	RoomNumber          string    `json:"room_number,omitempty"`
	TenantName          string    `json:"tenant_name,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

type ContractChain struct {
	ID             int     `json:"id"`
	ContractNumber string  `json:"contract_number"`
	StartDate      string  `json:"start_date"`
	EndDate        string  `json:"end_date"`
	MonthlyRent    float64 `json:"monthly_rent"`
	DepositAmount  float64 `json:"deposit_amount"`
	Status         string  `json:"status"`
	IsCurrent      bool    `json:"is_current"`
}

type RenewContractRequest struct {
	OriginalContractID int     `json:"original_contract_id"`
	StartDate          string  `json:"start_date"`
	EndDate            string  `json:"end_date"`
	MonthlyRent        float64 `json:"monthly_rent"`
	DepositAmount      float64 `json:"deposit_amount"`
	PaymentCycle       string  `json:"payment_cycle"`
}

type SettleContractRequest struct {
	ContractID         int     `json:"contract_id"`
	CheckOutDate       string  `json:"check_out_date"`
	DamageCompensation float64 `json:"damage_compensation"`
	Remarks            string  `json:"remarks"`
}

type SettleCalculationResponse struct {
	DepositAmount      float64 `json:"deposit_amount"`
	UnpaidBills         float64 `json:"unpaid_bills"`
	DamageCompensation  float64 `json:"damage_compensation"`
	RepairCosts         float64 `json:"repair_costs"`
	RefundAmount        float64 `json:"refund_amount"`
}
