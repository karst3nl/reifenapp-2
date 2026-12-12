// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

// ReservationInput deliberately excludes axle data and accessories. Notes are
// optional and captured in the event snapshot when the reservation is created.
type ReservationInput struct {
	Area       string `json:"area"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	Plate      string `json:"plate"`
	Brand      string `json:"brand"`
	Model      string `json:"model"`
	EmployeeID int64  `json:"employee_id"`
	Notes      string `json:"notes"`
}

func (r *ReservationInput) Validate() map[string]string {
	s := StorageInput{Area: r.Area, Number: r.Number, Name: r.Name, Plate: r.Plate, Brand: r.Brand, Model: r.Model, Notes: r.Notes}
	fields := s.validate(false, true)
	r.Name = s.Name
	r.Plate = s.Plate
	r.Brand = s.Brand
	r.Model = s.Model
	r.Notes = s.Notes
	return fields
}
func (r ReservationInput) Place() string {
	return (StorageInput{Area: r.Area, Number: r.Number}).Place()
}
