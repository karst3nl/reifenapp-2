// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package inventorypdf

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/karst3nl/reifenapp-2/internal/database"
)

// The application uses Open Sans in its interface. Keep the PDF fonts byte-for-byte
// aligned with the bundled web fonts so the printed checklist has the same typeface.
//
//go:embed fonts/OpenSans-Regular.ttf
var openSansRegular []byte

//go:embed fonts/OpenSans-Bold.ttf
var openSansBold []byte

const (
	pageLeft       = 12.0
	pageRight      = 198.0
	contentWidth   = pageRight - pageLeft
	contentBottom  = 281.0
	placeColumn    = 120.0
	itemTopPadding = 1.5

	itemHeaderLineHeight = 4.8
	itemHeaderGap        = 1.0
	itemDetailLineHeight = 3.9
	itemConflictGap      = 0.6
	itemConflictLine     = 4.0
	itemChoiceHeight     = 5.2
	itemNotesAreaHeight  = 10.2
	itemResultLineHeight = 4.0
	itemResultGap        = 1.0
	itemNotesLineHeight  = 3.9
	itemBottomGap        = 2.5
)

func Generate(round database.InventoryRound, view string) ([]byte, error) {
	if view != "checklist" && view != "results" {
		return nil, fmt.Errorf("unbekannte PDF-Ansicht")
	}
	if round.ID <= 0 || len(round.Items) == 0 {
		return nil, fmt.Errorf("Inventurrunde enthält keine Lagerplätze")
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(pageLeft, 10, 12)
	pdf.SetAutoPageBreak(false, 12)
	pdf.AddUTF8FontFromBytes("OpenSans", "", openSansRegular)
	pdf.AddUTF8FontFromBytes("OpenSans", "B", openSansBold)
	pdf.SetTitle(fmt.Sprintf("Reifenapp – Inventurrunde %d", round.ID), true)
	pdf.SetAuthor("Reifenapp 2.0", false)
	pdf.AliasNbPages("{nb}")
	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(150, 150, 150)
		pdf.SetLineWidth(0.2)
		pdf.Line(pageLeft, 284, pageRight, 284)
		pdf.SetY(-9)
		pdf.SetFont("OpenSans", "", 7.5)
		pdf.SetTextColor(88, 88, 88)
		pdf.CellFormat(contentWidth, 4, fmt.Sprintf("Inventurrunde #%d · Seite %d von {nb}", round.ID, pdf.PageNo()), "", 0, "R", false, 0, "")
	})

	pageY := addInventoryPage(pdf, round, view)
	for _, item := range round.Items {
		layout := measureItem(pdf, item, view)
		if pageY+layout.height(view) > contentBottom {
			pageY = addInventoryPage(pdf, round, view)
		}
		drawInventoryItem(pdf, item, layout, view, pageY)
		pageY += layout.height(view)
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

type inventoryItemLayout struct {
	placeLines    []string
	detailLines   [][]string
	conflictLines []string
	resultLines   []string
	noteLines     []string
}

func (layout inventoryItemLayout) height(view string) float64 {
	height := itemTopPadding + float64(atLeastOne(len(layout.placeLines)))*itemHeaderLineHeight + itemHeaderGap
	for _, lines := range layout.detailLines {
		height += float64(atLeastOne(len(lines))) * itemDetailLineHeight
	}
	if len(layout.conflictLines) > 0 {
		height += itemConflictGap + float64(len(layout.conflictLines))*itemConflictLine
	}
	if view == "checklist" {
		height += itemChoiceHeight + itemNotesAreaHeight
	} else {
		height += itemResultGap + float64(atLeastOne(len(layout.resultLines)))*itemResultLineHeight
		height += itemResultGap + float64(atLeastOne(len(layout.noteLines)))*itemNotesLineHeight
	}
	return height + itemBottomGap
}

func measureItem(pdf *fpdf.Fpdf, item database.InventoryItem, view string) inventoryItemLayout {
	place := strings.TrimSpace(item.Place)
	if place == "" {
		place = "Lagerplatz ohne Bezeichnung"
	}

	pdf.SetFont("OpenSans", "B", 9.5)
	layout := inventoryItemLayout{
		placeLines: splitLines(pdf, place, placeColumn),
	}
	for _, detail := range expectedLines(item) {
		pdf.SetFont("OpenSans", "", 8.2)
		layout.detailLines = append(layout.detailLines, splitLines(pdf, detail, contentWidth))
	}
	if item.Conflict {
		pdf.SetFont("OpenSans", "B", 7.8)
		layout.conflictLines = splitLines(pdf, "App-Bestand seit Erstellung der Checkliste geändert.", contentWidth)
	}
	if view == "results" {
		pdf.SetFont("OpenSans", "", 8.2)
		layout.resultLines = splitLines(pdf, inventoryResultLabel(item.Result, item.ExpectedKind), contentWidth-24)
		layout.noteLines = splitLines(pdf, notesOrPlaceholder(item), contentWidth-22)
	}
	return layout
}

func addInventoryPage(pdf *fpdf.Fpdf, round database.InventoryRound, view string) float64 {
	pdf.AddPage()
	pdf.SetTextColor(28, 28, 28)
	pdf.SetFont("OpenSans", "B", 16)
	pdf.SetXY(pageLeft, 10)
	pdf.CellFormat(130, 8, "Inventur", "", 0, "L", false, 0, "")

	pageLabel := "CHECKLISTE"
	if view == "results" {
		pageLabel = "ERGEBNIS"
	}
	pdf.SetFont("OpenSans", "B", 7.5)
	pdf.SetTextColor(72, 72, 72)
	pdf.CellFormat(contentWidth-130, 8, pageLabel, "", 1, "R", false, 0, "")

	area := round.Area
	if area == "" {
		area = "Alle Lagerorte"
	}
	metadata := fmt.Sprintf("Runde #%d  ·  Lagerort: %s  ·  Prüfer: %s  ·  Erstellt: %s",
		round.ID, area, round.EmployeeName, inventoryDate(round.CreatedAt))
	pdf.SetFont("OpenSans", "", 8.2)
	pdf.SetTextColor(58, 58, 58)
	pdf.SetXY(pageLeft, 20)
	metadataLines := splitLines(pdf, metadata, contentWidth)
	drawTextLines(pdf, pageLeft, 20, contentWidth, 4.1, metadataLines)
	y := 20 + float64(len(metadataLines))*4.1 + 1

	summary := "Vor Ort Bestand prüfen, Ergebnis ankreuzen und Notizen handschriftlich ergänzen."
	if view == "results" {
		summary = fmt.Sprintf("Geprüft: %d von %d  ·  Abweichungen: %d  ·  Seit Erstellung geändert: %d",
			round.Checked, round.Total, round.Discrepancies, round.Conflicts)
	}
	pdf.SetFont("OpenSans", "", 7.8)
	pdf.SetTextColor(82, 82, 82)
	summaryLines := splitLines(pdf, summary, contentWidth)
	drawTextLines(pdf, pageLeft, y, contentWidth, 3.9, summaryLines)
	y += float64(len(summaryLines))*3.9 + 1.6

	return y + 2
}

func drawInventoryItem(pdf *fpdf.Fpdf, item database.InventoryItem, layout inventoryItemLayout, view string, top float64) {
	pdf.SetDrawColor(165, 165, 165)
	pdf.SetLineWidth(0.2)
	pdf.Line(pageLeft, top, pageRight, top)
	y := top + itemTopPadding

	placeHeight := float64(atLeastOne(len(layout.placeLines))) * itemHeaderLineHeight
	pdf.SetFont("OpenSans", "B", 9.5)
	pdf.SetTextColor(28, 28, 28)
	drawTextLines(pdf, pageLeft, y, placeColumn, itemHeaderLineHeight, layout.placeLines)

	pdf.SetFont("OpenSans", "B", 7.5)
	pdf.SetTextColor(78, 78, 78)
	pdf.SetXY(pageLeft+placeColumn, y)
	pdf.CellFormat(contentWidth-placeColumn, itemHeaderLineHeight, "SOLL · "+strings.ToUpper(expectedKindLabel(item.ExpectedKind)), "", 0, "R", false, 0, "")
	y += placeHeight + itemHeaderGap

	pdf.SetFont("OpenSans", "", 8.2)
	pdf.SetTextColor(42, 42, 42)
	for _, lines := range layout.detailLines {
		drawTextLines(pdf, pageLeft, y, contentWidth, itemDetailLineHeight, lines)
		y += float64(atLeastOne(len(lines))) * itemDetailLineHeight
	}

	if len(layout.conflictLines) > 0 {
		y += itemConflictGap
		pdf.SetFont("OpenSans", "B", 7.8)
		pdf.SetTextColor(68, 68, 68)
		drawTextLines(pdf, pageLeft, y, contentWidth, itemConflictLine, layout.conflictLines)
		y += float64(len(layout.conflictLines)) * itemConflictLine
	}

	if view == "checklist" {
		drawCheckboxOption(pdf, pageLeft, y, "Stimmt")
		drawCheckboxOption(pdf, pageLeft+44, y, "Abweichung")
		y += itemChoiceHeight
		drawChecklistNotes(pdf, y)
		return
	}

	y += itemResultGap
	pdf.SetFont("OpenSans", "B", 7.8)
	pdf.SetTextColor(68, 68, 68)
	pdf.SetXY(pageLeft, y)
	pdf.CellFormat(22, itemResultLineHeight, "Ergebnis", "", 0, "L", false, 0, "")
	pdf.SetFont("OpenSans", "", 8.2)
	pdf.SetTextColor(35, 35, 35)
	drawTextLines(pdf, pageLeft+22, y, contentWidth-22, itemResultLineHeight, layout.resultLines)
	y += float64(atLeastOne(len(layout.resultLines))) * itemResultLineHeight

	y += itemResultGap
	pdf.SetFont("OpenSans", "B", 7.8)
	pdf.SetTextColor(68, 68, 68)
	pdf.SetXY(pageLeft, y)
	pdf.CellFormat(22, itemNotesLineHeight, "Notiz", "", 0, "L", false, 0, "")
	pdf.SetFont("OpenSans", "", 8.2)
	pdf.SetTextColor(42, 42, 42)
	drawTextLines(pdf, pageLeft+22, y, contentWidth-22, itemNotesLineHeight, layout.noteLines)
}

func drawCheckboxOption(pdf *fpdf.Fpdf, x, y float64, label string) {
	pdf.SetDrawColor(40, 40, 40)
	pdf.SetLineWidth(0.3)
	pdf.Rect(x, y+0.9, 3.1, 3.1, "D")
	pdf.SetFont("OpenSans", "", 8.2)
	pdf.SetTextColor(35, 35, 35)
	pdf.SetXY(x+4.8, y)
	pdf.CellFormat(38, itemChoiceHeight, label, "", 0, "L", false, 0, "")
}

func drawChecklistNotes(pdf *fpdf.Fpdf, y float64) {
	pdf.SetFont("OpenSans", "B", 7.5)
	pdf.SetTextColor(78, 78, 78)
	pdf.SetXY(pageLeft, y)
	pdf.CellFormat(20, 4.4, "Notizen", "", 0, "L", false, 0, "")

	pdf.SetDrawColor(150, 150, 150)
	pdf.SetLineWidth(0.2)
	pdf.Line(pageLeft+21, y+3.8, pageRight, y+3.8)
	pdf.Line(pageLeft, y+9.1, pageRight, y+9.1)
}

func drawTextLines(pdf *fpdf.Fpdf, x, y, width, lineHeight float64, lines []string) {
	if len(lines) == 0 {
		return
	}
	for _, line := range lines {
		pdf.SetXY(x, y)
		pdf.CellFormat(width, lineHeight, line, "", 0, "L", false, 0, "")
		y += lineHeight
	}
}

func splitLines(pdf *fpdf.Fpdf, text string, width float64) []string {
	lines := pdf.SplitText(text, width)
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

func atLeastOne(value int) int {
	if value < 1 {
		return 1
	}
	return value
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
