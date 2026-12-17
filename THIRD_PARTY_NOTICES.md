# Hinweise zu Drittkomponenten

Die Projektlizenz in [LICENSE](LICENSE) gilt für die eigenen Beiträge zu Reifenapp:
GNU Affero General Public License v3.0 oder später (AGPL-3.0-or-later),
Copyright (C) 2026 karst3nl and contributors.
Drittkomponenten behalten ihre jeweiligen Lizenzen und Urhebervermerke.
Bei Weitergabe sind die jeweiligen Lizenztexte beizubehalten.
Ausgelieferte Binärdateien geben diese Hinweise mit `reifenapp -license` aus und
liefern sie im laufenden Betrieb unter `/THIRD_PARTY_NOTICES.md` aus.

## SQLite-Treiber

`github.com/mattn/go-sqlite3` v1.14.53 – MIT-Lizenz.
[Upstream](https://github.com/mattn/go-sqlite3/tree/v1.14.53).
Die mitgelieferte SQLite-Engine selbst ist [Public Domain](https://www.sqlite.org/copyright.html).

```text
The MIT License (MIT)

Copyright (c) 2014 Yasuhiro Matsumoto

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## PDF-Bibliothek

`github.com/go-pdf/fpdf` v0.9.0 – MIT-Lizenz.
[Upstream](https://github.com/go-pdf/fpdf/tree/v0.9.0).

```text
MIT License

Copyright (c) 2021 The Go-PDF authors
Copyright (c) 2020 David Barnes
Copyright (c) 2017 Kurt Jung and contributors acknowledged in the documentation

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Eingebettete PDF-Schrift

DejaVu Sans und DejaVu Sans Bold verwenden die Bitstream-Vera-Lizenz; die DejaVu-Ergänzungen sind
Public Domain. Der vollständige Lizenztext und die Urhebervermerke bleiben in
[internal/receipts/fonts/LICENSE.txt](internal/receipts/fonts/LICENSE.txt)
enthalten. Die Schrift wird nicht durch die Projektlizenz (AGPL-3.0) neu lizenziert.

## Open Sans für die Weboberfläche

Open Sans Regular, SemiBold, Bold, Italic und Bold Italic der Open Sans Project
Authors (2020) werden lokal aus `web/fonts/` geladen und mit der Anwendung
ausgeliefert. Die Schrift steht unter der SIL Open Font License 1.1; der
vollständige Lizenztext liegt in [web/fonts/OFL.txt](web/fonts/OFL.txt) und ist
im laufenden Betrieb unter `/fonts/OFL.txt` erreichbar. Open Sans wird nicht
durch die Projektlizenz neu lizenziert.

## Hintergrundbilder im Reifenlauf-Mini-Spiel

Die Diashow im Reifenlauf nutzt acht lokal eingebettete, für die Anzeige
zugeschnittene und als WebP gespeicherte Aufnahmen aus Wikimedia Commons:

- **Mainzer Dom** – `20200302 Mainzer Dom by OlafKosinsky MG 1241.jpg`,
  Olaf Kosinsky, CC BY-SA 3.0 DE,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:20200302_Mainzer_Dom_by_OlafKosinsky_MG_1241.jpg),
  [Lizenz](https://creativecommons.org/licenses/by-sa/3.0/de/).
- **Kurfürstliches Schloss** – `Kurfuerstliches Schloss Mainz 01.JPG`,
  Immanuel Giel, CC BY-SA 4.0,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:Kurf%C3%BCrstliches_Schloss_Mainz_01.JPG),
  [Lizenz](https://creativecommons.org/licenses/by-sa/4.0/).
- **Kirschgarten** – `20200419 Stadtansichten Mainz by OlafKosinsky 6862.jpg`,
  Olaf Kosinsky, CC BY-SA 3.0 DE,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:20200419_Stadtansichten_Mainz_by_OlafKosinsky_6862.jpg),
  [Lizenz](https://creativecommons.org/licenses/by-sa/3.0/de/).
- **Rhein** – `Mainz, view north over Rhine from railroad bridge, 7 swans.jpg`,
  Gerda Arendt, CC0,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:Mainz,_view_north_over_Rhine_from_railroad_bridge,_7_swans.jpg),
  [Lizenz](https://creativecommons.org/publicdomain/zero/1.0/).
- **Marktbrunnen bei Nacht** – `14-02-20-mainz-RalfR-21.jpg`,
  Ralf Roletschek, CC BY 3.0,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:14-02-20-mainz-RalfR-21.jpg),
  [Lizenz](https://creativecommons.org/licenses/by/3.0/).
- **Mainzer Dom bei Nacht** – `14-02-20-mainz-RalfR-23.jpg`,
  Ralf Roletschek, CC BY 3.0,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:14-02-20-mainz-RalfR-23.jpg),
  [Lizenz](https://creativecommons.org/licenses/by/3.0/).
- **Marktplatz** – `Brunnen vor dem Marktplatz in Mainz.jpg`,
  Manuel Fohler, CC BY-SA 3.0,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:Brunnen_vor_dem_Marktplatz_in_Mainz.jpg),
  [Lizenz](https://creativecommons.org/licenses/by-sa/3.0/).
- **Theodor-Heuss-Brücke** – `Mainz-Theodor-Heuss-Bruecke-2005-05-16a.jpg`,
  Heidas, CC BY-SA 3.0,
  [Dateiseite](https://commons.wikimedia.org/wiki/File:Mainz-Theodor-Heuss-Bruecke-2005-05-16a.jpg),
  [Lizenz](https://creativecommons.org/licenses/by-sa/3.0/).

Die Bilder stehen unter ihren jeweiligen Lizenzen und werden nicht durch die
Projektlizenz neu lizenziert.

## Passwort-Hashing und Terminalerkennung

`golang.org/x/crypto` v0.61.0, Paket `bcrypt`, `golang.org/x/term` v0.49.0 und
das indirekt eingebundene `golang.org/x/sys` v0.51.0 – jeweils BSD-3-Clause.
Upstream: [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt),
[term](https://pkg.go.dev/golang.org/x/term) und
[sys](https://pkg.go.dev/golang.org/x/sys). Der folgende Lizenztext gilt für
alle drei Go-Komponenten.

```text
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```
