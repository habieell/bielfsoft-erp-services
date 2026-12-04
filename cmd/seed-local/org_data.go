package main

type OfficeData struct {
	Slug       string
	Name       string
	OfficeType string
	Phone      string
	Email      string
	City       string
	Province   string
	Street     string
	SubDist    string
	Village    string
	PostalCode string
	HRSlug     string
	FinSlug    string
}

type DepartmentData struct {
	Slug           string
	Name           string
	DirectorSlug   string
	ManagerSlug    string
	SupervisorSlug string
}

type WorkScheduleData struct {
	Slug string
	Name string
	Days []struct {
		Weekday   string
		StartTime string
		EndTime   string
		MaxLate   int
	}
}

type ComponentTypeData struct {
	Code         string
	Name         string
	GroupCode    string
	DisplayGroup string
	Order        int
	DefaultAmt   float64
	CalcBasis    string
	IsAddition   bool
	Taxable      bool
}

func enterpriseOffices() []OfficeData {
	return []OfficeData{
		{
			Slug:       "jakarta",
			Name:       "Head Office Jakarta (SCBD Tower)",
			OfficeType: "head_office",
			Phone:      "021-5150888",
			Email:      "hq.jakarta@jkerp.com",
			City:       "Jakarta Selatan",
			Province:   "DKI Jakarta",
			Street:     "District 8 SCBD Lot 28, Jl. Jend. Sudirman Kav. 52-53",
			SubDist:    "Kebayoran Baru",
			Village:    "Senayan",
			PostalCode: "12190",
			HRSlug:     "hr",
			FinSlug:    "finance",
		},
		{
			Slug:       "surabaya",
			Name:       "East Java Regional Hub Surabaya",
			OfficeType: "branch",
			Phone:      "031-5310999",
			Email:      "hub.surabaya@jkerp.com",
			City:       "Surabaya",
			Province:   "Jawa Timur",
			Street:     "Pakuwon Center Lt. 15, Jl. Embong Malang No. 1-5",
			SubDist:    "Genteng",
			Village:    "Kedungdoro",
			PostalCode: "60261",
			HRSlug:     "dewi.lestari",
			FinSlug:    "siti.aminah",
		},
		{
			Slug:       "bandung",
			Name:       "R&D & Engineering Center Bandung",
			OfficeType: "branch",
			Phone:      "022-4200777",
			Email:      "rnd.bandung@jkerp.com",
			City:       "Bandung",
			Province:   "Jawa Barat",
			Street:     "Menara Asia Afrika Lt. 9, Jl. Asia Afrika No. 133-137",
			SubDist:    "Sumur Bandung",
			Village:    "Kb. Pisang",
			PostalCode: "40112",
			HRSlug:     "fitri.handayani",
			FinSlug:    "fajar.hidayat",
		},
		{
			Slug:       "medan",
			Name:       "Sumatera Distribution & Fulfillment Medan",
			OfficeType: "branch",
			Phone:      "061-4510666",
			Email:      "ops.medan@jkerp.com",
			City:       "Medan",
			Province:   "Sumatera Utara",
			Street:     "Podomoro City Deli Medan Tower Lt. 11, Jl. Putri Hijau No. 1",
			SubDist:    "Medan Barat",
			Village:    "Kesawan",
			PostalCode: "20111",
			HRSlug:     "dimas.setiawan",
			FinSlug:    "gilang.ramadhan",
		},
	}
}

