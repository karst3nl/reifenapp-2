package models

// ReservationInput deliberately excludes axle data, accessories and notes.
type ReservationInput struct {
	Area       string `json:"area"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	Plate      string `json:"plate"`
	Brand      string `json:"brand"`
	Model      string `json:"model"`
	EmployeeID int64  `json:"employee_id"`
}

func (r *ReservationInput) Validate() map[string]string {
	s := StorageInput{Area: r.Area, Number: r.Number, Name: r.Name, Plate: r.Plate, Brand: r.Brand, Model: r.Model}
	fields := s.validate(false, true)
	r.Name = s.Name
	r.Plate = s.Plate
	r.Brand = s.Brand
	r.Model = s.Model
	return fields
}
func (r ReservationInput) Place() string {
	return (StorageInput{Area: r.Area, Number: r.Number}).Place()
}
