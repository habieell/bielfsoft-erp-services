package main

import (
	"fmt"
	"time"
)

type AssetCategorySeed struct {
	Slug       string
	OfficeSlug string
	Name       string
	Desc       string
}

type AssetSeed struct {
	Slug         string
	CategorySlug string
	Code         string
	Serial       string
	Name         string
	Brand        string
	Model        string
	Price        float64
	Supplier     string
	AssigneeSlug string
}

type VehicleSeed struct {
	Slug       string
	OfficeSlug string
	Kind       string // "CAR", "MOTORCYCLE", "TRUCK", "BUS"
	Brand      string
	Model      string
	Plate      string
	Year       int
	Color      string
}

type MeetingRoomSeed struct {
	Slug       string
	OfficeSlug string
	Code       string
	Name       string
	Floor      string
	Capacity   int
	Desc       string
}

func seedEnterpriseERPData(exec func(q string, args ...any), employees []EmployeeData) {
	companyID := id("company")

	// 1. Asset Categories
	categories := []AssetCategorySeed{
		{"laptop-jkt", "jakarta", "Workstation & Laptop Engineering", "Perangkat komputasi utama engineer dan manajemen HQ Jakarta"},
		{"server-jkt", "jakarta", "Server, Network & Cloud Appliance", "Infrastruktur jaringan, firewall, dan server on-premise"},
		{"display-jkt", "jakarta", "Monitor, Proyektor & Audio Visual", "Layar eksternal 4K dan perangkat konferensi ruang rapat"},
		{"laptop-bdg", "bandung", "Workstation R&D Bandung", "Perangkat laptop performa tinggi tim R&D Bandung"},
		{"laptop-sby", "surabaya", "Perangkat Kerja Hub Surabaya", "Perangkat operasional tim komersial dan support Surabaya"},
		{"ops-mdn", "medan", "Perangkat Gudang & Scanner Medan", "Barcode scanner, tablet logistik, dan komputer gudang Medan"},
	}

	for _, c := range categories {
		exec(`INSERT INTO sc_assets.asset_categories(id, company_id, office_id, name, description, is_active)
			VALUES($1, $2, $3, $4, $5, TRUE)
			ON CONFLICT(company_id, office_id, name) DO UPDATE SET description=EXCLUDED.description`,
			id("asset_cat/"+c.Slug), companyID, officeID(c.OfficeSlug), c.Name, c.Desc)
	}

	// 2. Enterprise Assets & Assignments
	assets := []AssetSeed{
		{"mbp-001", "laptop-jkt", "AST-JKT-LPT-001", "SN-MBP16-M3MAX-001", "Apple MacBook Pro 16 M3 Max 64GB", "Apple", "MacBook Pro 16 (2024)", 58000000, "PT Mitra Adi Perkasa (Digimap Enterprise)", "owner"},
		{"mbp-002", "laptop-jkt", "AST-JKT-LPT-002", "SN-MBP16-M3PRO-002", "Apple MacBook Pro 16 M3 Pro 36GB", "Apple", "MacBook Pro 16 (2024)", 42000000, "PT Mitra Adi Perkasa (Digimap Enterprise)", "other"},
		{"mbp-003", "laptop-jkt", "AST-JKT-LPT-003", "SN-MBP14-M3PRO-003", "Apple MacBook Pro 14 M3 Pro 36GB", "Apple", "MacBook Pro 14 (2024)", 36000000, "PT Mitra Adi Perkasa (Digimap Enterprise)", "manager"},
		{"mbp-004", "laptop-jkt", "AST-JKT-LPT-004", "SN-MBP14-M3PRO-004", "Apple MacBook Pro 14 M3 Pro 36GB", "Apple", "MacBook Pro 14 (2024)", 36000000, "PT Mitra Adi Perkasa (Digimap Enterprise)", "agus.susanto"},
		{"mbp-005", "laptop-jkt", "AST-JKT-LPT-005", "SN-MBP14-M3-005", "Apple MacBook Pro 14 M3 24GB", "Apple", "MacBook Pro 14 (2024)", 29500000, "PT Mitra Adi Perkasa (Digimap Enterprise)", "employee"},
		{"mbp-006", "laptop-bdg", "AST-BDG-LPT-006", "SN-MBP14-M3PRO-006", "Apple MacBook Pro 14 M3 Pro 36GB", "Apple", "MacBook Pro 14 (2024)", 36000000, "PT Mitra Adi Perkasa (Digimap Enterprise)", "nadia.utami"},
		{"x1-007", "laptop-jkt", "AST-JKT-LPT-007", "SN-LEN-X1C12-007", "Lenovo ThinkPad X1 Carbon Gen 12 Ultra 7", "Lenovo", "ThinkPad X1 Carbon G12", 31000000, "PT Metrodata Electronics Tbk", "admin"},
		{"x1-008", "laptop-jkt", "AST-JKT-LPT-008", "SN-LEN-X1C12-008", "Lenovo ThinkPad X1 Carbon Gen 12 Ultra 7", "Lenovo", "ThinkPad X1 Carbon G12", 31000000, "PT Metrodata Electronics Tbk", "finance"},
		{"x1-009", "laptop-jkt", "AST-JKT-LPT-009", "SN-LEN-X1C12-009", "Lenovo ThinkPad X1 Carbon Gen 12 Ultra 7", "Lenovo", "ThinkPad X1 Carbon G12", 31000000, "PT Metrodata Electronics Tbk", "hr"},
		{"dell-010", "laptop-jkt", "AST-JKT-LPT-010", "SN-DELL-XPS15-010", "Dell XPS 15 9530 OLED i9 32GB", "Dell", "XPS 15 9530", 34000000, "PT Bhinneka Mentari Dimensi", "clarissa.putri"},
		{"dell-011", "display-jkt", "AST-JKT-MON-011", "SN-DELL-U2723QE-011", "Dell UltraSharp 27 4K USB-C Hub Monitor", "Dell", "U2723QE", 9800000, "PT Bhinneka Mentari Dimensi", "employee"},
		{"srv-012", "server-jkt", "AST-JKT-SRV-012", "SN-DELL-R760-012", "Dell PowerEdge R760 Rack Server Dual Xeon", "Dell", "PowerEdge R760", 145000000, "PT Metrodata Electronics Tbk", "bagus.tri"},
	}

	for _, a := range assets {
		assetID := id("asset/" + a.Slug)
		exec(`INSERT INTO sc_assets.assets(
				id, category_id, tracking_mode, asset_code, serial_number,
				name, brand, model, description, condition, quantity_total,
				purchase_date, purchase_price, currency_code, warranty_expiry, supplier_name
			) VALUES($1, $2, 'PER_UNIT', $3, $4, $5, $6, $7, $8, 'GOOD', 1, '2025-01-15', $9, 'IDR', '2028-01-15', $10)
			ON CONFLICT(asset_code) DO UPDATE SET
				name=EXCLUDED.name,
				purchase_price=EXCLUDED.purchase_price`,
			assetID, id("asset_cat/"+a.CategorySlug), a.Code, a.Serial,
			a.Name, a.Brand, a.Model, "Aset inventaris resmi PT Nusantara Teknologi & Distribusi Tbk", a.Price, a.Supplier)

		if a.AssigneeSlug != "" {
			exec(`INSERT INTO sc_assets.asset_assignments(
					id, asset_id, assignee_user_id, assigned_date, quantity,
					condition_on_assign, status, notes
				) VALUES($1, $2, $3, '2025-02-01', 1, 'GOOD', 'ACTIVE', 'Serah terima perangkat kerja utama (BAST Digital)')
				ON CONFLICT(id) DO NOTHING`,
				id("asset_assign/"+a.Slug), assetID, id(a.AssigneeSlug))
		}
	}

	// 3. Corporate Vehicles
	vehicles := []VehicleSeed{
		{"veh-01", "jakarta", "CAR", "Toyota", "Kijang Innova Zenix 2.0 Q HV Hybrid", "B 1088 JKE", 2024, "Hitam Metalik"},
		{"veh-02", "jakarta", "CAR", "Hyundai", "Ioniq 5 Signature Long Range EV", "B 2045 JKE", 2024, "Gravity Gold Matte"},
		{"veh-03", "jakarta", "CAR", "Mitsubishi", "Xpander Ultimate CVT", "B 1492 JKE", 2023, "Putih Mutiara"},
		{"veh-04", "bandung", "CAR", "Toyota", "Avanza 1.5 G CVT Operational", "D 1820 JKE", 2023, "Silver Metalik"},
		{"veh-05", "surabaya", "CAR", "Toyota", "Innova Reborn 2.4 V Diesel", "L 1945 JKE", 2023, "Hitam"},
		{"veh-06", "medan", "TRUCK", "Mitsubishi", "Colt Diesel FE 74 HDV Box Logistik", "BK 8821 JKE", 2023, "Kuning Korporat"},
		{"veh-07", "jakarta", "MOTORCYCLE", "Honda", "PCX 160 ABS Kurir Dokumen", "B 4510 JKE", 2024, "Merah"},
	}

	for _, v := range vehicles {
		exec(`INSERT INTO sc_assets.vehicles(
				id, company_id, office_id, kind, brand, model, plate_number, manufacture_year, color, active
			) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, TRUE)
			ON CONFLICT(plate_number) DO UPDATE SET
				brand=EXCLUDED.brand,
				model=EXCLUDED.model,
				office_id=EXCLUDED.office_id`,
			id("vehicle/"+v.Slug), companyID, officeID(v.OfficeSlug), v.Kind, v.Brand, v.Model, v.Plate, v.Year, v.Color)
	}

	// 4. Meeting Rooms & Bookings
	rooms := []MeetingRoomSeed{
		{"rm-nusantara", "jakarta", "MR-JKT-1801", "Boardroom Nusantara (VIP Executive)", "Lantai 18", 24, "Smart Board 85 inch, Polycom Video Conference, Soundproof"},
		{"rm-garuda", "jakarta", "MR-JKT-1802", "Ruang Rapat Garuda (Townhall)", "Lantai 18", 50, "Dual Laser Projector, Wireless Mic System, Podium"},
		{"rm-krakatau", "jakarta", "MR-JKT-1701", "War Room Engineering Krakatau", "Lantai 17", 12, "4K TV Display, Glass Whiteboard Penuh, High-Speed LAN"},
		{"rm-bromo", "surabaya", "MR-SBY-1501", "Ruang Meeting Bromo Surabaya", "Lantai 15", 16, "Smart TV 65 inch, Konferensi Audio"},
		{"rm-parahyangan", "bandung", "MR-BDG-0901", "Design Sprint Studio Parahyangan", "Lantai 9", 14, "Interactive Touch Display, Beanbag & Modular Desk"},
		{"rm-toba", "medan", "MR-MDN-1101", "Ruang Koordinasi Danau Toba", "Lantai 11", 12, "Projector HD, Papan Tulis Strategi Logistik"},
	}

	for _, r := range rooms {
		exec(`INSERT INTO sc_book.meeting_rooms(
				id, office_id, code, name, description, capacity, floor, status
			) VALUES($1, $2, $3, $4, $5, $6, $7, 'ACTIVE')
			ON CONFLICT(code) DO UPDATE SET
				name=EXCLUDED.name,
				description=EXCLUDED.description,
				capacity=EXCLUDED.capacity`,
			id("mroom/"+r.Slug), officeID(r.OfficeSlug), r.Code, r.Name, r.Desc, r.Capacity, r.Floor)
	}

	today := time.Now().Format("2006-01-02")
	exec(`INSERT INTO sc_book.meeting_room_bookings(
			id, meeting_room_id, user_id, title, agenda, booking_date, start_at, end_at, status
		) VALUES
		($1, $2, $3, 'Q4 Architecture & ERP Security Review', 'Evaluasi performa modular monolith, RBAC, dan kesiapan modul Purchasing/Inventory', $4::date, ($4 || ' 10:00:00')::timestamp, ($4 || ' 12:00:00')::timestamp, 'BOOKED'),
		($5, $6, $7, 'Weekly Executive Sync & Cashflow Review', 'Sinkronisasi realisasi anggaran antar direktorat bersama CFO & COO', $4::date, ($4 || ' 14:00:00')::timestamp, ($4 || ' 16:00:00')::timestamp, 'BOOKED')
		ON CONFLICT(id) DO NOTHING`,
		id("mbook/1"), id("mroom/rm-krakatau"), id("manager"), today,
		id("mbook/2"), id("mroom/rm-nusantara"), id("owner"))

	// 5. Realistic Daily Attendance Records (Last 5 Working Days)
	now := time.Now()
	daysSeeded := 0
	for dOffset := 0; dOffset < 10 && daysSeeded < 5; dOffset++ {
		dayTime := now.AddDate(0, 0, -dOffset)
		wd := dayTime.Weekday()
		if wd == time.Saturday || wd == time.Sunday {
			continue
		}
		daysSeeded++
		dateStr := dayTime.Format("2006-01-02")
		weekdayCode := map[time.Weekday]string{
			time.Monday:    "MON",
			time.Tuesday:   "TUE",
			time.Wednesday: "WED",
			time.Thursday:  "THU",
			time.Friday:    "FRI",
		}[wd]

		for idx, emp := range employees {
			schedSlug := emp.ScheduleSlug
			if schedSlug == "" {
				schedSlug = "standard"
			}
			schedDayID := id("schedule/" + schedSlug + "/" + weekdayCode)
			attID := id(fmt.Sprintf("att/%s/%s", emp.Slug, dateStr))

			startTime := "08:00"
			endTime := "17:00"
			maxLate := 15
			inTime := "07:52:10"
			outTime := "17:15:30"
			punchStatus := "ON_TIME"
			penaltyCat := "NONE"
			penaltyPct := 0.0
			lateMins := 0
			workMins := 540

			if schedSlug == "engineering-core" {
				startTime = "09:00"
				endTime = "18:00"
				maxLate = 30
				inTime = "08:54:20"
				outTime = "18:20:00"
			}

			// Buat variasi realistis: sebagian kecil datang sedikit terlambat di hari tertentu
			if (idx+dOffset)%11 == 0 {
				punchStatus = "LATE"
				penaltyCat = "LATE"
				penaltyPct = 1.0
				lateMins = 22
				if schedSlug == "engineering-core" {
					inTime = "09:38:00"
				} else {
					inTime = "08:27:00"
				}
			}

			exec(`INSERT INTO sc_attendance.attendances(
					id, user_id, date, session_no, schedule_day_id,
					scheduled_start_time, scheduled_end_time, max_late_minutes, extend_minutes,
					punch_status, day_status, penalty_category, penalty_percent,
					late_minutes, early_leave_minutes, overtime_minutes, work_minutes, note
				) VALUES($1, $2, $3::date, 1, $4, $5::time, $6::time, $7, 0, $8, 'PRESENT', $9, $10, $11, 0, 15, $12, 'Hadir di kantor')
				ON CONFLICT(user_id, date, session_no) DO NOTHING`,
				attID, id(emp.Slug), dateStr, schedDayID,
				startTime, endTime, maxLate, punchStatus, penaltyCat, penaltyPct, lateMins, workMins)

			exec(`INSERT INTO sc_attendance.attendance_checkins(
					id, attendance_id, latitude_in, longitude_in, photo_in, taken_at
				) SELECT $1, a.id, '-6.2249', '106.8096', '/images/avatar.svg', ($3 || ' ' || $4)::timestamp
				FROM sc_attendance.attendances a
				WHERE a.user_id = $2 AND a.date = $3::date AND a.session_no = 1
				ON CONFLICT(attendance_id) DO NOTHING`,
				id("acin/"+emp.Slug+"/"+dateStr), id(emp.Slug), dateStr, inTime)

			exec(`INSERT INTO sc_attendance.attendance_checkouts(
					id, attendance_id, latitude_out, longitude_out, photo_out, taken_at
				) SELECT $1, a.id, '-6.2249', '106.8096', '/images/avatar.svg', ($3 || ' ' || $4)::timestamp
				FROM sc_attendance.attendances a
				WHERE a.user_id = $2 AND a.date = $3::date AND a.session_no = 1
				ON CONFLICT(attendance_id) DO NOTHING`,
				id("acout/"+emp.Slug+"/"+dateStr), id(emp.Slug), dateStr, outTime)
		}
	}
}
