// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package importcsv

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/karst3nl/reifenapp-2/internal/models"
)

const MaxBytes = 10 * 1024 * 1024
const MaxRows = 10000

type Row struct {
	Line        int                  `json:"line"`
	Date        string               `json:"date"`
	Operation   string               `json:"operation"`
	Name        string               `json:"name"`
	Plate       string               `json:"plate"`
	Place       string               `json:"place"`
	Car         string               `json:"car"`
	Details     models.SearchDetails `json:"details"`
	Fields      []models.CSVField    `json:"fields"`
	Values      []string             `json:"values"`
	Warnings    []string             `json:"warnings"`
	Fingerprint string               `json:"fingerprint"`
}
type Document struct {
	Hash, Encoding, Delimiter string
	Headers                   []string
	Rows                      []Row
	Raw                       []byte
	EmptyRows                 int
}

func canonicalHeader(value string) string {
	value = strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(value, "\ufeff")))
	return strings.NewReplacer(" ", "", "_", "", "-", "").Replace(value)
}
func Parse(raw []byte) (*Document, error) {
	if len(raw) == 0 || len(raw) > MaxBytes {
		return nil, errors.New("CSV muss 1 Byte bis 10 MiB groß sein.")
	}
	text, encoding, err := decode(raw)
	if err != nil {
		return nil, err
	}
	var reader *csv.Reader
	var headers []string
	var delimiter rune
	required := []string{"DATUM", "TÄTIGKEIT", "NAME", "KENNZEICHEN", "LAGERPLATZ"}
	for _, candidate := range []rune{';', ',', '\t'} {
		trial := csv.NewReader(strings.NewReader(text))
		trial.Comma = candidate
		trial.FieldsPerRecord = -1
		head, e := trial.Read()
		if e != nil {
			continue
		}
		found := map[string]bool{}
		for _, key := range head {
			found[canonicalHeader(key)] = true
		}
		valid := true
		for _, key := range required {
			valid = valid && found[key]
		}
		if valid {
			reader = trial
			headers = head
			delimiter = candidate
			break
		}
	}
	if reader == nil {
		return nil, errors.New("CSV-Kopfzeile benötigt DATUM, TÄTIGKEIT, NAME, KENNZEICHEN und LAGERPLATZ. Trennzeichen: Semikolon, Komma oder Tab.")
	}
	seen := map[string]bool{}
	for _, header := range headers {
		key := canonicalHeader(header)
		if key == "" || seen[key] {
			return nil, errors.New("Leere oder doppelte CSV-Spaltennamen sind nicht eindeutig zuordenbar.")
		}
		seen[key] = true
	}
	doc := &Document{Hash: fmt.Sprintf("%x", sha256.Sum256(raw)), Encoding: encoding, Delimiter: string(delimiter), Headers: headers, Raw: append([]byte(nil), raw...)}
	for {
		values, e := reader.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, fmt.Errorf("CSV-Struktur fehlerhaft: %v", e)
		}
		line, _ := reader.FieldPos(0)
		empty := true
		for _, value := range values {
			if strings.TrimSpace(value) != "" {
				empty = false
			}
			if len(value) > 256*1024 {
				return nil, fmt.Errorf("Zeile %d: einzelner Wert überschreitet 256 KiB.", line)
			}
		}
		if empty {
			doc.EmptyRows++
			continue
		}
		if len(doc.Rows) >= MaxRows {
			return nil, errors.New("CSV darf höchstens 10000 nichtleere Datensätze enthalten.")
		}
		row := parseRow(headers, values, line)
		doc.Rows = append(doc.Rows, row)
	}
	if len(doc.Rows) == 0 {
		return nil, errors.New("CSV enthält keine importierbaren Vorgänge.")
	}
	return doc, nil
}
func parseRow(headers, values []string, line int) Row {
	row := Row{Line: line, Values: append([]string(nil), values...), Warnings: []string{}, Fields: []models.CSVField{}}
	mapped := map[string]string{}
	fingerprint := map[string]string{}
	for i := 0; i < len(headers) || i < len(values); i++ {
		header := ""
		if i < len(headers) {
			header = headers[i]
		} else {
			header = fmt.Sprintf("ZUSATZSPALTE_%d", i-len(headers)+1)
		}
		value := ""
		missing := i >= len(values)
		if !missing {
			value = values[i]
		}
		row.Fields = append(row.Fields, models.CSVField{Column: header, Value: value, Missing: missing})
		mapped[canonicalHeader(header)] = strings.TrimSpace(value)
		fingerprint[canonicalHeader(header)] = value
	}
	if len(values) < len(headers) {
		row.Warnings = append(row.Warnings, "Verkürzte Zeile: fehlende Spalten bleiben als nicht erfasst gekennzeichnet.")
	}
	if len(values) > len(headers) {
		row.Warnings = append(row.Warnings, "Zusätzliche Spaltenwerte werden unverändert als Zusatzspalten erhalten.")
	}
	row.Name = mapped["NAME"]
	row.Plate = mapped["KENNZEICHEN"]
	row.Place = strings.ToUpper(mapped["LAGERPLATZ"])
	row.Car = mapped["AUTO"]
	row.Operation = map[string]string{"NEUEINLAGERUNG": "storage", "EINLAGERUNG": "storage", "RADWECHSEL": "wheel_change", "AUSLAGERUNG": "release", "RESERVIERUNG": "reservation"}[strings.ToUpper(mapped["TÄTIGKEIT"])]
	if row.Operation == "" {
		row.Operation = "imported"
		row.Warnings = append(row.Warnings, "Tätigkeit wird als sonstiger Altvorgang mit Originalbezeichnung übernommen.")
	}
	location, _ := time.LoadLocation("Europe/Berlin")
	row.Date, row.Details.Mechanic = legacyDateAndMechanic(mapped["DATUM"], location)
	if row.Date == "" {
		row.Warnings = append(row.Warnings, "Datum nicht eindeutig lesbar; Original bleibt erhalten, Zeitpunkt wird als unbekannt angezeigt.")
	}
	kind := strings.ToLower(mapped["REIFENART"])
	row.Details.TireType = map[string]string{"sommer": "Sommer", "sommerreifen": "Sommer", "winter": "Winter", "winterreifen": "Winter", "allwetter": "Ganzjahr", "ganzjahr": "Ganzjahr", "ganzjahresreifen": "Ganzjahr", "allseason": "Ganzjahr", "all season": "Ganzjahr"}[kind]
	if row.Details.TireType == "" {
		row.Details.TireType = mapped["REIFENART"]
	}
	row.Details.RimType = mapped["FELGENART"]
	if strings.EqualFold(row.Details.RimType, "Alu") {
		row.Details.RimType = "Aluminium"
	}
	row.Details.Notes = mapped["HINWEISE"]
	row.Details.FrontDepth = depth(mapped["PROFILTIEFEVORNE"], &row.Warnings, "VA")
	row.Details.RearDepth = depth(mapped["PROFILTIEFEHINTEN"], &row.Warnings, "HA")
	row.Details.Accessories = legacyAccessories(mapped, &row.Warnings)
	serialized, _ := json.Marshal(fingerprint)
	row.Fingerprint = fmt.Sprintf("%x", sha256.Sum256(serialized))
	return row
}

