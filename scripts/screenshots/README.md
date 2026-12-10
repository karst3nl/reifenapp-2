# Screenshots

Die Bilder unter `docs/images/` zeigen ausschließlich **fiktive Testdaten**.
Sie werden bei sichtbaren UI-Änderungen gemeinsam mit der Doku aktualisiert.

## Aufnahmestand

- App-Version: **v0.15.3**
- Desktop: **1440 × 760** für die Startseite, sonst **1440 × 1000**
- Mobil: **390 × 844**
- Firefox im Headless-Modus, reduzierte Bewegung aktiviert

## Motive

| Datei | Zustand |
| --- | --- |
| `startseite.png` | Startseite mit Diagramm, Kapazitätszählern und Aktionen |
| `startseite-mobil.png` | Mobile Startseite |
| `kapazitaet-aktionen.png` | Freier Platz mit Auswahl Neueinlagerung/Reservierung |
| `interaktive-neueinlagerung.png` | Platzwähler mit freien und reservierten Plätzen |
| `interaktiver-radwechsel.png` | Radwechsel-Schritt „Fahrzeug und Bestand prüfen“ |
| `mitarbeiter-admin.png` | Admin-Reiter Mitarbeiter mit KPIs und Tabelle |
| `rangliste-erfolge.png` | Rangliste und Erfolge |

## Reproduktion

1. Testserver mit frischem Datenordner und `-dev` starten.
2. Fiktive Mitarbeiter, Einlagerungen, Reservierungen, eine Auslagerung und einen
   Radwechsel über die HTTP-API anlegen. Keine echten Kundendaten verwenden.
3. Browser im Headless-Modus öffnen, Fenstergröße setzen und die Zustände
   aufrufen:
   - Startseite: `/`
   - Kapazitätsauswahl: Startseite → Zähler **Frei** → Platz anklicken
   - Neueinlagerung: `/storage.html`
   - Radwechsel: `/wheel-change.html?area=C1&number=25`
   - Administration: `/admin.html` → anmelden → **Mitarbeiter**
   - Rangliste: `/ranking.html`
4. Screenshots als PNG speichern und die Dateinamen aus der Tabelle verwenden.
5. Alt-Texte in README und Wiki prüfen.

Die Bilder sollen höchstens etwa 300 KB pro Datei groß sein. Bei größeren
Aufnahmen vor dem Commit komprimieren.
