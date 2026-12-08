package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/karst3nl/reifenapp-2/internal/database"
)

// StartPage exposes the visible start page buttons. It never fails hard: if the
// database is unavailable the built-in default layout keeps navigation working.
func StartPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := database.ReadStartPageSettings(r.Context(), db)
		if err != nil {
			settings = database.DefaultStartPageSettings()
		}
		visible := []database.StartPageButton{}
		for _, button := range settings.Buttons {
			if button.Visible {
				visible = append(visible, button)
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, database.StartPageSettings{Buttons: visible})
	}
}

func (a *Admin) startPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var settings database.StartPageSettings
		if !readStorageJSON(w, r, &settings) {
			return
		}
		saved, err := database.SaveStartPageSettings(r.Context(), a.db, settings)
		if errors.Is(err, database.ErrStartPageInput) {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, database.ErrStartPageRevision) {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Startseiten-Konfiguration konnte nicht gespeichert werden."})
			return
		}
		writeJSON(w, 200, saved)
		return
	}
	settings, err := database.ReadStartPageSettings(r.Context(), a.db)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "Startseiten-Konfiguration derzeit nicht verfügbar."})
		return
	}
	writeJSON(w, 200, settings)
}