var legacyDatePattern = regexp.MustCompile(`(?i)(\d{1,2})\.(\d{1,2})\.(\d{2,4})(?:[ \t]+(\d{1,2}):(\d{2})(?::(\d{2}))?)?`)
var legacyMechanicPattern = regexp.MustCompile(`^[\p{L}][\p{L}\p{M} .+/&+_-]{0,99}$`)

// legacyDateAndMechanic understands the old app's free-form DATUM values such
// as "01.02.24 von KL" and "reserviert am 02.03.2024 von MW". The date and
// mechanic become native fields; the complete original value stays in Fields.
func legacyDateAndMechanic(raw string, location *time.Location) (string, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" || location == nil {
		return "", ""
	}
	match := legacyDatePattern.FindStringSubmatchIndex(raw)
	if match == nil {
		// RFC3339 and ISO dates are also accepted by the regular importer.
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02"} {
			if stamp, err := time.ParseInLocation(layout, raw, location); err == nil {
				return stamp.UTC().Format(time.RFC3339Nano), ""
			}
		}
		return "", ""
	}
	part := func(group int) int {
		if match[2*group] < 0 {
			return 0
		}
		value, _ := strconv.Atoi(raw[match[2*group]:match[2*group+1]])
		return value
	}
	day, month, year := part(1), part(2), part(3)
	yearDigits := raw[match[6]:match[7]]
	if (len(yearDigits) != 2 && len(yearDigits) != 4) || (match[1] < len(raw) && raw[match[1]] >= '0' && raw[match[1]] <= '9') {
		return "", ""
	}
	if year < 100 {
		if year >= 69 {
			year += 1900
		} else {
			year += 2000
		}
	}
	hour, minute, second := part(4), part(5), part(6)
	if month < 1 || month > 12 || day < 1 || day > 31 || hour > 23 || minute > 59 || second > 59 {
		return "", ""
	}
	stamp := time.Date(year, time.Month(month), day, hour, minute, second, 0, location)
	if stamp.Year() != year || stamp.Month() != time.Month(month) || stamp.Day() != day {
		return "", ""
	}

	mechanic := ""
	rest := strings.TrimSpace(raw[match[1]:])
	bareName := false
	if strings.HasPrefix(rest, "-") || strings.HasPrefix(rest, "–") || strings.HasPrefix(rest, "—") {
		bareName = true
		rest = strings.TrimSpace(strings.TrimLeft(rest, "-–—"))
	}
	lower := strings.ToLower(rest)
	for _, prefix := range []string{"von ", "vvon "} {
		if strings.HasPrefix(lower, prefix) {
			rest = strings.TrimSpace(rest[len(prefix):])
			bareName = true
			break
		}
	}
	if bareName && legacyMechanicPattern.MatchString(rest) {
		mechanic = rest
	}
	return stamp.UTC().Format(time.RFC3339Nano), mechanic
}

