// Enterprise local seeder for JKerp. Locked strictly to local erp_dev.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"example.com/jkerp/erp/backend/db"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func id(name string) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("erp-local-synthetic/"+name)).String()
}

func officeID(slug string) string {
	if slug == "jakarta" {
		return id("office")
	}
	return id("office/" + slug)
}

func officeAddressID(slug string) string {
	if slug == "jakarta" {
		return id("address")
	}
	return id("address/office/" + slug)
}

func scheduleID(slug string) string {
	if slug == "standard" || slug == "" {
		return id("schedule/standard")
	}
	return id("schedule/" + slug)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn, err := db.LocalConnectionString("erp_dev")
	if err != nil {
		return err
	}
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer conn.Close()

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	exec := func(q string, args ...any) {
		if err != nil {
			return
		}
		if _, e := tx.Exec(q, args...); e != nil {
			err = fmt.Errorf("%w (query: %.120s)", e, strings.TrimSpace(q))
		}
	}

	const defaultPasswordPlain = "pass12345"
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(defaultPasswordPlain), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	passwordStr := string(passwordHash)

	offices := enterpriseOffices()
	departments := enterpriseDepartments()
	schedules := enterpriseSchedules()
	componentTypes := enterpriseSalaryComponents()
	employees := enterpriseEmployees()

	// 1. Auth & Users (Insert first so all organizational FKs resolve immediately)
	exec(`UPDATE sc_user.users SET nip = 'TMP-' || id::text WHERE nip LIKE 'JK-%' OR nip LIKE 'TEST-%'`)
	for _, emp := range employees {
		authID := id("auth/" + emp.Slug)
		userID := id(emp.Slug)

		exec(`INSERT INTO sc_auth.auth(id, email, password, role, is_active)
			VALUES($1, $2, $3, $4, TRUE)
			ON CONFLICT(id) DO UPDATE SET
				email=EXCLUDED.email,
				password=EXCLUDED.password,
				role=EXCLUDED.role,
				is_active=TRUE`,
			authID, emp.Email, passwordStr, emp.Role)

		exec(`INSERT INTO sc_user.users(
				id, auth_id, nip, first_name, last_name, nickname,
				gender, birth_place, birth_date, blood_type, height, weight
			) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT(id) DO UPDATE SET
				nip=EXCLUDED.nip,
				first_name=EXCLUDED.first_name,
				last_name=EXCLUDED.last_name,
				nickname=EXCLUDED.nickname,
				gender=EXCLUDED.gender,
				birth_place=EXCLUDED.birth_place,
				birth_date=EXCLUDED.birth_date,
				blood_type=EXCLUDED.blood_type,
				height=EXCLUDED.height,
				weight=EXCLUDED.weight`,
			userID, authID, emp.NIP, emp.FirstName, emp.LastName, emp.Nickname,
			emp.Gender, emp.BirthPlace, emp.BirthDate, emp.BloodType, emp.Height, emp.Weight)
	}

	// 2. Company
	exec(`INSERT INTO sc_company.companies(id, name, description, foundation_year, website_url, industry, owner_id, status)
		VALUES($1, 'PT Nusantara Teknologi & Distribusi Tbk', 'Perusahaan solusi teknologi enterprise, cloud, dan distribusi terintegrasi nasional', 2015, 'https://jkerp.com', 'Information Technology & Enterprise Distribution', $2, 'active')
		ON CONFLICT(id) DO UPDATE SET
			name=EXCLUDED.name,
			description=EXCLUDED.description,
			foundation_year=EXCLUDED.foundation_year,
			website_url=EXCLUDED.website_url,
			industry=EXCLUDED.industry,
			owner_id=EXCLUDED.owner_id`,
		id("company"), id("owner"))

	// 3. Position Levels (Job Grades)
	levelDefs := []struct {
		Name string
		Desc string
	}{
		{"OWNER", "Pemegang Saham Utama, Komisaris & Ultimate Approver"},
		{"DIRECTOR", "Direksi Eksekutif (C-Level / VP / Head of Directorate)"},
		{"MANAGER", "Kepala Departemen (Department Head / Operational Manager)"},
		{"SUPERVISOR", "Team Lead, Koordinator Teknis & First-Line Approver"},
		{"STAFF", "Spesialis, Engineer, Analis & Staf Operasional"},
	}
	for _, lvl := range levelDefs {
		exec(`INSERT INTO sc_company.position_levels(id, name, description)
			VALUES($1, $2, $3)
			ON CONFLICT(name) DO UPDATE SET description=EXCLUDED.description`,
			id("level/"+lvl.Name), lvl.Name, lvl.Desc)
	}

	// 4. Work Schedules & Days
	for _, ws := range schedules {
		wsID := scheduleID(ws.Slug)
		exec(`INSERT INTO sc_company.work_schedules(id, name)
			VALUES($1, $2)
			ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name`,
			wsID, ws.Name)

		for _, d := range ws.Days {
			exec(`INSERT INTO sc_company.work_schedules_days(
					id, work_schedules_id, weekday, start_time, end_time,
					max_late_minutes, extend_minutes, late_deduction_percent, absence_deduction_percent
				) VALUES($1, $2, $3, $4, $5, $6, 0, 1.00, 2.00)
				ON CONFLICT(work_schedules_id, weekday) DO UPDATE SET
					start_time=EXCLUDED.start_time,
					end_time=EXCLUDED.end_time,
					max_late_minutes=EXCLUDED.max_late_minutes`,
				id("schedule/"+ws.Slug+"/"+d.Weekday), wsID, d.Weekday, d.StartTime, d.EndTime, d.MaxLate)
		}
	}

	// 5. Offices & Office Addresses
	for _, off := range offices {
		offID := officeID(off.Slug)
		addrID := officeAddressID(off.Slug)

		exec(`INSERT INTO sc_company.offices(id, company_id, name, office_type, phone_number, email, hr_id, finance_id)
			VALUES($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT(id) DO UPDATE SET
				name=EXCLUDED.name,
				office_type=EXCLUDED.office_type,
				phone_number=EXCLUDED.phone_number,
				email=EXCLUDED.email,
				hr_id=EXCLUDED.hr_id,
				finance_id=EXCLUDED.finance_id`,
			offID, id("company"), off.Name, off.OfficeType, off.Phone, off.Email, id(off.HRSlug), id(off.FinSlug))

		exec(`INSERT INTO sc_company.office_addresses(
				id, office_id, street, rt, rw, village, sub_district, city, province, country, postal_code
			) VALUES($1, $2, $3, '001', '002', $4, $5, $6, $7, 'Indonesia', $8)
			ON CONFLICT(office_id) DO UPDATE SET
				street=EXCLUDED.street,
				village=EXCLUDED.village,
				sub_district=EXCLUDED.sub_district,
				city=EXCLUDED.city,
				province=EXCLUDED.province,
				postal_code=EXCLUDED.postal_code`,
			addrID, offID, off.Street, off.Village, off.SubDist, off.City, off.Province, off.PostalCode)
	}

	// 6. Departments across Offices (wired with Director, Manager, and Supervisor)
	for _, off := range offices {
		offID := officeID(off.Slug)
		for _, dep := range departments {
			exec(`INSERT INTO sc_company.departments(
					id, office_id, name, supervisor_id, manager_id, director_id
				) VALUES($1, $2, $3, $4, $5, $6)
				ON CONFLICT(id) DO UPDATE SET
					office_id=EXCLUDED.office_id,
					name=EXCLUDED.name,
					supervisor_id=EXCLUDED.supervisor_id,
					manager_id=EXCLUDED.manager_id,
					director_id=EXCLUDED.director_id`,
				id("department/"+off.Slug+"/"+dep.Slug),
				offID,
				dep.Name,
				id(dep.SupervisorSlug),
				id(dep.ManagerSlug),
				id(dep.DirectorSlug))
		}
	}

	// 7. Salary Component Types
	for _, ct := range componentTypes {
		exec(`INSERT INTO sc_contract.contract_component_types(
				id, code, name, group_code, display_group, display_order,
				default_amount, currency_code, calc_basis, is_addition, taxable, is_active
			) VALUES($1, $2, $3, $4, $5, $6, $7, 'IDR', $8, $9, $10, TRUE)
			ON CONFLICT(code) DO UPDATE SET
				name=EXCLUDED.name,
				group_code=EXCLUDED.group_code,
				display_group=EXCLUDED.display_group,
				display_order=EXCLUDED.display_order,
				default_amount=EXCLUDED.default_amount`,
			id("comp_type/"+ct.Code), ct.Code, ct.Name, ct.GroupCode, ct.DisplayGroup, ct.Order,
			ct.DefaultAmt, ct.CalcBasis, ct.IsAddition, ct.Taxable)
	}

	// 8. Positions, Jobdesks, Profiles, Contracts & Balances
	year := time.Now().Year()
	exec(`UPDATE sc_user.documents SET document_number = 'TMP-' || id::text`)

	for idx, emp := range employees {
		deptID := id("department/" + emp.OfficeSlug + "/" + emp.DeptSlug)
		posID := id("position/" + emp.Slug)
		userID := id(emp.Slug)
		contractID := id("contract/" + emp.Slug)
		wsID := scheduleID(emp.ScheduleSlug)

		// 8a. Position
		exec(`INSERT INTO sc_company.positions(id, department_id, position_level_id, name, description)
			VALUES($1, $2, $3, $4, $5)
			ON CONFLICT(id) DO UPDATE SET
				department_id=EXCLUDED.department_id,
				position_level_id=EXCLUDED.position_level_id,
				name=EXCLUDED.name,
				description=EXCLUDED.description`,
			posID, deptID, id("level/"+emp.Level), emp.Position,
			fmt.Sprintf("Posisi struktural %s pada divisi %s (%s)", emp.Position, emp.DeptSlug, emp.Level))

		// 8b. Jobdesk Items
		for jIdx, task := range emp.Jobdesks {
			exec(`INSERT INTO sc_company.jobdesk(id, position_id, task)
				VALUES($1, $2, $3)
				ON CONFLICT(position_id, task) DO NOTHING`,
				id(fmt.Sprintf("jobdesk/%s/%d", emp.Slug, jIdx)), posID, task)
		}

		// 8c. Contacts
		secondaryMail := fmt.Sprintf("%s@gmail.com", strings.ReplaceAll(emp.Slug, ".", ""))
		exec(`INSERT INTO sc_user.contacts(
				id, user_id, primary_mail, secondary_mail, primary_phone, secondary_phone,
				emergency_contact_1, emergency_contact_2
			) VALUES($1, $2, $3, $4, $5, $6, $7, '021-5150888')
			ON CONFLICT(user_id) DO UPDATE SET
				primary_mail=EXCLUDED.primary_mail,
				secondary_mail=EXCLUDED.secondary_mail,
				primary_phone=EXCLUDED.primary_phone,
				emergency_contact_1=EXCLUDED.emergency_contact_1`,
			id("contact/"+emp.Slug), userID, emp.Email, secondaryMail, emp.Phone, emp.EmergencyPhone, emp.EmergencyPhone)

		// 8d. Address
		addressType := "RENTED"
		if emp.MaritalStatus == "MARRIED" {
			addressType = "OWN_HOME"
		}
		exec(`INSERT INTO sc_user.addresses(
				id, user_id, address_type, street, rt, rw, village, sub_district,
				city, province, country, postal_code
			) VALUES($1, $2, $3, $4, '004', '008', 'Kelurahan Utama', 'Kecamatan Sentral', $5, $6, 'Indonesia', '12190')
			ON CONFLICT(id) DO UPDATE SET
				street=EXCLUDED.street,
				city=EXCLUDED.city,
				province=EXCLUDED.province`,
			id("addr/"+emp.Slug), userID, addressType, emp.Street, emp.City, emp.Province)

		// 8e. Education
		eduLevel := emp.EduLevel
		if eduLevel == "" {
			eduLevel = "BACHELOR"
		}
		exec(`INSERT INTO sc_user.educations(
				id, user_id, level, institution_name, major, location,
				entry_year, graduation_year, grade, title
			) VALUES($1, $2, $3, $4, $5, $6, '2014-08-01', '2018-07-31', '3.78', $7)
			ON CONFLICT(id) DO UPDATE SET
				level=EXCLUDED.level,
				institution_name=EXCLUDED.institution_name,
				major=EXCLUDED.major,
				title=EXCLUDED.title`,
			id("edu/"+emp.Slug), userID, eduLevel, emp.EduInst, emp.EduMajor, emp.City, emp.EduTitle)

		// 8f. Documents (KTP, NPWP, BPJS)
		ktpNum := fmt.Sprintf("3174%02d%02d000%04d", (idx%12)+1, (idx%28)+1, idx+1)
		npwpNum := fmt.Sprintf("09.%03d.%03d.1-%03d.000", idx+100, idx+200, idx+300)
		bpjsNum := fmt.Sprintf("00018829%05d", idx+1)

		exec(`INSERT INTO sc_user.documents(id, user_id, document_type, document_number)
			VALUES($1, $2, 'KTP', $3)
			ON CONFLICT(id) DO UPDATE SET document_type=EXCLUDED.document_type, document_number=EXCLUDED.document_number`,
			id("doc/ktp/"+emp.Slug), userID, ktpNum)
		exec(`INSERT INTO sc_user.documents(id, user_id, document_type, document_number)
			VALUES($1, $2, 'NPWP', $3)
			ON CONFLICT(id) DO UPDATE SET document_type=EXCLUDED.document_type, document_number=EXCLUDED.document_number`,
			id("doc/npwp/"+emp.Slug), userID, npwpNum)
		exec(`INSERT INTO sc_user.documents(id, user_id, document_type, document_number)
			VALUES($1, $2, 'BPJS_KESEHATAN', $3)
			ON CONFLICT(id) DO UPDATE SET document_type=EXCLUDED.document_type, document_number=EXCLUDED.document_number`,
			id("doc/bpjs/"+emp.Slug), userID, bpjsNum)

		// 8g. Marital & Tax Status
		exec(`INSERT INTO sc_user.statuses(id, user_id, marital_status, tax_status)
			VALUES($1, $2, $3, $4)
			ON CONFLICT(user_id) DO UPDATE SET
				marital_status=EXCLUDED.marital_status,
				tax_status=EXCLUDED.tax_status`,
			id("status/"+emp.Slug), userID, emp.MaritalStatus, emp.TaxStatus)

		// 8h. Family
		famGender := "F"
		if emp.Gender == "F" {
			famGender = "M"
		}
		exec(`INSERT INTO sc_user.families(
				id, user_id, relation, name, birth_date, gender, phone, is_dependent
			) VALUES($1, $2, $3, $4, '1988-06-15', $5, $6, TRUE)
			ON CONFLICT(id) DO UPDATE SET
				relation=EXCLUDED.relation,
				name=EXCLUDED.name`,
			id("family/"+emp.Slug), userID, emp.FamilyRelation, emp.FamilyName, famGender, emp.EmergencyPhone)

		// 8i. Contract
		exec(`INSERT INTO sc_contract.contracts(
				id, user_id, company_id, office_id, department_id, position_id,
				attendance_mode, work_schedules_id, has_annual_leave, start_date, status,
				bank_name, bank_account_no
			) VALUES($1, $2, $3, $4, $5, $6, 'SCHEDULED', $7, TRUE, '2023-01-01', 'ACTIVE', $8, $9)
			ON CONFLICT(id) DO UPDATE SET
				office_id=EXCLUDED.office_id,
				department_id=EXCLUDED.department_id,
				position_id=EXCLUDED.position_id,
				work_schedules_id=EXCLUDED.work_schedules_id,
				bank_name=EXCLUDED.bank_name,
				bank_account_no=EXCLUDED.bank_account_no`,
			contractID, userID, id("company"), officeID(emp.OfficeSlug), deptID, posID,
			wsID, emp.BankName, emp.BankAccount)

		// 8j. Salary Components
		gajiPokok := emp.Salary * 0.70
		tunjJabatan := emp.Salary * 0.15
		tunjMakan := emp.Salary * 0.08
		tunjTransport := emp.Salary * 0.07

		exec(`INSERT INTO sc_contract.contract_components(id, contract_id, component_type_id, amount, currency_code)
			VALUES($1, $2, $3, $4, 'IDR')
			ON CONFLICT(contract_id, component_type_id) DO UPDATE SET amount=EXCLUDED.amount`,
			id("cc/"+emp.Slug+"/gp"), contractID, id("comp_type/GAJI_POKOK"), gajiPokok)
		exec(`INSERT INTO sc_contract.contract_components(id, contract_id, component_type_id, amount, currency_code)
			VALUES($1, $2, $3, $4, 'IDR')
			ON CONFLICT(contract_id, component_type_id) DO UPDATE SET amount=EXCLUDED.amount`,
			id("cc/"+emp.Slug+"/tj"), contractID, id("comp_type/TUNJANGAN_JABATAN"), tunjJabatan)
		exec(`INSERT INTO sc_contract.contract_components(id, contract_id, component_type_id, amount, currency_code)
			VALUES($1, $2, $3, $4, 'IDR')
			ON CONFLICT(contract_id, component_type_id) DO UPDATE SET amount=EXCLUDED.amount`,
			id("cc/"+emp.Slug+"/tm"), contractID, id("comp_type/TUNJANGAN_MAKAN"), tunjMakan)
		exec(`INSERT INTO sc_contract.contract_components(id, contract_id, component_type_id, amount, currency_code)
			VALUES($1, $2, $3, $4, 'IDR')
			ON CONFLICT(contract_id, component_type_id) DO UPDATE SET amount=EXCLUDED.amount`,
			id("cc/"+emp.Slug+"/tt"), contractID, id("comp_type/TUNJANGAN_TRANSPORT"), tunjTransport)

		// 8k. Annual Leave Balance
		remaining := 12 - (idx % 4)
		exec(`INSERT INTO sc_attendance.annual_leave_balances(
				id, user_id, year, valid_from, valid_until, quota_days, remaining_days, note
			) VALUES($1, $2, $3, $4, $5, 12, $6, 'Hak cuti tahunan reguler')
			ON CONFLICT(user_id, year, valid_from, valid_until) DO UPDATE SET
				quota_days=EXCLUDED.quota_days,
				remaining_days=EXCLUDED.remaining_days`,
			id(fmt.Sprintf("balance/%s/%d", emp.Slug, year)), userID, year,
			fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year), remaining)
	}

	// 9. Attendance Request Types
	requestTypes := [][4]string{
		{"PERMIT", "ABSENT_LEAVE", "Izin Keperluan Pribadi", "ON_PERMIT"},
		{"PERMIT", "SICK", "Izin Sakit (Surat Dokter)", "SICK"},
		{"LEAVE", "ANNUAL_LEAVE", "Cuti Tahunan Reguler", "ON_LEAVE"},
		{"LEAVE", "SPECIAL_LEAVE", "Cuti Khusus (Pernikahan/Kelahiran/Duka)", "ON_LEAVE"},
		{"BUSINESS_TRIP", "BUSINESS_TRIP", "Perjalanan Dinas Dalam & Luar Kota", "ON_TRIP"},
	}
	for _, typ := range requestTypes {
		exec(`INSERT INTO sc_attendance.request_types(id, kind, code, name, default_day_tag)
			VALUES($1, $2, $3, $4, $5)
			ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name`,
			id("type/"+typ[1]), typ[0], typ[1], typ[2], typ[3])
	}

	// 10. Calendar Days (Current & Next Year)
	exec(`INSERT INTO sc_calendar.days(date, year, month, day, day_of_week, is_working_day, is_weekend)
		SELECT d::date, EXTRACT(YEAR FROM d), EXTRACT(MONTH FROM d), EXTRACT(DAY FROM d),
			EXTRACT(DOW FROM d), EXTRACT(DOW FROM d) NOT IN (0,6), EXTRACT(DOW FROM d) IN (0,6)
		FROM generate_series($1::date, $2::date, '1 day') d
		ON CONFLICT(date) DO NOTHING`,
		fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year+1))

	// 11. Enterprise Assets, Vehicles, Meeting Rooms & Attendance History
	seedEnterpriseERPData(exec, employees)

	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("✅ Enterprise Seed Berhasil: %d Karyawan, %d Kantor Cabang, %d Divisi Berjenjang (Director-Manager-Supervisor-Staff)!\n",
		len(employees), len(offices), len(departments))
	fmt.Println("📧 Domain Email: @jkerp.com")
	fmt.Printf("🔑 Default Password: %s\n", defaultPasswordPlain)
	return nil
}
