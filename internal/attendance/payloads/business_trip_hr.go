package payloads

// BusinessTripHRUpdatePlanForm ...
type BusinessTripHRUpdatePlanForm struct {
	Destination            string `json:"destination"`
	RequiresCompanyVehicle *bool  `json:"requires_company_vehicle"`
	DriverUserID           string `json:"driver_user_id"`
	Transport              string `json:"transport"`
	VehiclePlate           string `json:"vehicle_plate"`
	TripNote               string `json:"trip_note"`
}

// BusinessTripHRApproveForm ...
type BusinessTripHRApproveForm struct {
	Note         string `json:"note"`
	DriverUserID string `json:"driver_user_id"`
	VehiclePlate string `json:"vehicle_plate"`
}

// BusinessTripHRRejectForm ...
type BusinessTripHRRejectForm = BusinessTripRejectForm
