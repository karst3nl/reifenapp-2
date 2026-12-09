# Screenshots

Die Bilder unter `docs/images/` zeigen ausschließlich fiktive Testdaten. Sie
werden bei sichtbaren Änderungen der Oberfläche gemeinsam mit README und Wiki
aktualisiert.

## Galerie

### Startseite

![Startseite](images/startseite.png)

### Lagerplatz-Aktionen

![Freie und reservierte Plätze mit Aktionsauswahl](images/kapazitaet-aktionen.png)

### Interaktive Vorgänge

| Neueinlagerung | Radwechsel |
| --- | --- |
| ![Interaktive Neueinlagerung](images/interaktive-neueinlagerung.png) | ![Interaktiver Radwechsel](images/interaktiver-radwechsel.png) |

### Mitarbeiter und Erfolge

| Adminbereich | Rangliste |
| --- | --- |
| ![Mitarbeiterverwaltung](images/mitarbeiter-admin.png) | ![Rangliste und Erfolge](images/rangliste-erfolge.png) |

### Mobil

![Mobile Startseite](images/startseite-mobil.png)

### GitHub-Social-Preview

`images/social-preview.png` ist die Vorlage für die Social Preview des
Repositories (1280 × 640). Sie wird in den GitHub-Repository-Einstellungen
manuell hochgeladen.

## Aufnahmestand

- App-Version: **v0.14.2**
- Desktop: **1440 × 760** für die Startseite, sonst **1440 × 1000**
- Mobil: **390 × 844**
- Firefox im Headless-Modus, reduzierte Bewegung aktiviert

## Reproduktion

1. Frische Entwicklungsdatenbank starten:

   ```bash
   rm -f data/development.sqlite data/development.sqlite-wal data/development.sqlite-shm
   go run . -dev
   ```

2. Fiktive Mitarbeiter, Kunden, Radsätze und Vorgänge anlegen. Keine echten
   Namen, Kennzeichen, Adressen, Notizen oder internen Rechnernamen verwenden.
3. Zustände aufrufen:
   - Startseite: `/`
   - Kapazitätsauswahl: Startseite → Zähler **Frei** → Platz anklicken
   - Neueinlagerung: `/storage.html`
   - Radwechsel: `/wheel-change.html?area=C1&number=25`
   - Administration: `/admin.html` → anmelden → **Mitarbeiter**
   - Rangliste: `/ranking.html`
4. Screenshots als PNG speichern und die Dateinamen aus der Tabelle verwenden.
5. Alt-Texte in README und Wiki prüfen.

Hinweise zur Entwicklungsumgebung: [Entwicklung](entwicklung.md). Bedienung der
gezeigten Bereiche: [Interaktive Vorgänge](interaktive-vorgaenge.md),
[Interaktiver Radwechsel](interaktiver-radwechsel.md),
[Mitarbeiter](mitarbeiter.md), [Erfolge](erfolge.md) und
[PDF-Designer](pdf-designer.md).
