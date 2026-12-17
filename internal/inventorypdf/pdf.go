// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package inventorypdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/karst3nl/reifenapp-2/internal/database"
	"github.com/karst3nl/reifenapp-2/internal/receipts"
)

func Generate(round database.InventoryRound, view string) ([]byte, error) {
	if view != "checklist" && view != "results" {
		return nil, fmt.Errorf("unbekannte PDF-Ansicht")
	}
	if round.ID <= 0 || len(round.Items) == 0 {
		return nil, fmt.Errorf("Inventurrunde enthält keine Lagerplätze")
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(12, 12, 12)
	pdf.SetAutoPageBreak(false, 12)
	pdf.AddUTF8FontFromBytes("Inventory", "", receipts.FontBytes())
	pdf.AddUTF8FontFromBytes("Inventory", "B", receipts.BoldFontBytes())
	pdf.SetTitle(fmt.Sprintf("Reifenapp – Inventurrunde %d", round.ID), true)
	pdf.SetAuthor("Reifenapp 2.0", false)
	pdf.AliasNbPages("{nb}")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-9)
		pdf.SetFont("Inventory", "", 7.5)
		pdf.SetTextColor(95, 95, 95)
		pdf.CellFormat(0, 4, fmt.Sprintf("Inventurrunde #%d · Seite %d von {nb}", round.ID, pdf.PageNo()), "", 0, "R", false, 0, "")
	})

	pageY := 0.0
	addPage := func() {
		pdf.AddPage()
		pdf.SetTextColor(32, 32, 30)
		pdf.SetFont("Inventory", "B", 16)
		pdf.SetXY(12, 10)
		title := "Inventur-Checkliste"
		if view == "results" {
			title = "Inventur-Checkliste · Ergebnis"
		}
		pdf.CellFormat(186, 8, title, "", 1, "L", false, 0, "")
		pdf.SetFont("Inventory", "", 8.5)
		pdf.SetX(12)
		area := round.Area
		if area == "" {
			area = "Alle Lagerorte"
		}
		pdf.CellFormat(186, 5, fmt.Sprintf("Runde #%d · Lagerort: %s · Erstellt: %s · Prüfer: %s",
			round.ID, area, inventoryDate(round.CreatedAt), round.EmployeeName), "", 1, "L", false, 0, "")
		if view == "results" {
			pdf.SetX(12)
			pdf.CellFormat(186, 5, fmt.Sprintf("Geprüft: %d von %d · Abweichungen: %d · Seit Erstellung geändert: %d",
				round.Checked, round.Total, round.Discrepancies, round.Conflicts), "", 1, "L", false, 0, "")
		} else {
			pdf.SetX(12)
			pdf.CellFormat(186, 5, "Vor Ort bitte jeden Lagerplatz prüfen und Ergebnis sowie Hinweise notieren.", "", 1, "L", false, 0, "")
		}
		pdf.SetDrawColor(150, 150, 145)
		pdf.Line(12, pdf.GetY()+1, 198, pdf.GetY()+1)
		pageY = pdf.GetY() + 4
	}
	addPage()

	const left, width = 12.0, 186.0
	for _, item := range round.Items {
		details := expectedLines(item)
		if len(details) == 0 {
			details = []string{"Kein aktiver Bestand eingetragen."}
		}
		detailWidth := width - 6
		pdf.SetFont("Inventory", "", 8)
		detailLineCount := 0
		for _, line := range details {
			detailLineCount += len(pdf.SplitText(line, detailWidth))
		}
		noteLines := 1
		if view == "results" && item.Notes != "" {
			pdf.SetFont("Inventory", "", 8)
			noteLines = len(pdf.SplitText(item.Notes, width-23))
			if noteLines < 1 {
				noteLines = 1
			}
		}
		detailHeight := float64(detailLineCount) * 3.8
		noteHeight := float64(noteLines)*3.8 + 4
		if view == "checklist" {
			noteHeight = 11
		}
		conflictHeight := 0.0
		if item.Conflict {
			conflictHeight = 5
		}
		rowHeight := 7 + detailHeight + conflictHeight + 5.5 + noteHeight + 3
		if pageY+rowHeight > 281 {
			addPage()
		}

		pdf.SetFillColor(245, 245, 241)
		pdf.Rect(left, pageY, width, rowHeight, "DF")
		pdf.SetXY(left+3, pageY+1)
		pdf.SetFont("Inventory", "B", 10)
		pdf.CellFormat(54, 5, item.Place, "", 0, "L", false, 0, "")
		pdf.SetFont("Inventory", "", 8.5)
		pdf.CellFormat(width-60, 5, "Soll: "+expectedKindLabel(item.ExpectedKind), "", 1, "R", false, 0, "")

		y := pageY + 7
		pdf.SetFont("Inventory", "", 8)
		for _, line := range details {
			pdf.SetXY(left+3, y)
			pdf.MultiCell(detailWidth, 3.8, line, "", "L", false)
			y = pdf.GetY()
		}
		if item.Conflict {
			pdf.SetXY(left+3, y+1)
			pdf.SetFont("Inventory", "B", 7.5)
			pdf.SetTextColor(150, 45, 35)
			pdf.CellFormat(width-6, 4, "Achtung: App-Bestand seit Erstellung der Checkliste geändert.", "", 1, "L", false, 0, "")
			pdf.SetTextColor(32, 32, 30)
			y = pdf.GetY()
		}

		pdf.SetXY(left+3, y+1)
		if view == "checklist" {
			pdf.SetFont("Inventory", "", 8)
			pdf.CellFormat(width-6, 4, "[  ] Stimmt     [  ] Abweichung", "", 1, "L", false, 0, "")
			y = pdf.GetY() + 1
			pdf.SetFont("Inventory", "", 7.5)
			pdf.CellFormat(17, 4, "Hinweis:", "", 0, "L", false, 0, "")
			pdf.Line(left+20, y+3.4, left+width-3, y+3.4)
		} else {
			pdf.SetFont("Inventory", "B", 8)
			pdf.CellFormat(26, 4, "Ergebnis:", "", 0, "L", false, 0, "")
			pdf.SetFont("Inventory", "", 8)
			pdf.CellFormat(width-32, 4, inventoryResultLabel(item.Result, item.ExpectedKind), "", 1, "L", false, 0, "")
			y = pdf.GetY() + 1
			pdf.SetFont("Inventory", "B", 7.5)
			pdf.SetXY(left+3, y)
			pdf.CellFormat(17, 4, "Hinweis:", "", 0, "L", false, 0, "")
			pdf.SetFont("Inventory", "", 7.5)
			pdf.MultiCell(width-23, 3.8, notesOrPlaceholder(item), "", "L", false)
		}
		pageY += rowHeight + 2.5
	}

	if err := pdf.Error(); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err := pdf.Output(&output); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func expectedLines(item database.InventoryItem) []string {
	if item.ExpectedKind == "free" || len(item.Expected) == 0 {
		return []string{"Sollzustand: Lagerplatz ist frei."}
	}
	lines := make([]string, 0, len(item.Expected))
	for _, record := range item.Expected {
		parts := make([]string, 0, 4)
		if record.Kind == "reservation" {
			parts = append(parts, "Reservierung")
		}
		if record.Name != "" {
			parts = append(parts, record.Name)
		}
		if record.Plate != "" {
			parts = append(parts, record.Plate)
		}
		if record.Car != "" {
			parts = append(parts, record.Car)
		}
		if record.TireType != "" {
			parts = append(parts, record.TireType)
		}
		if len(parts) == 0 {
			parts = append(parts, "Bestand vorhanden")
		}
		lines = append(lines, "Erwartet: "+strings.Join(parts, " · "))
	}
	return lines
}

