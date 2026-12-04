package main

type EmployeeData struct {
	Slug           string
	NIP            string
	Email          string
	FirstName      string
	LastName       string
	Nickname       string
	Gender         string // "M", "F"
	BirthPlace     string
	BirthDate      string
	BloodType      string // "A", "B", "AB", "O"
	Height         int
	Weight         int
	Phone          string
	EmergencyPhone string
	Role           string // "OWNER", "ADMIN", "HR", "FINANCE", "EMPLOYEE"
	OfficeSlug     string // "jakarta", "surabaya", "bandung", "medan"
	DeptSlug       string // "executive", "hr", "finance", "engineering", "cybersec", "product", "sales", "marketing", "scm", "operations", "ga"
	Level          string // "OWNER", "DIRECTOR", "MANAGER", "SUPERVISOR", "STAFF"
	Position       string
	ScheduleSlug   string // "standard", "engineering-core", "ops-shift"
	MaritalStatus  string // "SINGLE", "MARRIED"
	TaxStatus      string // "TK/0", "TK/1", "K/0", "K/1", "K/2", "K/3"
	FamilyRelation string // "SPOUSE", "PARENT"
	FamilyName     string
	EduLevel       string // "BACHELOR", "MASTER", "DIPLOMA", "UPPER_SECONDARY", "VOCATIONAL"
	EduInst        string
	EduMajor       string
	EduTitle       string
	Salary         float64
	BankName       string
	BankAccount    string
	City           string
	Province       string
	Street         string
	Jobdesks       []string
}