// 11 Enterprise Divisions with complete 3-tier approval hierarchy (Director -> Manager -> Supervisor)
func enterpriseDepartments() []DepartmentData {
	return []DepartmentData{
		{
			Slug:           "executive",
			Name:           "Board of Directors & Corporate Strategy",
			DirectorSlug:   "owner",
			ManagerSlug:    "other",
			SupervisorSlug: "hendra.wijaya",
		},
		{
			Slug:           "hr",
			Name:           "People, Culture & Talent Management (HR)",
			DirectorSlug:   "hr",
			ManagerSlug:    "dewi.lestari",
			SupervisorSlug: "fitri.handayani",
		},
		{
			Slug:           "finance",
			Name:           "Corporate Finance, Tax & Treasury",
			DirectorSlug:   "finance",
			ManagerSlug:    "siti.aminah",
			SupervisorSlug: "fajar.hidayat",
		},
		{
			Slug:           "engineering",
			Name:           "Software Engineering & Cloud Architecture",
			DirectorSlug:   "other",
			ManagerSlug:    "manager",
			SupervisorSlug: "nadia.utami",
		},
		{
			Slug:           "cybersec",
			Name:           "IT Infrastructure, DevSecOps & Data",
			DirectorSlug:   "other",
			ManagerSlug:    "admin",
			SupervisorSlug: "bagus.tri",
		},
		{
			Slug:           "product",
			Name:           "Product Management & Experience Design",
			DirectorSlug:   "other",
			ManagerSlug:    "arief.wicaksono",
			SupervisorSlug: "clarissa.putri",
		},
		{
			Slug:           "sales",
			Name:           "Enterprise Sales & Commercial Partnership",
			DirectorSlug:   "surya.saputra",
			ManagerSlug:    "donny.damara",
			SupervisorSlug: "citra.kirana",
		},
		{
			Slug:           "marketing",
			Name:           "Brand, Performance Marketing & Growth",
			DirectorSlug:   "surya.saputra",
			ManagerSlug:    "rio.febrian",
			SupervisorSlug: "chelsea.olivia",
		},
		{
			Slug:           "scm",
			Name:           "Supply Chain, Procurement & Inventory",
			DirectorSlug:   "finance",
			ManagerSlug:    "vina.panduwinata",
			SupervisorSlug: "cecep.arif",
		},
		{
			Slug:           "operations",
			Name:           "Customer Success & Regional Operations",
			DirectorSlug:   "other",
			ManagerSlug:    "lukman.sardi",
			SupervisorSlug: "tari.anggraeni",
		},
		{
			Slug:           "ga",
			Name:           "General Affair, Facility & Fleet Management",
			DirectorSlug:   "hr",
			ManagerSlug:    "doni.tata",
			SupervisorSlug: "yayan.ruhian",
		},
	}
}

func enterpriseSchedules() []WorkScheduleData {
	return []WorkScheduleData{
		{
			Slug: "standard",
			Name: "Regular Corporate Hours (Senin-Jumat 08:00-17:00)",
			Days: []struct {
				Weekday   string
				StartTime string
				EndTime   string
				MaxLate   int
			}{
				{"MON", "08:00", "17:00", 15},
				{"TUE", "08:00", "17:00", 15},
				{"WED", "08:00", "17:00", 15},
				{"THU", "08:00", "17:00", 15},
				{"FRI", "08:00", "17:00", 15},
			},
		},
		{
			Slug: "engineering-core",
			Name: "Engineering & R&D Core Hours (Senin-Jumat 09:00-18:00)",
			Days: []struct {
				Weekday   string
				StartTime string
				EndTime   string
				MaxLate   int
			}{
				{"MON", "09:00", "18:00", 30},
				{"TUE", "09:00", "18:00", 30},
				{"WED", "09:00", "18:00", 30},
				{"THU", "09:00", "18:00", 30},
				{"FRI", "09:00", "18:00", 30},
			},
		},
		{
			Slug: "ops-shift",
			Name: "Operations & Support 6-Day Shift (Senin-Sabtu 08:00-16:00)",
			Days: []struct {
				Weekday   string
				StartTime string
				EndTime   string
				MaxLate   int
			}{
				{"MON", "08:00", "16:00", 10},
				{"TUE", "08:00", "16:00", 10},
				{"WED", "08:00", "16:00", 10},
				{"THU", "08:00", "16:00", 10},
				{"FRI", "08:00", "16:00", 10},
				{"SAT", "08:00", "14:00", 10},
			},
		},
	}
}

func enterpriseSalaryComponents() []ComponentTypeData {
	return []ComponentTypeData{
		{"GAJI_POKOK", "Gaji Pokok (Base Salary)", "EARNINGS", "Pendapatan Tetap", 1, 10000000, "MONTHLY", true, true},
		{"TUNJANGAN_JABATAN", "Tunjangan Jabatan & Struktural", "EARNINGS", "Pendapatan Tetap", 2, 2500000, "MONTHLY", true, true},
		{"TUNJANGAN_KEAHLIAN", "Tunjangan Profesi & Sertifikasi", "EARNINGS", "Pendapatan Tetap", 3, 1500000, "MONTHLY", true, true},
		{"TUNJANGAN_MAKAN", "Tunjangan Makan Harian", "ALLOWANCE", "Tunjangan Operasional", 4, 1500000, "MONTHLY", true, true},
		{"TUNJANGAN_TRANSPORT", "Tunjangan Transport & Komunikasi", "ALLOWANCE", "Tunjangan Operasional", 5, 1200000, "MONTHLY", true, true},
		{"BPJS_KES_EMP", "Potongan BPJS Kesehatan (1%)", "DEDUCTION", "Potongan Wajib", 6, 150000, "MONTHLY", false, false},
		{"BPJS_TK_EMP", "Potongan BPJS Ketenagakerjaan JHT/JP (3%)", "DEDUCTION", "Potongan Wajib", 7, 300000, "MONTHLY", false, false},
	}
}
