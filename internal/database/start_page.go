package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrStartPageInput    = errors.New("Startseiten-Konfiguration ist ungültig.")
	ErrStartPageRevision = errors.New("Die Startseiten-Konfiguration wurde inzwischen geändert. Bitte neu laden.")
	// ErrStartPageValidation is kept as a descriptive alias for callers.
	ErrStartPageValidation = ErrStartPageInput
)

const startPageMaxButtons = 24

var startPageIcons = map[string]bool{
	"wheel": true, "interactive": true, "box": true, "release": true,
	"calendar": true, "history": true, "admin": true, "link": true,
	"star": true, "trophy": true, "medal": true, "bolt": true, "crown": true,
}

var startPageActions = map[string]bool{
	"storage": true, "wheel_change": true, "interactive_wheel_change": true,
	"release": true, "reservation": true, "history": true, "admin": true,
}

type StartPageButton struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Icon    string `json:"icon"`
	Kind    string `json:"kind"`
	Action  string `json:"action"`
	URL     string `json:"url"`
	Visible bool   `json:"visible"`
}

type StartPageLayout struct {
	Buttons []StartPageButton `json:"buttons"`
}

type StartPageSettings struct {
	Buttons  []StartPageButton `json:"buttons"`
	Revision int               `json:"revision,omitempty"`
}

// DefaultStartPageSettings mirrors the built-in action buttons of the start page.
func DefaultStartPageSettings() StartPageSettings {
	return StartPageSettings{
		Buttons: []StartPageButton{
			{Key: "wheel_change", Label: "Radwechsel", Icon: "wheel", Kind: "builtin", Action: "wheel_change", Visible: true},
			{Key: "interactive_wheel_change", Label: "Interaktive Radwechsel", Icon: "interactive", Kind: "builtin", Action: "interactive_wheel_change", Visible: true},
			{Key: "storage", Label: "Neueinlagerung", Icon: "box", Kind: "builtin", Action: "storage", Visible: true},
			{Key: "release", Label: "Auslagerung", Icon: "release", Kind: "builtin", Action: "release", Visible: true},
			{Key: "reservation", Label: "Reservierung", Icon: "calendar", Kind: "builtin", Action: "reservation", Visible: true},
			{Key: "history", Label: "Historie", Icon: "history", Kind: "builtin", Action: "history", Visible: true},
			{Key: "admin", Label: "Administration", Icon: "admin", Kind: "builtin", Action: "admin", Visible: true},
		},
		Revision: 1,
	}
}

func startPageInputError(format string, args ...any) error {
	return fmt.Errorf("%w %s", ErrStartPageInput, fmt.Sprintf(format, args...))
}

func validStartPageURL(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) || r == '\\' {
			return false
		}
	}
	lower := strings.ToLower(value)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		parsed, err := url.Parse(value)
		return err == nil && parsed.Host != "" && (strings.EqualFold(parsed.Scheme, "http") || strings.EqualFold(parsed.Scheme, "https"))
	}
	return strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//")
}

func validateStartPageButtons(buttons []StartPageButton) ([]StartPageButton, error) {
	if len(buttons) > startPageMaxButtons {
		return nil, startPageInputError("Es sind höchstens %d Buttons erlaubt.", startPageMaxButtons)
	}
	result := make([]StartPageButton, 0, len(buttons))
	visible := 0
	actions := map[string]bool{}
	for index, button := range buttons {
		button.Key = strings.TrimSpace(button.Key)
		button.Label = strings.TrimSpace(button.Label)
		button.Icon = strings.ToLower(strings.TrimSpace(button.Icon))
		button.Kind = strings.ToLower(strings.TrimSpace(button.Kind))
		button.Action = strings.ToLower(strings.TrimSpace(button.Action))
		button.URL = strings.TrimSpace(button.URL)

		labelLength := utf8.RuneCountInString(button.Label)
		if labelLength < 1 || labelLength > 40 {
			return nil, startPageInputError("Beschriftung von Button %d muss zwischen 1 und 40 Zeichen lang sein.", index+1)
		}
		for _, r := range button.Label {
			if unicode.IsControl(r) {
				return nil, startPageInputError("Beschriftung von Button %d enthält unzulässige Zeichen.", index+1)
			}
		}
		if !startPageIcons[button.Icon] {
			return nil, startPageInputError("Symbol von Button %d ist nicht erlaubt.", index+1)
		}
		if button.Key == "" {
			if button.Kind == "builtin" && button.Action != "" {
				button.Key = button.Action
			} else {
				button.Key = "custom_" + strconv.Itoa(index+1)
			}
		}
		if utf8.RuneCountInString(button.Key) > 64 {
			return nil, startPageInputError("Interner Schlüssel von Button %d ist zu lang.", index+1)
		}
		for _, r := range button.Key {
			if unicode.IsControl(r) {
				return nil, startPageInputError("Interner Schlüssel von Button %d enthält unzulässige Zeichen.", index+1)
			}
		}

		switch button.Kind {
		case "builtin":
			if !startPageActions[button.Action] {
				return nil, startPageInputError("Aktion von Button %d ist nicht erlaubt.", index+1)
			}
			if actions[button.Action] {
				return nil, startPageInputError("Die Aktion %q darf nur einmal verwendet werden.", button.Action)
			}
			actions[button.Action] = true
			button.URL = ""
		case "custom":
			button.Action = ""
			if button.URL == "" {
				return nil, startPageInputError("Button %d benötigt eine URL.", index+1)
			}
			if !validStartPageURL(button.URL) {
				return nil, startPageInputError("URL von Button %d muss mit http://, https:// oder / beginnen.", index+1)
			}
		default:
			return nil, startPageInputError("Zielart von Button %d ist ungültig.", index+1)
		}
		if button.Visible {
			visible++
		}
		result = append(result, button)
	}
	if visible < 1 {
		return nil, startPageInputError("Mindestens ein Button muss sichtbar sein.")
	}
	return result, nil
}

func ReadStartPageSettings(ctx context.Context, db *sql.DB) (StartPageSettings, error) {
	var layout string
	var revision int
	err := db.QueryRowContext(ctx, "SELECT layout,revision FROM start_page_settings WHERE id=1").Scan(&layout, &revision)
	if err != nil {
		return StartPageSettings{}, err
	}
	var parsed StartPageLayout
	if err = json.Unmarshal([]byte(layout), &parsed); err != nil {
		return StartPageSettings{}, err
	}
	if parsed.Buttons == nil {
		parsed.Buttons = []StartPageButton{}
	}
	return StartPageSettings{Buttons: parsed.Buttons, Revision: revision}, nil
}

func SaveStartPageSettings(ctx context.Context, db *sql.DB, settings StartPageSettings) (StartPageSettings, error) {
	if settings.Revision < 1 {
		return StartPageSettings{}, ErrStartPageRevision
	}
	buttons, err := validateStartPageButtons(settings.Buttons)
	if err != nil {
		return StartPageSettings{}, err
	}
	layout, err := json.Marshal(StartPageLayout{Buttons: buttons})
	if err != nil {
		return StartPageSettings{}, err
	}
	result, err := db.ExecContext(ctx, "UPDATE start_page_settings SET layout=?,revision=revision+1,updated_at=? WHERE id=1 AND revision=?", string(layout), time.Now().UTC().Format(time.RFC3339Nano), settings.Revision)
	if err != nil {
		return StartPageSettings{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return StartPageSettings{}, err
	}
	if affected != 1 {
		return StartPageSettings{}, ErrStartPageRevision
	}
	settings.Buttons = buttons
	settings.Revision++
	return settings, nil
}