func enterpriseEmployees() []EmployeeData {
	return []EmployeeData{
		// =========================================================================
		// 1. BOARD OF DIRECTORS & EXECUTIVE (Direksi & C-Suite)
		// =========================================================================
		{
			Slug: "owner", NIP: "JK-2020-001", Email: "owner@jkerp.com",
			FirstName: "Budi", LastName: "Santoso", Nickname: "Budi", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1978-05-15", BloodType: "O", Height: 175, Weight: 74,
			Phone: "08118001001", EmergencyPhone: "08128001002", Role: "OWNER",
			OfficeSlug: "jakarta", DeptSlug: "executive", Level: "OWNER",
			Position: "President Commissioner & Founder", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Ratnasari Santoso",
			EduLevel: "MASTER", EduInst: "Institut Teknologi Bandung", EduMajor: "Magister Administrasi Bisnis (MBA)", EduTitle: "M.B.A",
			Salary: 75000000, BankName: "BCA", BankAccount: "8830112201",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Senopati Dalam No. 42, Kebayoran Baru",
			Jobdesks: []string{
				"Menetapkan visi jangka panjang, arah strategis, dan kebijakan korporasi grup perusahaan",
				"Memimpin rapat dewan direksi dan menyetujui anggaran tahunan serta ekspansi regional",
				"Memberikan persetujuan akhir (final approval) atas kebijakan strategis lintas direktorat",
			},
		},
		{
			Slug: "other", NIP: "JK-2020-002", Email: "other@jkerp.com",
			FirstName: "Hendra", LastName: "Wijaya", Nickname: "Hendra", Gender: "M",
			BirthPlace: "Malang", BirthDate: "1982-07-04", BloodType: "B", Height: 174, Weight: 75,
			Phone: "08118001013", EmergencyPhone: "08128001014", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "executive", Level: "DIRECTOR",
			Position: "Chief Operating & Technology Officer (COO/CTO)", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Lidya Susanti",
			EduLevel: "MASTER", EduInst: "Universitas Gadjah Mada", EduMajor: "Magister Manajemen Teknologi", EduTitle: "M.M",
			Salary: 55000000, BankName: "BNI", BankAccount: "02300112207",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Kemang Raya No. 19, Bangka",
			Jobdesks: []string{
				"Mengawasi operasional Direktorat Engineering, Product, CyberSec, dan Customer Operations",
				"Menyetujui pengajuan strategis dari para Department Manager di bawah Direktorat Operasional",
				"Memastikan pencapaian SLA layanan ERP dan efisiensi operasional seluruh cabang",
			},
		},
		{
			Slug: "hendra.wijaya", NIP: "JK-2021-003", Email: "hendra.wijaya@jkerp.com",
			FirstName: "Prasetya", LastName: "Wibowo", Nickname: "Pras", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1989-02-11", BloodType: "A", Height: 171, Weight: 69,
			Phone: "08118001015", EmergencyPhone: "08128001016", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "executive", Level: "SUPERVISOR",
			Position: "Corporate Secretary & Legal Compliance Lead", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Amelia Wibowo",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Ilmu Hukum Korporasi", EduTitle: "S.H",
			Salary: 21000000, BankName: "BCA", BankAccount: "8830112251",
			City: "Jakarta Pusat", Province: "DKI Jakarta", Street: "Jl. Menteng Atas No. 14",
			Jobdesks: []string{
				"Mengelola tata kelola perusahaan (Good Corporate Governance) dan dokumen hukum perseroan",
				"Menyusun risalah rapat direksi serta kontrak kemitraan strategis",
			},
		},

		// =========================================================================
		// 2. PEOPLE, CULTURE & TALENT MANAGEMENT (HR Directorate)
		// =========================================================================
		{
			Slug: "hr", NIP: "JK-2020-004", Email: "hr@jkerp.com",
			FirstName: "Ratna", LastName: "Kusuma Sari", Nickname: "Ratna", Gender: "F",
			BirthPlace: "Yogyakarta", BirthDate: "1984-11-10", BloodType: "B", Height: 163, Weight: 54,
			Phone: "08118001005", EmergencyPhone: "08128001006", Role: "HR",
			OfficeSlug: "jakarta", DeptSlug: "hr", Level: "DIRECTOR",
			Position: "Chief People Officer (VP of HR & Culture)", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Bramantyo Wicaksono",
			EduLevel: "MASTER", EduInst: "Universitas Gadjah Mada", EduMajor: "Psikologi Industri & Organisasi", EduTitle: "M.Psi",
			Salary: 45000000, BankName: "BCA", BankAccount: "8830112203",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Bangka Raya No. 28, Mampang Prapatan",
			Jobdesks: []string{
				"Memimpin Direktorat Human Capital, kebijakan remunerasi, dan organisasi seluruh cabang",
				"Memberikan otorisasi final HR atas kontrak kerja, promosi, mutasi, cuti, dan perjalanan dinas",
				"Mengawasi kepatuhan ketenagakerjaan dan pengembangan kepemimpinan perusahaan",
			},
		},
		{
			Slug: "dewi.lestari", NIP: "JK-2021-005", Email: "dewi.lestari@jkerp.com",
			FirstName: "Dewi", LastName: "Lestari", Nickname: "Dewi", Gender: "F",
			BirthPlace: "Bandung", BirthDate: "1988-12-05", BloodType: "O", Height: 160, Weight: 52,
			Phone: "08128002001", EmergencyPhone: "08138002001", Role: "HR",
			OfficeSlug: "jakarta", DeptSlug: "hr", Level: "MANAGER",
			Position: "Human Capital Operations Manager", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Reza Gunawan",
			EduLevel: "BACHELOR", EduInst: "Universitas Padjadjaran", EduMajor: "Psikologi", EduTitle: "S.Psi",
			Salary: 25000000, BankName: "BCA", BankAccount: "8830112208",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Panglima Polim IX No. 11",
			Jobdesks: []string{
				"Mengelola operasional HRIS, evaluasi kehadiran, kuota cuti tahunan, dan hubungan industrial",
				"Meninjau dan memverifikasi pengajuan izin, cuti, serta koreksi absensi karyawan",
			},
		},
		{
			Slug: "fitri.handayani", NIP: "JK-2022-006", Email: "fitri.handayani@jkerp.com",
			FirstName: "Fitri", LastName: "Handayani", Nickname: "Fitri", Gender: "F",
			BirthPlace: "Bogor", BirthDate: "1992-06-18", BloodType: "A", Height: 158, Weight: 49,
			Phone: "08128002002", EmergencyPhone: "08138002002", Role: "HR",
			OfficeSlug: "bandung", DeptSlug: "hr", Level: "SUPERVISOR",
			Position: "Talent Acquisition & Onboarding Supervisor", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Agus Handayani",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Manajemen SDM", EduTitle: "S.E",
			Salary: 16000000, BankName: "Mandiri", BankAccount: "13700112209",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Sukajadi No. 112, Pasteur",
			Jobdesks: []string{
				"Mengelola proses rekrutmen end-to-end dan onboarding karyawan baru di R&D Bandung & Jakarta",
				"Memverifikasi kelengkapan dokumen personal (KTP, NPWP, Ijazah, Kontrak) karyawan",
			},
		},
		{
			Slug: "dimas.setiawan", NIP: "JK-2022-007", Email: "dimas.setiawan@jkerp.com",
			FirstName: "Dimas", LastName: "Setiawan", Nickname: "Dimas", Gender: "M",
			BirthPlace: "Surakarta", BirthDate: "1991-02-14", BloodType: "B", Height: 171, Weight: 67,
			Phone: "08128002003", EmergencyPhone: "08138002003", Role: "HR",
			OfficeSlug: "medan", DeptSlug: "hr", Level: "SUPERVISOR",
			Position: "Payroll, Compensation & Benefits Specialist", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/0", FamilyRelation: "SPOUSE", FamilyName: "Niken Ayu",
			EduLevel: "BACHELOR", EduInst: "Universitas Sebelas Maret", EduMajor: "Akuntansi", EduTitle: "S.E",
			Salary: 15500000, BankName: "BCA", BankAccount: "8830112210",
			City: "Medan", Province: "Sumatera Utara", Street: "Jl. Setia Budi No. 45, Medan Selayang",
			Jobdesks: []string{
				"Menghitung komponen gaji, tunjangan, potongan keterlambatan, BPJS, dan PPh 21",
				"Mengelola administrasi HR Regional Sumatera (Medan)",
			},
		},
		{
			Slug: "anisa.rahmawati", NIP: "JK-2023-008", Email: "anisa.rahmawati@jkerp.com",
			FirstName: "Anisa", LastName: "Rahmawati", Nickname: "Nisa", Gender: "F",
			BirthPlace: "Semarang", BirthDate: "1996-09-22", BloodType: "O", Height: 163, Weight: 53,
			Phone: "08128002004", EmergencyPhone: "08138002004", Role: "HR",
			OfficeSlug: "jakarta", DeptSlug: "hr", Level: "STAFF",
			Position: "People Development & Training Officer", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Rahmat Hidayat",
			EduLevel: "BACHELOR", EduInst: "Universitas Diponegoro", EduMajor: "Psikologi", EduTitle: "S.Psi",
			Salary: 10500000, BankName: "BCA", BankAccount: "8830112211",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Pejaten Barat No. 17",
			Jobdesks: []string{
				"Menyusun kurikulum pelatihan internal, evaluasi KPI semester, dan program engagement",
				"Memelihara database pendidikan dan sertifikasi karyawan",
			},
		},
		{
			Slug: "reza.pahlevi", NIP: "JK-2023-009", Email: "reza.pahlevi@jkerp.com",
			FirstName: "Reza", LastName: "Pahlevi", Nickname: "Reza", Gender: "M",
			BirthPlace: "Palembang", BirthDate: "1997-03-30", BloodType: "AB", Height: 168, Weight: 62,
			Phone: "08128002005", EmergencyPhone: "08138002005", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "hr", Level: "STAFF",
			Position: "HR Generalist & Industrial Relations Staff", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Pahlevi Alamsyah",
			EduLevel: "BACHELOR", EduInst: "Universitas Sriwijaya", EduMajor: "Ilmu Hukum", EduTitle: "S.H",
			Salary: 9500000, BankName: "BNI", BankAccount: "02300112212",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Pasar Minggu No. 45",
			Jobdesks: []string{
				"Menangani administrasi surat peringatan, kontrak PKWT/PKWTT, dan layanan kepegawaian harian",
			},
		},

		// =========================================================================
		// 3. CORPORATE FINANCE, TAX & TREASURY (Finance Directorate)
		// =========================================================================
		{
			Slug: "finance", NIP: "JK-2020-010", Email: "finance@jkerp.com",
			FirstName: "Bambang", LastName: "Pamungkas", Nickname: "Bambang", Gender: "M",
			BirthPlace: "Semarang", BirthDate: "1981-03-25", BloodType: "AB", Height: 170, Weight: 72,
			Phone: "08118001007", EmergencyPhone: "08128001008", Role: "FINANCE",
			OfficeSlug: "jakarta", DeptSlug: "finance", Level: "DIRECTOR",
			Position: "Chief Financial Officer (CFO)", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/3", FamilyRelation: "SPOUSE", FamilyName: "Sri Wahyuni",
			EduLevel: "MASTER", EduInst: "Universitas Indonesia", EduMajor: "Magister Akuntansi & Keuangan", EduTitle: "M.Ak",
			Salary: 52000000, BankName: "Mandiri", BankAccount: "13700112204",
			City: "Jakarta Pusat", Province: "DKI Jakarta", Street: "Jl. Cikini Raya No. 58, Menteng",
			Jobdesks: []string{
				"Mengendalikan arus kas korporasi, laporan laba-rugi, neraca, dan audit eksternal",
				"Mengotorisasi pencairan anggaran proyek, pembayaran vendor, dan kasbon dinas bernilai besar",
				"Membawahi Divisi Finance, Tax, Treasury, dan Supply Chain Procurement",
			},
		},
		{
			Slug: "siti.aminah", NIP: "JK-2021-011", Email: "siti.aminah@jkerp.com",
			FirstName: "Siti", LastName: "Aminah", Nickname: "Siti", Gender: "F",
			BirthPlace: "Surabaya", BirthDate: "1987-01-19", BloodType: "A", Height: 159, Weight: 55,
			Phone: "08128003001", EmergencyPhone: "08138003001", Role: "FINANCE",
			OfficeSlug: "jakarta", DeptSlug: "finance", Level: "MANAGER",
			Position: "Corporate Finance & Accounting Manager", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Ahmad Dahlan",
			EduLevel: "MASTER", EduInst: "Universitas Airlangga", EduMajor: "Magister Akuntansi", EduTitle: "M.Ak",
			Salary: 27000000, BankName: "Mandiri", BankAccount: "13700112213",
			City: "Jakarta Pusat", Province: "DKI Jakarta", Street: "Jl. Bendungan Hilir No. 88",
			Jobdesks: []string{
				"Memimpin tutup buku bulanan (monthly closing), rekonsiliasi bank, dan pelaporan keuangan",
				"Memverifikasi dan menyetujui pencairan uang muka (cash advance) serta realisasi perjalanan dinas",
			},
		},
		{
			Slug: "fajar.hidayat", NIP: "JK-2022-012", Email: "fajar.hidayat@jkerp.com",
			FirstName: "Fajar", LastName: "Hidayat", Nickname: "Fajar", Gender: "M",
			BirthPlace: "Cirebon", BirthDate: "1990-10-08", BloodType: "B", Height: 172, Weight: 71,
			Phone: "08128003002", EmergencyPhone: "08138003002", Role: "FINANCE",
			OfficeSlug: "jakarta", DeptSlug: "finance", Level: "SUPERVISOR",
			Position: "Tax Compliance & Audit Supervisor", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Wulan Dari",
			EduLevel: "BACHELOR", EduInst: "Politeknik Keuangan Negara STAN", EduMajor: "Perpajakan", EduTitle: "S.Tr.Ak",
			Salary: 17500000, BankName: "Mandiri", BankAccount: "13700112214",
			City: "Jakarta Barat", Province: "DKI Jakarta", Street: "Jl. Tanjung Duren Barat No. 20",
			Jobdesks: []string{
				"Mengelola pelaporan PPN, PPh 21/23/25/Badan, e-Faktur, dan kepatuhan perpajakan korporasi",
				"Memeriksa keabsahan bukti transaksi reimbursement dan faktur vendor",
			},
		},
		{
			Slug: "maya.safitri", NIP: "JK-2023-013", Email: "maya.safitri@jkerp.com",
			FirstName: "Maya", LastName: "Safitri", Nickname: "Maya", Gender: "F",
			BirthPlace: "Bandung", BirthDate: "1995-05-14", BloodType: "O", Height: 161, Weight: 50,
			Phone: "08128003003", EmergencyPhone: "08138003003", Role: "FINANCE",
			OfficeSlug: "jakarta", DeptSlug: "finance", Level: "STAFF",
			Position: "Account Receivable & Billing Specialist (AR)", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Deden Safitri",
			EduLevel: "BACHELOR", EduInst: "Universitas Padjadjaran", EduMajor: "Akuntansi", EduTitle: "S.Ak",
			Salary: 11000000, BankName: "BCA", BankAccount: "8830112215",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Gandaria I No. 6",
			Jobdesks: []string{
				"Menerbitkan invoice pelanggan, memantau umur piutang (AR Aging), dan rekonsiliasi pembayaran masuk",
			},
		},
		{
			Slug: "gilang.ramadhan", NIP: "JK-2023-014", Email: "gilang.ramadhan@jkerp.com",
			FirstName: "Gilang", LastName: "Ramadhan", Nickname: "Gilang", Gender: "M",
			BirthPlace: "Medan", BirthDate: "1996-08-11", BloodType: "A", Height: 175, Weight: 69,
			Phone: "08128003004", EmergencyPhone: "08138003004", Role: "FINANCE",
			OfficeSlug: "medan", DeptSlug: "finance", Level: "STAFF",
			Position: "Account Payable & Expense Verifier (AP)", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Ramadhan Siregar",
			EduLevel: "BACHELOR", EduInst: "Universitas Sumatera Utara", EduMajor: "Manajemen Keuangan", EduTitle: "S.M",
			Salary: 10500000, BankName: "Mandiri", BankAccount: "13700112216",
			City: "Medan", Province: "Sumatera Utara", Street: "Jl. Iskandar Muda No. 31, Medan Baru",
			Jobdesks: []string{
				"Memverifikasi tagihan vendor (Three-Way Matching PO/GRN/Invoice) dan klaim reimbursement",
			},
		},
		{
			Slug: "indah.permata", NIP: "JK-2024-015", Email: "indah.permata@jkerp.com",
			FirstName: "Indah", LastName: "Permata Sari", Nickname: "Indah", Gender: "F",
			BirthPlace: "Semarang", BirthDate: "1998-11-23", BloodType: "AB", Height: 157, Weight: 48,
			Phone: "08128003005", EmergencyPhone: "08138003005", Role: "FINANCE",
			OfficeSlug: "surabaya", DeptSlug: "finance", Level: "STAFF",
			Position: "Treasury, Petty Cash & Disbursement Officer", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Bambang Permata",
			EduLevel: "DIPLOMA", EduInst: "Politeknik Negeri Jakarta", EduMajor: "Perbankan & Keuangan", EduTitle: "A.Md.Ak",
			Salary: 9000000, BankName: "BRI", BankAccount: "00120112217",
			City: "Surabaya", Province: "Jawa Timur", Street: "Jl. Gubeng Kertajaya VII No. 12",
			Jobdesks: []string{
				"Mengeksekusi transfer bank harian, kas kecil (petty cash), dan mengunggah bukti bayar dinas",
			},
		},

		// =========================================================================
		// 4. SOFTWARE ENGINEERING & CLOUD ARCHITECTURE
		// =========================================================================
		{
			Slug: "manager", NIP: "JK-2021-016", Email: "manager@jkerp.com",
			FirstName: "Eko", LastName: "Prasetyo", Nickname: "Eko", Gender: "M",
			BirthPlace: "Surabaya", BirthDate: "1986-09-18", BloodType: "O", Height: 174, Weight: 70,
			Phone: "08118001009", EmergencyPhone: "08128001010", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "engineering", Level: "MANAGER",
			Position: "VP of Software Engineering", ScheduleSlug: "engineering-core",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Maya Anggraini",
			EduLevel: "BACHELOR", EduInst: "Institut Teknologi Sepuluh Nopember", EduMajor: "Teknik Informatika", EduTitle: "S.Kom",
			Salary: 36000000, BankName: "BCA", BankAccount: "8830112205",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Fatmawati Raya No. 12",
			Jobdesks: []string{
				"Memimpin seluruh squad Backend, Frontend, Mobile, dan QA di Jakarta & R&D Bandung",
				"Menyetujui pengajuan cuti, izin, lembur kompensasi, dan perjalanan dinas tim Engineering",
				"Menjaga standar arsitektur modular monolith, kualitas kode, dan reliabilitas rilis produksi",
			},
		},
		{
			Slug: "nadia.utami", NIP: "JK-2022-017", Email: "nadia.utami@jkerp.com",
			FirstName: "Nadia", LastName: "Utami", Nickname: "Nadia", Gender: "F",
			BirthPlace: "Bandung", BirthDate: "1991-07-28", BloodType: "A", Height: 164, Weight: 53,
			Phone: "08128004003", EmergencyPhone: "08138004003", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "engineering", Level: "SUPERVISOR",
			Position: "Engineering Team Lead (Frontend & Mobile)", ScheduleSlug: "engineering-core",
			MaritalStatus: "MARRIED", TaxStatus: "K/0", FamilyRelation: "SPOUSE", FamilyName: "Danang Wijaya",
			EduLevel: "BACHELOR", EduInst: "Institut Teknologi Bandung", EduMajor: "Teknik Informatika", EduTitle: "S.T",
			Salary: 24000000, BankName: "BCA", BankAccount: "8830112220",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Ir. H. Juanda (Dago) No. 142",
			Jobdesks: []string{
				"Memimpin arsitektur Next.js, desain komponen UI/UX responsif, dan performa web/mobile",
				"Melakukan code review harian dan supervisi teknis squad Frontend di Bandung & Jakarta",
			},
		},
		{
			Slug: "agus.susanto", NIP: "JK-2022-018", Email: "agus.susanto@jkerp.com",
			FirstName: "Agus", LastName: "Susanto", Nickname: "Agus", Gender: "M",
			BirthPlace: "Magelang", BirthDate: "1990-03-12", BloodType: "O", Height: 171, Weight: 68,
			Phone: "08128004001", EmergencyPhone: "08138004001", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "engineering", Level: "SUPERVISOR",
			Position: "Principal Go Backend Architect", ScheduleSlug: "engineering-core",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Nurul Aini",
			EduLevel: "BACHELOR", EduInst: "Universitas Gadjah Mada", EduMajor: "Ilmu Komputer", EduTitle: "S.Kom",
			Salary: 26000000, BankName: "BCA", BankAccount: "8830112218",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Cipete Raya No. 16",
			Jobdesks: []string{
				"Merancang skema database PostgreSQL, optimasi query, dan keamanan transaksi tinggi (row locking)",
				"Membimbing engineer backend dalam penulisan kode Go yang bersih dan teruji",
			},
		},
		{
			Slug: "employee", NIP: "JK-2023-019", Email: "employee@jkerp.com",
			FirstName: "Rizky", LastName: "Kurniawan", Nickname: "Rizky", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1994-04-12", BloodType: "A", Height: 170, Weight: 65,
			Phone: "08118001011", EmergencyPhone: "08128001012", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "engineering", Level: "STAFF",
			Position: "Senior Backend Engineer (Go & PostgreSQL)", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Kurniawan Hadi",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Ilmu Komputer", EduTitle: "S.Kom",
			Salary: 18500000, BankName: "BCA", BankAccount: "8830112206",
			City: "Jakarta Timur", Province: "DKI Jakarta", Street: "Jl. Duren Sawit Baru No. 8",
			Jobdesks: []string{
				"Mengembangkan REST API modul HRIS, Absensi, Kontrak, dan Keuangan menggunakan Go & Gin",
				"Menulis unit test dan integration test untuk memastikan akurasi logika bisnis",
			},
		},
		{
			Slug: "ilham.maulana", NIP: "JK-2023-020", Email: "ilham.maulana@jkerp.com",
			FirstName: "Ilham", LastName: "Maulana", Nickname: "Ilham", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1996-12-04", BloodType: "B", Height: 173, Weight: 64,
			Phone: "08128004002", EmergencyPhone: "08138004002", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "engineering", Level: "STAFF",
			Position: "Backend Software Engineer", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Maulana Yusuf",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Sistem Informasi", EduTitle: "S.Kom",
			Salary: 14500000, BankName: "Mandiri", BankAccount: "13700112219",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Buah Batu No. 88, Lengkong",
			Jobdesks: []string{
				"Membangun layanan mikro & modul integrasi inventori, aset, serta penjadwalan otomatis",
			},
		},
		{
			Slug: "kevin.anggara", NIP: "JK-2023-021", Email: "kevin.anggara@jkerp.com",
			FirstName: "Kevin", LastName: "Anggara", Nickname: "Kevin", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1995-01-15", BloodType: "O", Height: 176, Weight: 70,
			Phone: "08128004004", EmergencyPhone: "08138004004", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "engineering", Level: "STAFF",
			Position: "Senior Frontend Engineer (Next.js & TypeScript)", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Herman Anggara",
			EduLevel: "BACHELOR", EduInst: "Universitas Bina Nusantara", EduMajor: "Computer Science", EduTitle: "S.Kom",
			Salary: 17500000, BankName: "BCA", BankAccount: "8830112221",
			City: "Jakarta Barat", Province: "DKI Jakarta", Street: "Jl. Kemanggisan Utama No. 9",
			Jobdesks: []string{
				"Mengimplementasikan antarmuka pengguna ERP yang cepat, aksesibel, dan responsif di mobile",
			},
		},
		{
			Slug: "dian.kusuma", NIP: "JK-2024-022", Email: "dian.kusuma@jkerp.com",
			FirstName: "Dian", LastName: "Kusuma Wardani", Nickname: "Dian", Gender: "F",
			BirthPlace: "Yogyakarta", BirthDate: "1997-10-10", BloodType: "AB", Height: 161, Weight: 51,
			Phone: "08128004005", EmergencyPhone: "08138004005", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "engineering", Level: "STAFF",
			Position: "Frontend & Mobile Web Developer", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Kusuma Hadi",
			EduLevel: "BACHELOR", EduInst: "Universitas Gadjah Mada", EduMajor: "Teknologi Informasi", EduTitle: "S.Kom",
			Salary: 13000000, BankName: "BNI", BankAccount: "02300112222",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Setiabudi No. 54, Hegarmanah",
			Jobdesks: []string{
				"Membangun komponen tabel interaktif, grafik analitik, dan cetak dokumen PDF",
			},
		},
		{
			Slug: "tiara.andini", NIP: "JK-2023-023", Email: "tiara.andini@jkerp.com",
			FirstName: "Tiara", LastName: "Andini", Nickname: "Tiara", Gender: "F",
			BirthPlace: "Jember", BirthDate: "1995-09-23", BloodType: "A", Height: 165, Weight: 52,
			Phone: "08128004008", EmergencyPhone: "08138004008", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "engineering", Level: "SUPERVISOR",
			Position: "Lead QA & Test Automation Engineer", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Andini Kusuma",
			EduLevel: "BACHELOR", EduInst: "Institut Teknologi Sepuluh Nopember", EduMajor: "Sistem Informasi", EduTitle: "S.Kom",
			Salary: 17000000, BankName: "BCA", BankAccount: "8830112225",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Radio Dalam Raya No. 25",
			Jobdesks: []string{
				"Menyusun skenario pengujian otomatis E2E, uji regresi API, dan validasi keamanan RBAC",
			},
		},
		{
			Slug: "yoga.pratama", NIP: "JK-2024-024", Email: "yoga.pratama@jkerp.com",
			FirstName: "Yoga", LastName: "Pratama", Nickname: "Yoga", Gender: "M",
			BirthPlace: "Bekasi", BirthDate: "1998-06-17", BloodType: "B", Height: 169, Weight: 63,
			Phone: "08128004009", EmergencyPhone: "08138004009", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "engineering", Level: "STAFF",
			Position: "Software Quality Assurance Analyst", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Pratama Sanjaya",
			EduLevel: "BACHELOR", EduInst: "Universitas Gunadarma", EduMajor: "Teknik Informatika", EduTitle: "S.Kom",
			Salary: 10000000, BankName: "Mandiri", BankAccount: "13700112226",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Pasteur No. 29",
			Jobdesks: []string{
				"Melakukan pengujian fungsional lintas perangkat (Desktop & Mobile View) sebelum rilis",
			},
		},

		// =========================================================================
		// 5. IT INFRASTRUCTURE, DEVSECOPS & DATA
		// =========================================================================
		{
			Slug: "admin", NIP: "JK-2020-025", Email: "admin@jkerp.com",
			FirstName: "Aditya", LastName: "Pratama", Nickname: "Adit", Gender: "M",
			BirthPlace: "Bandung", BirthDate: "1987-08-20", BloodType: "A", Height: 172, Weight: 68,
			Phone: "08118001003", EmergencyPhone: "08128001004", Role: "ADMIN",
			OfficeSlug: "jakarta", DeptSlug: "cybersec", Level: "MANAGER",
			Position: "Head of IT Infrastructure, Security & ERP System", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Dina Marlina",
			EduLevel: "BACHELOR", EduInst: "Institut Teknologi Bandung", EduMajor: "Teknik Informatika", EduTitle: "S.T",
			Salary: 32000000, BankName: "Mandiri", BankAccount: "13700112202",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Tebet Barat Dalam No. 15",
			Jobdesks: []string{
				"Mengelola hak akses sistem (Super Admin), keamanan jaringan, server produksi, dan backup database",
				"Memantau audit trail (Activity Log) dan kesiapan infrastruktur di seluruh cabang",
			},
		},
		{
			Slug: "bagus.tri", NIP: "JK-2022-026", Email: "bagus.tri@jkerp.com",
			FirstName: "Bagus", LastName: "Tri Nugroho", Nickname: "Bagus", Gender: "M",
			BirthPlace: "Solo", BirthDate: "1992-04-09", BloodType: "B", Height: 174, Weight: 72,
			Phone: "08128004006", EmergencyPhone: "08138004006", Role: "ADMIN",
			OfficeSlug: "jakarta", DeptSlug: "cybersec", Level: "SUPERVISOR",
			Position: "Lead DevSecOps & Cloud Infrastructure Engineer", ScheduleSlug: "engineering-core",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Tri Astuti",
			EduLevel: "BACHELOR", EduInst: "Universitas Sebelas Maret", EduMajor: "Informatika", EduTitle: "S.Kom",
			Salary: 22000000, BankName: "Mandiri", BankAccount: "13700112223",
			City: "Jakarta Timur", Province: "DKI Jakarta", Street: "Jl. Buaran Raya No. 44",
			Jobdesks: []string{
				"Mengelola pipeline CI/CD, cluster Kubernetes, penyimpanan objek S3/MinIO, dan Redis",
			},
		},
		{
			Slug: "bayu.aji", NIP: "JK-2023-027", Email: "bayu.aji@jkerp.com",
			FirstName: "Bayu", LastName: "Aji Pratama", Nickname: "Bayu", Gender: "M",
			BirthPlace: "Semarang", BirthDate: "1994-08-30", BloodType: "O", Height: 172, Weight: 66,
			Phone: "08128004007", EmergencyPhone: "08138004007", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "cybersec", Level: "STAFF",
			Position: "Database Administrator (PostgreSQL & Data Warehouse)", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Pratama Suwandi",
			EduLevel: "BACHELOR", EduInst: "Universitas Diponegoro", EduMajor: "Informatika", EduTitle: "S.Kom",
			Salary: 15500000, BankName: "BCA", BankAccount: "8830112224",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Warung Buncit No. 91",
			Jobdesks: []string{
				"Memelihara performa query PostgreSQL, indexing, replikasi data, dan prosedur disaster recovery",
			},
		},
		{
			Slug: "angga.yunanda", NIP: "JK-2024-028", Email: "angga.yunanda@jkerp.com",
			FirstName: "Angga", LastName: "Yunanda", Nickname: "Angga", Gender: "M",
			BirthPlace: "Lombok", BirthDate: "1999-05-16", BloodType: "O", Height: 175, Weight: 67,
			Phone: "08128010001", EmergencyPhone: "08138010001", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "cybersec", Level: "STAFF",
			Position: "IT Helpdesk & Network Security Specialist", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Yunanda Nasir",
			EduLevel: "BACHELOR", EduInst: "Universitas Brawijaya", EduMajor: "Teknik Komputer", EduTitle: "S.T",
			Salary: 10000000, BankName: "BCA", BankAccount: "8830112252",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Mampang Prapatan IV No. 19",
			Jobdesks: []string{
				"Menangani dukungan perangkat kerja karyawan, konfigurasi VPN, dan keamanan endpoint",
			},
		},

		// =========================================================================
		// 6. PRODUCT MANAGEMENT & EXPERIENCE DESIGN
		// =========================================================================
		{
			Slug: "arief.wicaksono", NIP: "JK-2021-029", Email: "arief.wicaksono@jkerp.com",
			FirstName: "Arief", LastName: "Wicaksono", Nickname: "Arief", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1989-11-03", BloodType: "O", Height: 173, Weight: 74,
			Phone: "08128005001", EmergencyPhone: "08138005001", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "product", Level: "MANAGER",
			Position: "VP of Product Management", ScheduleSlug: "engineering-core",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Novianti Tri",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Sistem Informasi Bisnis", EduTitle: "S.Kom",
			Salary: 31000000, BankName: "BCA", BankAccount: "8830112227",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Senayan No. 18, Kebayoran Baru",
			Jobdesks: []string{
				"Menentukan roadmap produk JKerp (Modul HRIS, Finance, Purchasing, Inventory, dan Sales)",
				"Menyetujui spesifikasi produk (PRD) dan memprioritaskan backlog pengembangan bersama Engineering",
			},
		},
		{
			Slug: "clarissa.putri", NIP: "JK-2022-030", Email: "clarissa.putri@jkerp.com",
			FirstName: "Clarissa", LastName: "Putri", Nickname: "Clarissa", Gender: "F",
			BirthPlace: "Bandung", BirthDate: "1993-03-21", BloodType: "AB", Height: 166, Weight: 54,
			Phone: "08128005002", EmergencyPhone: "08138005002", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "product", Level: "SUPERVISOR",
			Position: "Lead Product Designer (UI/UX & Design System)", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Putri Gunawan",
			EduLevel: "BACHELOR", EduInst: "Institut Teknologi Bandung", EduMajor: "Desain Komunikasi Visual", EduTitle: "S.Ds",
			Salary: 19500000, BankName: "BCA", BankAccount: "8830112228",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Dharmawangsa X No. 7",
			Jobdesks: []string{
				"Mengelola standar Design System JKerp untuk kenyamanan pengguna Desktop maupun Mobile",
			},
		},
		{
			Slug: "taufik.hidayat", NIP: "JK-2023-031", Email: "taufik.hidayat@jkerp.com",
			FirstName: "Taufik", LastName: "Hidayat", Nickname: "Taufik", Gender: "M",
			BirthPlace: "Bandung", BirthDate: "1996-08-10", BloodType: "A", Height: 172, Weight: 67,
			Phone: "08128005003", EmergencyPhone: "08138005003", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "product", Level: "STAFF",
			Position: "UI/UX Researcher & Interaction Designer", ScheduleSlug: "engineering-core",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Hidayat Arifin",
			EduLevel: "BACHELOR", EduInst: "Universitas Telkom", EduMajor: "Desain Komunikasi Visual", EduTitle: "S.Ds",
			Salary: 12000000, BankName: "Mandiri", BankAccount: "13700112229",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Dipatiukur No. 66",
			Jobdesks: []string{
				"Melakukan usability testing dan merancang prototipe alur kerja ERP yang ringkas",
			},
		},
		{
			Slug: "amelia.zahra", NIP: "JK-2024-032", Email: "amelia.zahra@jkerp.com",
			FirstName: "Amelia", LastName: "Zahra", Nickname: "Amel", Gender: "F",
			BirthPlace: "Surabaya", BirthDate: "1997-12-01", BloodType: "B", Height: 160, Weight: 50,
			Phone: "08128005004", EmergencyPhone: "08138005004", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "product", Level: "STAFF",
			Position: "Business Analyst & Technical Writer", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Zahra Siregar",
			EduLevel: "BACHELOR", EduInst: "Universitas Airlangga", EduMajor: "Sistem Informasi", EduTitle: "S.Kom",
			Salary: 11000000, BankName: "BNI", BankAccount: "02300112230",
			City: "Jakarta Pusat", Province: "DKI Jakarta", Street: "Jl. Kramat Raya No. 49",
			Jobdesks: []string{
				"Memetakan proses bisnis akuntansi/inventori ke dalam dokumentasi teknis dan panduan pengguna",
			},
		},

		// =========================================================================
		// 7. ENTERPRISE SALES & COMMERCIAL PARTNERSHIP
		// =========================================================================
		{
			Slug: "surya.saputra", NIP: "JK-2020-033", Email: "surya.saputra@jkerp.com",
			FirstName: "Surya", LastName: "Saputra", Nickname: "Surya", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1983-04-18", BloodType: "O", Height: 178, Weight: 77,
			Phone: "08128006001", EmergencyPhone: "08138006001", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "sales", Level: "DIRECTOR",
			Position: "Chief Commercial Officer (Director of Sales & Marketing)", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Cynthia Lamusu",
			EduLevel: "MASTER", EduInst: "Universitas Prasetiya Mulya", EduMajor: "Strategic Marketing & Sales", EduTitle: "M.M",
			Salary: 48000000, BankName: "BCA", BankAccount: "8830112231",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Wijaya II No. 12, Kebayoran Baru",
			Jobdesks: []string{
				"Memimpin target pendapatan nasional (ARR), akuisisi klien korporasi, dan kemitraan strategis",
				"Membawahi Divisi Enterprise Sales dan Divisi Marketing & Growth di seluruh Indonesia",
			},
		},
		{
			Slug: "donny.damara", NIP: "JK-2021-034", Email: "donny.damara@jkerp.com",
			FirstName: "Donny", LastName: "Damara", Nickname: "Donny", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1988-10-12", BloodType: "A", Height: 177, Weight: 75,
			Phone: "08128006002", EmergencyPhone: "08138006002", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "sales", Level: "MANAGER",
			Position: "National Enterprise Sales Manager", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Rani Damara",
			EduLevel: "BACHELOR", EduInst: "Universitas Bina Nusantara", EduMajor: "International Business", EduTitle: "S.M",
			Salary: 26000000, BankName: "Mandiri", BankAccount: "13700112232",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Gandaria Tengah No. 14",
			Jobdesks: []string{
				"Mengelola pipeline penjualan B2B, negosiasi kontrak lisensi tahunan, dan target kuartalan tim sales",
			},
		},
		{
			Slug: "citra.kirana", NIP: "JK-2022-035", Email: "citra.kirana@jkerp.com",
			FirstName: "Citra", LastName: "Kirana", Nickname: "Citra", Gender: "F",
			BirthPlace: "Bogor", BirthDate: "1993-04-23", BloodType: "B", Height: 168, Weight: 53,
			Phone: "08128006003", EmergencyPhone: "08138006003", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "sales", Level: "SUPERVISOR",
			Position: "Key Account & Commercial Team Lead", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/0", FamilyRelation: "SPOUSE", FamilyName: "Rezky Aditya",
			EduLevel: "BACHELOR", EduInst: "Universitas Padjadjaran", EduMajor: "Ilmu Komunikasi", EduTitle: "S.I.Kom",
			Salary: 17000000, BankName: "BCA", BankAccount: "8830112233",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Pondok Indah No. 55",
			Jobdesks: []string{
				"Mengawasi tim Account Executive dan menjaga retensi klien enterprise utama",
			},
		},
		{
			Slug: "rendy.pangalila", NIP: "JK-2023-036", Email: "rendy.pangalila@jkerp.com",
			FirstName: "Rendy", LastName: "Pangalila", Nickname: "Rendy", Gender: "M",
			BirthPlace: "Surabaya", BirthDate: "1994-10-19", BloodType: "O", Height: 176, Weight: 73,
			Phone: "08128006004", EmergencyPhone: "08138006004", Role: "EMPLOYEE",
			OfficeSlug: "surabaya", DeptSlug: "sales", Level: "STAFF",
			Position: "Senior Regional Account Executive (Jawa Timur & Bali)", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Chelsey Frank",
			EduLevel: "BACHELOR", EduInst: "Universitas Airlangga", EduMajor: "Manajemen Pemasaran", EduTitle: "S.M",
			Salary: 13500000, BankName: "BCA", BankAccount: "8830112234",
			City: "Surabaya", Province: "Jawa Timur", Street: "Jl. Darmo Permai No. 22",
			Jobdesks: []string{
				"Melakukan presentasi solusi ERP dan ekspansi pasar korporasi wilayah Jawa Timur & Indonesia Timur",
			},
		},
		{
			Slug: "syifa.hadju", NIP: "JK-2024-037", Email: "syifa.hadju@jkerp.com",
			FirstName: "Syifa", LastName: "Hadju", Nickname: "Syifa", Gender: "F",
			BirthPlace: "Jakarta", BirthDate: "1998-07-13", BloodType: "A", Height: 163, Weight: 49,
			Phone: "08128006005", EmergencyPhone: "08138006005", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "sales", Level: "STAFF",
			Position: "Strategic Partnership & Channel Specialist", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Hadju Mulyono",
			EduLevel: "BACHELOR", EduInst: "Universitas Katolik Indonesia Atma Jaya", EduMajor: "Ilmu Komunikasi", EduTitle: "S.I.Kom",
			Salary: 11000000, BankName: "Mandiri", BankAccount: "13700112235",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Tebet Timur Dalam No. 8",
			Jobdesks: []string{
				"Membangun kemitraan dengan konsultan pajak, kantor akuntan publik, dan asosiasi industri",
			},
		},
		{
			Slug: "jefri.nichol", NIP: "JK-2024-038", Email: "jefri.nichol@jkerp.com",
			FirstName: "Jefri", LastName: "Nichol", Nickname: "Jefri", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1998-01-15", BloodType: "B", Height: 174, Weight: 68,
			Phone: "08128010002", EmergencyPhone: "08138010002", Role: "EMPLOYEE",
			OfficeSlug: "medan", DeptSlug: "sales", Level: "STAFF",
			Position: "Regional Account Executive (Sumatera)", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Nichol Tanjung",
			EduLevel: "BACHELOR", EduInst: "Universitas Sumatera Utara", EduMajor: "Ilmu Administrasi Niaga", EduTitle: "S.A.B",
			Salary: 11500000, BankName: "BNI", BankAccount: "02300112253",
			City: "Medan", Province: "Sumatera Utara", Street: "Jl. Gajah Mada No. 18, Petisah",
			Jobdesks: []string{
				"Menangani prospek korporasi perkebunan, logistik, dan manufaktur di wilayah Sumatera",
			},
		},

		// =========================================================================
		// 8. BRAND, PERFORMANCE MARKETING & GROWTH
		// =========================================================================
		{
			Slug: "rio.febrian", NIP: "JK-2021-039", Email: "rio.febrian@jkerp.com",
			FirstName: "Rio", LastName: "Febrian", Nickname: "Rio", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1988-02-25", BloodType: "B", Height: 172, Weight: 71,
			Phone: "08128007001", EmergencyPhone: "08138007001", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "marketing", Level: "MANAGER",
			Position: "Head of Marketing, Brand & Demand Generation", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Sabria Kono",
			EduLevel: "MASTER", EduInst: "Universitas Indonesia", EduMajor: "Magister Manajemen Pemasaran", EduTitle: "M.M",
			Salary: 26000000, BankName: "BCA", BankAccount: "8830112236",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Kemang Selatan No. 10",
			Jobdesks: []string{
				"Merancang strategi pemasaran B2B, konferensi industri, dan akuisisi inbound leads",
			},
		},
		{
			Slug: "chelsea.olivia", NIP: "JK-2022-040", Email: "chelsea.olivia@jkerp.com",
			FirstName: "Chelsea", LastName: "Olivia", Nickname: "Chelsea", Gender: "F",
			BirthPlace: "Bandar Lampung", BirthDate: "1992-07-29", BloodType: "O", Height: 165, Weight: 52,
			Phone: "08128007002", EmergencyPhone: "08138007002", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "marketing", Level: "SUPERVISOR",
			Position: "Performance Marketing & SEO Lead", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Glenn Alinskie",
			EduLevel: "BACHELOR", EduInst: "Universitas Bina Nusantara", EduMajor: "Marketing Communication", EduTitle: "S.I.Kom",
			Salary: 16500000, BankName: "BCA", BankAccount: "8830112237",
			City: "Jakarta Barat", Province: "DKI Jakarta", Street: "Jl. Puri Indah Raya No. 15",
			Jobdesks: []string{
				"Mengoptimalkan kampanye iklan digital (Google Ads, LinkedIn B2B) dan konversi trafik organik",
			},
		},
		{
			Slug: "aldy.maldini", NIP: "JK-2023-041", Email: "aldy.maldini@jkerp.com",
			FirstName: "Aldy", LastName: "Maldini", Nickname: "Aldy", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1997-04-14", BloodType: "A", Height: 170, Weight: 64,
			Phone: "08128007003", EmergencyPhone: "08138007003", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "marketing", Level: "STAFF",
			Position: "B2B Content Strategist & Copywriter", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Maldini Siregar",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Sastra Indonesia", EduTitle: "S.Hum",
			Salary: 10000000, BankName: "Mandiri", BankAccount: "13700112238",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Jagakarsa Raya No. 40",
			Jobdesks: []string{
				"Menyusun whitepaper ERP, studi kasus pelanggan, dan artikel edukasi bisnis",
			},
		},
		{
			Slug: "putri.marino", NIP: "JK-2023-042", Email: "putri.marino@jkerp.com",
			FirstName: "Putri", LastName: "Marino", Nickname: "Putri", Gender: "F",
			BirthPlace: "Denpasar", BirthDate: "1993-08-04", BloodType: "AB", Height: 171, Weight: 56,
			Phone: "08128007004", EmergencyPhone: "08138007004", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "marketing", Level: "STAFF",
			Position: "Public Relations & Corporate Event Specialist", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Chicco Jerikho",
			EduLevel: "BACHELOR", EduInst: "Universitas Udayana", EduMajor: "Ilmu Komunikasi", EduTitle: "S.I.Kom",
			Salary: 11500000, BankName: "BCA", BankAccount: "8830112239",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Cilandak Barat No. 27",
			Jobdesks: []string{
				"Mengelola publikasi media, webinar eksekutif, dan pameran teknologi tahunan",
			},
		},
		{
			Slug: "denny.sumargo", NIP: "JK-2024-043", Email: "denny.sumargo@jkerp.com",
			FirstName: "Denny", LastName: "Sumargo", Nickname: "Denny", Gender: "M",
			BirthPlace: "Makassar", BirthDate: "1989-10-11", BloodType: "O", Height: 182, Weight: 80,
			Phone: "08128007005", EmergencyPhone: "08138007005", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "marketing", Level: "STAFF",
			Position: "Creative Multimedia & Video Producer", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/0", FamilyRelation: "SPOUSE", FamilyName: "Olivia Allan",
			EduLevel: "BACHELOR", EduInst: "Universitas Hasanuddin", EduMajor: "Desain Grafis", EduTitle: "S.Ds",
			Salary: 12000000, BankName: "BCA", BankAccount: "8830112240",
			City: "Jakarta Barat", Province: "DKI Jakarta", Street: "Jl. Green Garden Blok A No. 12",
			Jobdesks: []string{
				"Memproduksi video demo fitur ERP dan materi visual pemasaran korporasi",
			},
		},

		// =========================================================================
		// 9. SUPPLY CHAIN, PROCUREMENT & INVENTORY
		// =========================================================================
		{
			Slug: "vina.panduwinata", NIP: "JK-2021-044", Email: "vina.panduwinata@jkerp.com",
			FirstName: "Vina", LastName: "Panduwinata", Nickname: "Vina", Gender: "F",
			BirthPlace: "Bogor", BirthDate: "1987-08-06", BloodType: "B", Height: 161, Weight: 55,
			Phone: "08128009002", EmergencyPhone: "08138009002", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "scm", Level: "MANAGER",
			Position: "Supply Chain & Procurement Manager", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/1", FamilyRelation: "SPOUSE", FamilyName: "Boy Haryanto",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Ilmu Administrasi Bisnis", EduTitle: "S.A.B",
			Salary: 23500000, BankName: "BCA", BankAccount: "8830112247",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Ragunan No. 15, Pasar Minggu",
			Jobdesks: []string{
				"Mengelola pengadaan barang/jasa korporasi, tender vendor, dan kontrak pemasok (Purchasing)",
				"Mengawasi akurasi stok gudang dan distribusi perangkat keras ke cabang",
			},
		},
		{
			Slug: "cecep.arif", NIP: "JK-2022-045", Email: "cecep.arif@jkerp.com",
			FirstName: "Cecep", LastName: "Arif Rahman", Nickname: "Cecep", Gender: "M",
			BirthPlace: "Garut", BirthDate: "1988-08-18", BloodType: "AB", Height: 167, Weight: 65,
			Phone: "08128009004", EmergencyPhone: "08138009004", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "scm", Level: "SUPERVISOR",
			Position: "Warehouse & Inventory Control Supervisor", ScheduleSlug: "ops-shift",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Siti Nurhaliza",
			EduLevel: "BACHELOR", EduInst: "Universitas Logistik dan Bisnis Internasional", EduMajor: "Manajemen Logistik", EduTitle: "S.Log",
			Salary: 14500000, BankName: "Mandiri", BankAccount: "13700112249",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Tanjung Barat No. 29",
			Jobdesks: []string{
				"Mengawasi penerimaan barang (Goods Receipt), stock opname berkala, dan mutasi stok antar cabang",
			},
		},
		{
			Slug: "pratama.arhan", NIP: "JK-2023-046", Email: "pratama.arhan@jkerp.com",
			FirstName: "Pratama", LastName: "Arhan", Nickname: "Arhan", Gender: "M",
			BirthPlace: "Blora", BirthDate: "1998-12-21", BloodType: "O", Height: 172, Weight: 66,
			Phone: "08128010003", EmergencyPhone: "08138010003", Role: "EMPLOYEE",
			OfficeSlug: "surabaya", DeptSlug: "scm", Level: "STAFF",
			Position: "Purchasing & Vendor Relations Officer", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/0", FamilyRelation: "SPOUSE", FamilyName: "Azizah Salsha",
			EduLevel: "BACHELOR", EduInst: "Universitas Brawijaya", EduMajor: "Manajemen Operasional", EduTitle: "S.M",
			Salary: 10000000, BankName: "BCA", BankAccount: "8830112254",
			City: "Surabaya", Province: "Jawa Timur", Street: "Jl. Rungkut Industri III No. 10",
			Jobdesks: []string{
				"Memproses Purchase Requisition (PR) menjadi Purchase Order (PO) dan memantau pengiriman vendor",
			},
		},
		{
			Slug: "asnawi.mangkualam", NIP: "JK-2024-047", Email: "asnawi.mangkualam@jkerp.com",
			FirstName: "Asnawi", LastName: "Mangkualam", Nickname: "Asnawi", Gender: "M",
			BirthPlace: "Makassar", BirthDate: "1999-10-04", BloodType: "A", Height: 170, Weight: 67,
			Phone: "08128010004", EmergencyPhone: "08138010004", Role: "EMPLOYEE",
			OfficeSlug: "medan", DeptSlug: "scm", Level: "STAFF",
			Position: "Regional Logistics & Fulfillment Coordinator", ScheduleSlug: "ops-shift",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Bahar Mangkualam",
			EduLevel: "BACHELOR", EduInst: "Universitas Hasanuddin", EduMajor: "Manajemen", EduTitle: "S.E",
			Salary: 9500000, BankName: "BRI", BankAccount: "00120112255",
			City: "Medan", Province: "Sumatera Utara", Street: "Jl. Gatot Subroto No. 120, Medan Petisah",
			Jobdesks: []string{
				"Mengatur pengiriman perangkat dan logistik distribusi wilayah Sumatera",
			},
		},

		// =========================================================================
		// 10. CUSTOMER SUCCESS & REGIONAL OPERATIONS
		// =========================================================================
		{
			Slug: "lukman.sardi", NIP: "JK-2021-048", Email: "lukman.sardi@jkerp.com",
			FirstName: "Lukman", LastName: "Sardi", Nickname: "Lukman", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1984-07-14", BloodType: "A", Height: 169, Weight: 66,
			Phone: "08128008001", EmergencyPhone: "08138008001", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "operations", Level: "MANAGER",
			Position: "Head of Customer Success & Implementation", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/3", FamilyRelation: "SPOUSE", FamilyName: "Pricillia Pullunggono",
			EduLevel: "BACHELOR", EduInst: "Universitas Trisakti", EduMajor: "Manajemen", EduTitle: "S.E",
			Salary: 25000000, BankName: "Mandiri", BankAccount: "13700112241",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Pancoran Barat No. 8",
			Jobdesks: []string{
				"Memimpin tim implementasi ERP, migrasi data klien korporasi, dan dukungan purna jual",
			},
		},
		{
			Slug: "tari.anggraeni", NIP: "JK-2022-049", Email: "tari.anggraeni@jkerp.com",
			FirstName: "Tari", LastName: "Anggraeni", Nickname: "Tari", Gender: "F",
			BirthPlace: "Bandung", BirthDate: "1993-11-09", BloodType: "B", Height: 162, Weight: 53,
			Phone: "08128008002", EmergencyPhone: "08138008002", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "operations", Level: "SUPERVISOR",
			Position: "Technical Support & SLA Supervisor", ScheduleSlug: "ops-shift",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Dudi Anggraeni",
			EduLevel: "BACHELOR", EduInst: "Institut Teknologi Bandung", EduMajor: "Sistem dan Teknologi Informasi", EduTitle: "S.T",
			Salary: 15000000, BankName: "BCA", BankAccount: "8830112242",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Dago Asri No. 19",
			Jobdesks: []string{
				"Mengawasi tiket bantuan teknis Tier-2 dan memastikan waktu tanggap sesuai SLA",
			},
		},
		{
			Slug: "iqbal.ramadhan", NIP: "JK-2023-050", Email: "iqbal.ramadhan@jkerp.com",
			FirstName: "Iqbal", LastName: "Ramadhan", Nickname: "Iqbal", Gender: "M",
			BirthPlace: "Surabaya", BirthDate: "1997-12-28", BloodType: "O", Height: 174, Weight: 68,
			Phone: "08128008003", EmergencyPhone: "08138008003", Role: "EMPLOYEE",
			OfficeSlug: "surabaya", DeptSlug: "operations", Level: "STAFF",
			Position: "ERP Implementation Consultant (East Java)", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Herry Ramadhan",
			EduLevel: "BACHELOR", EduInst: "Universitas Airlangga", EduMajor: "Sistem Informasi", EduTitle: "S.Kom",
			Salary: 11000000, BankName: "Mandiri", BankAccount: "13700112243",
			City: "Surabaya", Province: "Jawa Timur", Street: "Jl. Manyar Kertoarjo No. 51",
			Jobdesks: []string{
				"Mendampingi go-live klien baru, setup chart of accounts, dan pelatihan user di lokasi klien",
			},
		},
		{
			Slug: "gita.gutawa", NIP: "JK-2024-051", Email: "gita.gutawa@jkerp.com",
			FirstName: "Gita", LastName: "Gutawa", Nickname: "Gita", Gender: "F",
			BirthPlace: "Jakarta", BirthDate: "1996-08-11", BloodType: "A", Height: 158, Weight: 48,
			Phone: "08128008004", EmergencyPhone: "08138008004", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "operations", Level: "STAFF",
			Position: "Customer Care & Helpdesk Specialist", ScheduleSlug: "ops-shift",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Erwin Gutawa",
			EduLevel: "BACHELOR", EduInst: "Universitas Indonesia", EduMajor: "Ekonomi", EduTitle: "S.E",
			Salary: 9500000, BankName: "BCA", BankAccount: "8830112244",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Cinere Raya No. 3",
			Jobdesks: []string{
				"Menangani pertanyaan harian pelanggan dan eskalasi kendala operasional",
			},
		},
		{
			Slug: "raffi.ahmad", NIP: "JK-2023-052", Email: "raffi.ahmad@jkerp.com",
			FirstName: "Raffi", LastName: "Farid Ahmad", Nickname: "Raffi", Gender: "M",
			BirthPlace: "Bandung", BirthDate: "1992-02-17", BloodType: "AB", Height: 172, Weight: 70,
			Phone: "08128008005", EmergencyPhone: "08138008005", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "operations", Level: "STAFF",
			Position: "Client Onboarding & Training Specialist", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Nagita Slavina",
			EduLevel: "BACHELOR", EduInst: "Universitas Padjadjaran", EduMajor: "Ilmu Komunikasi", EduTitle: "S.I.Kom",
			Salary: 11500000, BankName: "BNI", BankAccount: "02300112245",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Riau No. 80, Cihapit",
			Jobdesks: []string{
				"Menyelenggarakan sesi pelatihan penggunaan modul HRIS & Finance bagi tim klien",
			},
		},
		{
			Slug: "lyodra.ginting", NIP: "JK-2024-053", Email: "lyodra.ginting@jkerp.com",
			FirstName: "Lyodra", LastName: "Ginting", Nickname: "Lyodra", Gender: "F",
			BirthPlace: "Medan", BirthDate: "2000-06-21", BloodType: "O", Height: 165, Weight: 50,
			Phone: "08128010005", EmergencyPhone: "08138010005", Role: "EMPLOYEE",
			OfficeSlug: "medan", DeptSlug: "operations", Level: "STAFF",
			Position: "Customer Success Representative (Sumatera)", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Simbara Ginting",
			EduLevel: "BACHELOR", EduInst: "Universitas Sumatera Utara", EduMajor: "Manajemen", EduTitle: "S.M",
			Salary: 9500000, BankName: "BCA", BankAccount: "8830112256",
			City: "Medan", Province: "Sumatera Utara", Street: "Jl. Jamin Ginting No. 77, Padang Bulan",
			Jobdesks: []string{
				"Memelihara kepuasan pelanggan dan adopsi fitur ERP di cabang Medan",
			},
		},

		// =========================================================================
		// 11. GENERAL AFFAIR, FACILITY & FLEET MANAGEMENT
		// =========================================================================
		{
			Slug: "doni.tata", NIP: "JK-2021-054", Email: "doni.tata@jkerp.com",
			FirstName: "Doni", LastName: "Tata Pradita", Nickname: "Doni", Gender: "M",
			BirthPlace: "Yogyakarta", BirthDate: "1988-01-21", BloodType: "O", Height: 170, Weight: 67,
			Phone: "08128009001", EmergencyPhone: "08138009001", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "ga", Level: "MANAGER",
			Position: "General Affair, Asset & Fleet Manager", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Intan Pradita",
			EduLevel: "BACHELOR", EduInst: "Universitas Negeri Yogyakarta", EduMajor: "Teknik Mesin", EduTitle: "S.T",
			Salary: 21000000, BankName: "Mandiri", BankAccount: "13700112246",
			City: "Jakarta Timur", Province: "DKI Jakarta", Street: "Jl. Kramat Jati No. 11",
			Jobdesks: []string{
				"Mengelola seluruh aset fisik perusahaan, ruang rapat, fasilitas gedung, dan armada kendaraan",
				"Menyetujui peminjaman kendaraan operasional untuk perjalanan dinas",
			},
		},
		{
			Slug: "yayan.ruhian", NIP: "JK-2022-055", Email: "yayan.ruhian@jkerp.com",
			FirstName: "Yayan", LastName: "Ruhian", Nickname: "Yayan", Gender: "M",
			BirthPlace: "Tasikmalaya", BirthDate: "1986-10-19", BloodType: "A", Height: 162, Weight: 60,
			Phone: "08128009003", EmergencyPhone: "08138009003", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "ga", Level: "SUPERVISOR",
			Position: "Building Facility, HSE & Security Supervisor", ScheduleSlug: "ops-shift",
			MaritalStatus: "MARRIED", TaxStatus: "K/3", FamilyRelation: "SPOUSE", FamilyName: "Dedeh Ruhian",
			EduLevel: "BACHELOR", EduInst: "Universitas Siliwangi", EduMajor: "Kesehatan & Keselamatan Kerja (K3)", EduTitle: "S.K.M",
			Salary: 13000000, BankName: "BRI", BankAccount: "00120112248",
			City: "Jakarta Timur", Province: "DKI Jakarta", Street: "Jl. Ciracas Raya No. 44",
			Jobdesks: []string{
				"Mengawasi standar K3 gedung, pemeliharaan utilitas kantor, dan keamanan fisik",
			},
		},
		{
			Slug: "sule.wijaya", NIP: "JK-2023-056", Email: "sule.wijaya@jkerp.com",
			FirstName: "Entis", LastName: "Sutisna", Nickname: "Sule", Gender: "M",
			BirthPlace: "Cimahi", BirthDate: "1990-11-15", BloodType: "O", Height: 168, Weight: 68,
			Phone: "08128009005", EmergencyPhone: "08138009005", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "ga", Level: "STAFF",
			Position: "Corporate Driver & Fleet Coordinator", ScheduleSlug: "ops-shift",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Santika Sutisna",
			EduLevel: "UPPER_SECONDARY", EduInst: "SMK Negeri 10 Bandung", EduMajor: "Teknik Kendaraan Ringan", EduTitle: "-",
			Salary: 8000000, BankName: "BCA", BankAccount: "8830112250",
			City: "Jakarta Barat", Province: "DKI Jakarta", Street: "Jl. Daan Mogot No. 88",
			Jobdesks: []string{
				"Bertugas sebagai pengemudi kendaraan dinas eksekutif dan mencatat odometer pemakaian armada",
			},
		},
		{
			Slug: "andre.taulany", NIP: "JK-2023-057", Email: "andre.taulany@jkerp.com",
			FirstName: "Andre", LastName: "Taulany", Nickname: "Andre", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1989-09-17", BloodType: "B", Height: 171, Weight: 69,
			Phone: "08128010006", EmergencyPhone: "08138010006", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "ga", Level: "STAFF",
			Position: "Asset Custody & Office Equipment Specialist", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Erin Taulany",
			EduLevel: "DIPLOMA", EduInst: "Politeknik Negeri Jakarta", EduMajor: "Administrasi Bisnis", EduTitle: "A.Md",
			Salary: 9500000, BankName: "Mandiri", BankAccount: "13700112257",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Bintaro Raya No. 15",
			Jobdesks: []string{
				"Mengelola serah terima laptop/perangkat kerja (Berita Acara Serah Terima Aset) dan pelabelan barcode",
			},
		},
		{
			Slug: "desta.mahendra", NIP: "JK-2024-058", Email: "desta.mahendra@jkerp.com",
			FirstName: "Deddy", LastName: "Mahendra Desta", Nickname: "Desta", Gender: "M",
			BirthPlace: "Solo", BirthDate: "1991-03-15", BloodType: "A", Height: 170, Weight: 66,
			Phone: "08128010007", EmergencyPhone: "08138010007", Role: "EMPLOYEE",
			OfficeSlug: "surabaya", DeptSlug: "ga", Level: "STAFF",
			Position: "Regional Facility & Fleet Officer (Surabaya)", ScheduleSlug: "standard",
			MaritalStatus: "SINGLE", TaxStatus: "TK/0", FamilyRelation: "PARENT", FamilyName: "Prakosa Hadi",
			EduLevel: "BACHELOR", EduInst: "Institut Seni Indonesia", EduMajor: "Manajemen Tata Kelola", EduTitle: "S.Sn",
			Salary: 9000000, BankName: "BCA", BankAccount: "8830112258",
			City: "Surabaya", Province: "Jawa Timur", Street: "Jl. Diponegoro No. 60, Wonokromo",
			Jobdesks: []string{
				"Mengelola operasional fasilitas kantor, ruang meeting, dan kendaraan dinas di Hub Surabaya",
			},
		},
		{
			Slug: "vincent.rompies", NIP: "JK-2024-059", Email: "vincent.rompies@jkerp.com",
			FirstName: "Vincent", LastName: "Ryan Rompies", Nickname: "Vincent", Gender: "M",
			BirthPlace: "Jakarta", BirthDate: "1990-03-29", BloodType: "O", Height: 176, Weight: 71,
			Phone: "08128010008", EmergencyPhone: "08138010008", Role: "EMPLOYEE",
			OfficeSlug: "bandung", DeptSlug: "ga", Level: "STAFF",
			Position: "Regional Facility & Asset Officer (Bandung)", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/2", FamilyRelation: "SPOUSE", FamilyName: "Fifi Karamoy",
			EduLevel: "BACHELOR", EduInst: "UniversitasKatolik Parahyangan", EduMajor: "Manajemen", EduTitle: "S.E",
			Salary: 9000000, BankName: "BNI", BankAccount: "02300112259",
			City: "Bandung", Province: "Jawa Barat", Street: "Jl. Ciumbuleuit No. 41",
			Jobdesks: []string{
				"Mengelola inventaris perangkat R&D, ruang rapat, dan pemeliharaan gedung di Bandung",
			},
		},
		{
			Slug: "enzy.storia", NIP: "JK-2024-060", Email: "enzy.storia@jkerp.com",
			FirstName: "Enzy", LastName: "Storia Leovarisa", Nickname: "Enzy", Gender: "F",
			BirthPlace: "Jakarta", BirthDate: "1996-08-10", BloodType: "B", Height: 167, Weight: 52,
			Phone: "08128010009", EmergencyPhone: "08138010009", Role: "EMPLOYEE",
			OfficeSlug: "jakarta", DeptSlug: "ga", Level: "STAFF",
			Position: "Front Office, Hospitality & Meeting Room Coordinator", ScheduleSlug: "standard",
			MaritalStatus: "MARRIED", TaxStatus: "K/0", FamilyRelation: "SPOUSE", FamilyName: "Molen Kasetra",
			EduLevel: "BACHELOR", EduInst: "Universitas Bina Nusantara", EduMajor: "Hospitality & Tourism", EduTitle: "S.Par",
			Salary: 8500000, BankName: "BCA", BankAccount: "8830112260",
			City: "Jakarta Selatan", Province: "DKI Jakarta", Street: "Jl. Kemang Utara No. 21",
			Jobdesks: []string{
				"Mengatur reservasi ruang meeting eksekutif, penerimaan tamu VIP, dan kebutuhan tata graha",
			},
		},
	}
}
