# Benutzerhandbuch

Das druckfertige Benutzerhandbuch für Reifenapp 2.0 (Version 0.16.0) liegt als PDF vor:

- [`reifenapp-handbuch.pdf`](reifenapp-handbuch.pdf) – DIN A4, 36 Seiten, zum Ausdrucken und Verteilen.
- [`reifenapp-handbuch.html`](reifenapp-handbuch.html) – Quelle mit Druck-CSS.
- `images/` – aktuelle Screenshots mit ausschließlich fiktiven Testdaten.

## Inhalt

Das Handbuch ist für die tägliche Arbeit gedacht. Im Mittelpunkt stehen
Neueinlagerung, Reservierung, Radwechsel, Auslagerung, Suche, Historie,
Saisonstand, Warnungen und das Drucken von Belegen. Der Adminbereich ist als
eigenes Kapitel am Ende zusammengefasst.

## PDF neu erzeugen

Die PDF wird aus der HTML-Quelle mit WeasyPrint erzeugt. Im Repository ist keine
Build-Abhängigkeit erforderlich; für die Erzeugung genügt eine lokale
Python-Umgebung:

```sh
python3 -m venv .venv-handbuch
.venv-handbuch/bin/pip install weasyprint
.venv-handbuch/bin/weasyprint \
  docs/handbuch/reifenapp-handbuch.html \
  docs/handbuch/reifenapp-handbuch.pdf
```

Die HTML-Quelle verwendet relative Bildpfade. Deshalb immer aus dem
Projektverzeichnis beziehungsweise mit dem Ordner `docs/handbuch/` als Basis
aufrufen.

## Screenshots aktualisieren

Die Bilder unter `images/` wurden mit der aktuellen Oberfläche und fiktiven Daten
aufgenommen. Bei sichtbaren Änderungen an der App:

1. Testserver mit `-dev` und einem löschbaren Datenordner starten.
2. Fiktive Kunden, Radsätze, Reservierungen und einen Radwechsel anlegen.
3. Die Zustände aus `docs/screenshots.md` aufrufen und die Bilder ersetzen.
4. Keine echten Namen, Kennzeichen, Adressen oder Notizen verwenden.
5. PDF neu erzeugen und Alt-Texte prüfen.
