package config

// HR is what looking after staff adds: how days of work are counted and what the state asks for.
type HR struct {
	Positions    []string  `json:"positions"`
	Teams        []string  `json:"teams"`
	StandardDays float64   `json:"standardDays"` // days of work of a full month; zero: every day of the month that is not a rest day
	RestDays     []float64 `json:"restDays"`     // of the week, Sunday is 0
	Holidays     []Holiday `json:"holidays"`
	DayHours     float64   `json:"dayHours"`
	Grace        float64   `json:"grace"`        // minutes late or early that are overlooked
	OvertimeFrom float64   `json:"overtimeFrom"` // minutes; staying on for less is no overtime
	SelfPunch    bool      `json:"selfPunch"`    // people clock in on their own phone
	Networks     []string  `json:"networks"`     // only from these internet addresses; empty: from anywhere
	ShowEarned   bool      `json:"showEarned"`   // people see their commission while the month goes on
	PayDay       float64   `json:"payDay"`       // of the next month

	OvertimePct     float64 `json:"overtimePct"`
	RestPct         float64 `json:"restPct"`
	HolidayPct      float64 `json:"holidayPct"`
	SocialPct       float64 `json:"socialPct"`
	HealthPct       float64 `json:"healthPct"`
	JobPct          float64 `json:"jobPct"`
	EmployerPct     float64 `json:"employerPct"`
	InsuranceCap    float64 `json:"insuranceCap"`
	JobCap          float64 `json:"jobCap"`
	SelfRelief      float64 `json:"selfRelief"`
	DependentRelief float64 `json:"dependentRelief"`
	FlatPct         float64 `json:"flatPct"`
	FlatFrom        float64 `json:"flatFrom"`
}
type Holiday struct {
	Day   string `json:"day"`
	Label string `json:"label"`
}

// staffDefaults are the rules in force at the end of 2026: the Labour Code, the law on personal income tax
// 109/2025/QH15 with decree 253/2026, base pay 2.530.000 (decree 161/2026) and the regional minimum of 2027.
func staffDefaults() HR {
	return HR{
		Positions: []string{"Quản lý", "Nhân viên bán hàng", "Kỹ thuật viên", "Thủ kho", "Kế toán"}, Teams: []string{}, Networks: []string{},
		StandardDays: 26, RestDays: []float64{}, DayHours: 8, Grace: 5, OvertimeFrom: 30, SelfPunch: true, ShowEarned: true, PayDay: 5,
		OvertimePct: 150, RestPct: 200, HolidayPct: 300,
		SocialPct: 8, HealthPct: 1.5, JobPct: 1, EmployerPct: 21.5, InsuranceCap: 50_600_000, JobCap: 114_000_000,
		SelfRelief: 15_500_000, DependentRelief: 6_200_000, FlatPct: 10, FlatFrom: 5_000_000,
		Holidays: []Holiday{{"2026-11-24", "Ngày Văn hóa Việt Nam"}, {"2027-01-01", "Tết Dương lịch"},
			{"2027-02-04", "Tết Nguyên đán"}, {"2027-02-05", "Tết Nguyên đán"}, {"2027-02-06", "Tết Nguyên đán"}, {"2027-02-07", "Tết Nguyên đán"}, {"2027-02-08", "Tết Nguyên đán"},
			{"2027-04-16", "Giỗ Tổ Hùng Vương"}, {"2027-04-30", "Ngày Chiến thắng"}, {"2027-05-01", "Quốc tế Lao động"}, {"2027-07-27", "Ngày Thương binh, Liệt sĩ"},
			{"2027-09-02", "Quốc khánh"}, {"2027-09-03", "Quốc khánh"}, {"2027-11-24", "Ngày Văn hóa Việt Nam"}},
	}
}