func expectedKindLabel(kind string) string {
	switch kind {
	case "occupied":
		return "Belegt"
	case "reserved":
		return "Reserviert"
	default:
		return "Frei"
	}
}

func inventoryResultLabel(result, kind string) string {
	switch result {
	case "matches":
		switch kind {
		case "occupied":
			return "Vorhanden und korrekt"
		case "reserved":
			return "Platz frei wie reserviert"
		default:
			return "Frei wie erwartet"
		}
	case "missing":
		return "Radsatz fehlt"
	case "wrong_set":
		return "Anderer Radsatz / Platzabweichung"
	case "damaged":
		return "Beschädigt"
	case "unexpected":
		return "Unerwartet belegt"
	case "reservation_issue":
		return "Reservierung unklar"
	case "blocked":
		return "Sonstige Belegung"
	case "other":
		return "Sonstige Abweichung"
	default:
		return "Nicht geprüft"
	}
}

func inventoryDate(value string) string {
	stamp, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return value
	}
	if location, locationErr := time.LoadLocation("Europe/Berlin"); locationErr == nil {
		stamp = stamp.In(location)
	}
	return stamp.Format("02.01.2006 15:04")
}

func notesOrPlaceholder(item database.InventoryItem) string {
	if strings.TrimSpace(item.Notes) == "" {
		return "—"
	}
	return item.Notes
}