// legacyAccessories maps the vocabulary of the old form onto the same
// accessory objects used by newly recorded operations. In the old form
// "Gleich" on wheel bolts means that no separate bolts were stored, and
// "Gleich"/"Keins" on the wheel lock means no lock existed. The columns are
// independent; a lock value is never derived from the bolts column.
func legacyAccessories(mapped map[string]string, warnings *[]string) map[string]models.Accessory {
	accessories := map[string]models.Accessory{}
	columns := []struct {
		key, column string
	}{{"bolts", "RADSCHRAUBEN"}, {"lock", "FELGENSCHLOSS"}, {"hubcaps", "RADKAPPEN"}}
	for _, entry := range columns {
		value := strings.TrimSpace(mapped[entry.column])
		// The old exports contain inconsistent casing, spacing and typos.
		normalized := strings.Join(strings.Fields(strings.ToLower(value)), " ")
		key := strings.ReplaceAll(normalized, " ", "")
		switch key {
		case "", "-", "nochkeinwechsel":
			// Empty, placeholder and pre-change rows contain no accessory record.
			continue
		case "nein", "nichtvorhanden", "keine", "keins", "kein", "ohne":
			accessories[entry.key] = models.Accessory{}
			continue
		case "gleich":
			if entry.key == "bolts" || entry.key == "lock" {
				accessories[entry.key] = models.Accessory{}
				continue
			}
		case "ja", "vorhanden":
			accessories[entry.key] = models.Accessory{Present: true}
			continue
		case "kofferraum":
			accessories[entry.key] = models.Accessory{Present: true, Location: "Kofferraum"}
			continue
		case "beifahrerseite", "beiffahrerseite", "beifahrerseitte":
			accessories[entry.key] = models.Accessory{Present: true, Location: "Beifahrerseite"}
			continue
		case "aufmontiertemradsatz":
			accessories[entry.key] = models.Accessory{Present: true, Location: "Auf montiertem Radsatz"}
			continue
		case "eingelagert":
			accessories[entry.key] = models.Accessory{Present: true, Location: "Eingelagert"}
			continue
		}
		if strings.Contains(normalized, "radsatz") || strings.Contains(normalized, "fahrzeug") || strings.Contains(normalized, "beutel") || strings.Contains(normalized, "kunde") {
			accessories[entry.key] = models.Accessory{Present: true, Location: value}
			continue
		}
		*warnings = append(*warnings, entry.column+": Bedeutung nicht sicher ableitbar; Originalangabe bleibt erhalten.")
	}
	return accessories
}

func depth(raw string, warnings *[]string, axle string) string {
	if raw == "" {
		return ""
	}
	value := strings.TrimSpace(strings.TrimSuffix(strings.ToLower(raw), "mm"))
	value = strings.ReplaceAll(value, ",", ".")
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || number < 0 || number > 20 || strings.EqualFold(value, "nan") {
		*warnings = append(*warnings, "Profiltiefe "+axle+" nicht eindeutig lesbar; Originalangabe bleibt erhalten.")
		return ""
	}
	return strconv.FormatFloat(number, 'f', -1, 64)
}
func decode(raw []byte) (string, string, error) {
	if bytes.HasPrefix(raw, []byte{0xff, 0xfe}) || bytes.HasPrefix(raw, []byte{0xfe, 0xff}) {
		if len(raw)%2 != 0 {
			return "", "", errors.New("UTF-16-Datei enthält unvollständige Zeichen.")
		}
		little := raw[0] == 0xff
		units := make([]uint16, 0, (len(raw)-2)/2)
		for i := 2; i < len(raw); i += 2 {
			var n uint16
			if little {
				n = binary.LittleEndian.Uint16(raw[i : i+2])
			} else {
				n = binary.BigEndian.Uint16(raw[i : i+2])
			}
			units = append(units, n)
		}
		encoding := "UTF-16BE"
		if little {
			encoding = "UTF-16LE"
		}
		return string(utf16.Decode(units)), encoding, nil
	}
	raw = bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	if utf8.Valid(raw) {
		return string(raw), "UTF-8", nil
	}
	// Windows-1252 is common in older workshop exports; all original bytes are retained.
	high := []rune{0x20ac, 0x0081, 0x201a, 0x0192, 0x201e, 0x2026, 0x2020, 0x2021, 0x02c6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008d, 0x017d, 0x008f, 0x0090, 0x2018, 0x2019, 0x201c, 0x201d, 0x2022, 0x2013, 0x2014, 0x02dc, 0x2122, 0x0161, 0x203a, 0x0153, 0x009d, 0x017e, 0x0178}
	var text strings.Builder
	for _, b := range raw {
		if b >= 0x80 && b <= 0x9f {
			text.WriteRune(high[int(b)-0x80])
		} else {
			text.WriteRune(rune(b))
		}
	}
	return text.String(), "Windows-1252", nil
}
