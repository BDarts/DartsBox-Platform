# DartsBox Platform - Implementierungsanleitung für Codex

**Stand:** 30. Dezember 2026
**Status:** Verbindliche Architekturvorgabe; Implementierungsstand M0–M4 siehe `M0_STATUS.md` und `M1_M4_STATUS.md`.
**Konfigurationsvorlage:** `.env.example` im selben Verzeichnis.

## 1. Auftrag und verbindliche Entscheidungen

Baue die zentrale DartsBox Platform als **modularen Monolithen mit Laravel Go**. Verwende Halogen Go für geeignete Portaloberflächen. Es handelt sich um das offizielle Laravel für Go, nicht um Goravel, PHP Laravel oder Laravel Rust.

Accounts, Developers und API sind drei öffentliche Produktoberflächen derselben Anwendung. Sie teilen eine Codebasis, interne Geschäftslogik, eine PostgreSQL-Datenbank und grundsätzlich ein gemeinsames Release. Sie sind keine drei unabhängigen Microservices.

- Rauthy ist bereits installiert und bleibt der einzige Identity Provider. Aktueller Issuer: `https://auth.dartsbox.com/auth/v1/`.
- Fumadocs liegt im Unterverzeichnis `docs/` desselben Code-Repositories. Es bleibt eine separate Next.js-Anwendung, ein eigener Container und ein eigener Deployment-Service; Go-Monolith und Docs werden aus demselben Repository-Stand gebaut und gemeinsam versioniert.
- Die eigene Darts-App bleibt ein separates Elixir/Phoenix-Projekt. Sie verwendet die öffentlichen OIDC- und API-Schnittstellen wie andere Clients.
- Verwende bestehendes Coolify für Hosting, Reverse Proxy und TLS.
- Verwende vorhandenes Wasabi für private Plattformdateien, falls benötigt. Rauthys vorhandener Profilbild-Bucket bleibt unabhängig.
- Baue nicht die Darts-Spielengine, Live-Scoring-Funktionen, Turnierverwaltung oder ein neues Auth-System in diesen Monolithen ein.

**Arbeitsweise für Codex:** Lies zuerst die vorhandenen Repository-Anweisungen und inspiziere das Projekt. Erstelle einen kleinen Implementierungsplan, implementiere nur den jeweils beauftragten Meilenstein, führe Tests aus und dokumentiere offene Punkte. Frage bei fehlenden sicherheitsrelevanten Produktentscheidungen nach. Ersetze keine bestehenden funktionierenden Komponenten ohne Auftrag.

### 1.1 Umgang mit jungen Frameworks

Laravel Go und Halogen Go entwickeln sich rasch. Die offiziellen Dokumentationen sind die Referenz. Vor der Implementierung:

1. Verifiziere die tatsächlich verfügbaren Releases von Laravel Go, Halogen, Go und dem JavaScript-Toolchain.
2. Wähle kompatible, möglichst stabile Versionen und fixiere sie in `go.mod`, `go.sum`, dem Frontend-Lockfile und Container-Builds.
3. Generiere das offizielle Laravel-Go-Grundgerüst und behalte seine Konventionen sowie den echten Bootstrap.
4. Erstelle eine kleine technische Machbarkeitsprüfung für Host-Routing, Halogen mit eigenem OIDC-Login, PostgreSQL, Cookie-Isolation und Token-Prüfung.
5. Erfinde keine Framework-Methoden oder Konfigurationsnamen. Passe Beispiele in diesem Dokument an die installierten APIs an. Falls eine benötigte Integration fehlt oder produktionsuntauglich ist, dokumentiere das Hindernis und schlage eine sichere Lösung vor.
6. Betrachte eine veröffentlichte Version 1.0 nicht automatisch als Nachweis produktiver Reife. Prüfe Upgrade-Pfade, Sicherheitsupdates und Tests.

## 2. Zielarchitektur

```mermaid
flowchart TB
  U[Benutzer] --> A[Accounts]
  U --> D[Developers]
  X[Externe Apps und Phoenix Darts-App] --> R[Rauthy OIDC]
  A --> R
  D --> R
  X --> P[Öffentliche REST API]
  subgraph M[Ein Laravel Go Monolith]
    A --> S[Application Services und Policies]
    D --> S
    P --> T[Token- und Scope-Prüfung]
    T --> S
    S --> Q[PostgreSQL]
    S --> W[Optionale Wasabi-Ablage]
    S --> I[Rauthy Adapter]
  end
  I --> R
  P -. OpenAPI Artefakt .-> F[Fumadocs unter docs/; separater Container]
```

Accounts und Developers rufen die Application Services direkt aus serverseitigen Handlern auf. Sie müssen keine HTTP-Anfragen an die eigene API über das Internet stellen. Die öffentliche API besitzt separate REST-Handler und eine eigene Sicherheitsgrenze, nutzt aber dieselben Services und Policies.

### 2.1 Produktdomains

Die folgenden DartsBox-Domains sind vorgeschlagene Produktionswerte. Sie wurden nicht als bereits registrierte oder eingerichtete Domains bestätigt. Verwende ausschliesslich konfigurierte Hosts, keine fest kodierten Produktions-URLs im Anwendungscode.

| Produkt    | Beispiel-URL                         | Zuständigkeit                                                        |
| ---------- | ------------------------------------ | -------------------------------------------------------------------- |
| Accounts   | `https://accounts.dartsbox.com`      | Persönliches Konto, Profil, Datenschutz, verbundene Apps             |
| Developers | `https://developers.dartsbox.com`    | Entwicklerorganisationen, App-Registrierung, OAuth-Clients, Webhooks |
| API        | `https://api.dartsbox.com`           | Versionierte öffentliche REST API                                    |
| Docs       | `https://docs.dartsbox.com`          | Fumadocs, OpenAPI-Referenz, Integrationsanleitungen                  |
| Auth       | `https://auth.dartsbox.com/auth/v1/` | Bestehender Rauthy-Issuer, keine Routen im Monolithen                |

**Wichtig:** Alle drei Monolith-Domains zeigen über Coolify auf denselben Container-Port 8080. `docs.dartsbox.com` zeigt auf den separat gebauten Next.js-Container aus `docs/` auf Port 3000. Auth zeigt auf Rauthys eigenes Deployment. Ein späterer Wechsel des Rauthy-Hostnamens oder Issuers ist eine eigenständige Migrationsaufgabe, unter anderem wegen OIDC-Identitäten und Passkeys.

## 3. Repository und Modulgrenzen

Die hier gezeigten Verzeichnisse sind ein Zielbild. Behalte die Konventionen des tatsächlich generierten Laravel-Go-Grundgerüsts. Verwendete Paketnamen und Dateistruktur dürfen angepasst werden, solange die Modulgrenzen erhalten bleiben.

```text
DartsBox-Platform/
├── main.go
├── bootstrap/
│   └── app.go
├── config/
│   └── platform.go
├── routes/
│   ├── web.go
│   ├── accounts.go
│   ├── developers.go
│   ├── api.go
│   └── health.go
├── panels/
│   ├── accounts/              # Halogen Panel + eigene Kontoseiten
│   └── developers/           # Halogen Panel + Custom Pages
├── handlers/
│   ├── accounts/
│   ├── developers/
│   └── api/v1/
├── models/                    # Laravel-Modelle / Persistenzzuordnung
├── internal/
│   ├── platformconfig/       # Typisierte Konfiguration, Host-/URL-Ableitung
│   ├── identity/             # Rauthy-Identitäten, OIDC Session Bridge
│   ├── profiles/             # Zusätzliche appübergreifende Profildaten
│   ├── organizations/        # Entwicklerteams und Mitgliedschaften
│   ├── applications/         # Registrierte Drittanbieter-Apps, Freigabeprozess
│   ├── authorization/        # Actor, Policies, Scopes, Token-Prüfung
│   ├── privacy/              # Datenexport, Widerrufsabläufe
│   ├── audit/                # Sicherheitsrelevante Audit-Ereignisse
│   ├── webhooks/             # Optional, erst mit geplantem Meilenstein
│   ├── integrations/
│   │   ├── rauthy/            # OIDC, JWKS, begrenzte Management-API
│   │   └── storage/           # Optionaler S3-Adapter
│   └── jobs/                 # Asynchrone Aufgaben
├── database/
│   ├── migrations/
│   └── seeders/
├── resources/
│   └── ...                    # React / Inertia / Styling gemäss Skeleton
├── public/
├── openapi/
│   └── v1.yaml
├── tests/
│   ├── integration/
│   └── e2e/
├── deploy/
│   └── README.md
├── .env.example
├── .gitignore
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

### 3.1 Abhängigkeitsregeln

- Handler und Panels orchestrieren HTTP, Forms und UI. Sie enthalten keine kritische Geschäftslogik.
- Application Services kapseln Use Cases und Transaktionen. Sie erhalten einen expliziten authentifizierten Actor und prüfen Berechtigungen für jede Aktion.
- Fachmodule besitzen ihre Daten und Regeln. Keine zyklischen Imports. Zugriff aus anderen Modulen über klar definierte Aufrufgrenzen.
- Persistenz kann mit dem nativen Laravel-Go-ORM implementiert werden. Verwende gezielte Repository-Interfaces insbesondere an Modulgrenzen, bei externen Diensten oder wenn Testbarkeit dies erfordert; vermeide pauschale Abstraktionen um jede ORM-Operation.
- Panels dürfen keine unkontrollierten CRUD-Operationen auf sensiblen Tabellen anbieten. Alle Änderungen laufen durch dieselben autorisierten Use Cases wie API-Zugriffe.
- Drittanbieteradapter enthalten keine Fachlogik. Keine direkte SQL-Verbindung zu Rauthys Hiqlite.
- Vermeide frühe Microservices, Kubernetes, separate Event-Broker und Redis, solange kein nachgewiesener Bedarf besteht.

## 4. Konfiguration und Host-Routing

### 4.1 Eine typisierte Konfiguration

Die Datei `.env.example` beschreibt alle initialen Runtime-Variablen. `APP_*`, `SERVER_*`, `DATABASE_URL`, `SESSION_*`, `CACHE_STORE` und `QUEUE_CONNECTION` sind nach aktuellem Dokumentationsstand Laravel-Go-Konfiguration. Alle `PLATFORM_*`-Variablen sind bewusst **eigene Projektvariablen**. Implementiere deren Mapping in `config/platform.go` bzw. `internal/platformconfig` explizit; sie werden nicht automatisch vom Framework ausgewertet.

- Lade alle Werte zentral beim Start, parse und validiere sie.
- Produkt-URLs sind Origins: Schema, Host, optionaler öffentlicher Port für lokale Entwicklung. Kein Pfad, Query, Fragment, Userinfo oder abschliessender Slash.
- In Produktion nur HTTPS; lokale HTTP-Ausnahmen ausschliesslich bei `APP_ENV=local` oder `testing`.
- Leite die drei Routing-Hosts mit `net/url` aus den drei Produkt-URLs ab. Überprüfe, dass die Hostnamen verschieden sind. Keine doppelten HOST-Variablen mit widersprüchlichen Werten.
- `APP_URL` entspricht der Accounts-URL als Fallback. Links zwischen Produkten nutzen immer die passende Produkt-URL oder eine hostgebundene Named Route.
- Leite Callback-URLs aus dem jeweiligen Portal-Origin und `/oidc/callback` ab. Der API-Audience-Identifier ist ein exakter registrierter Identifier, nicht der Issuer und nicht automatisch die OIDC-Client-ID.
- Der Rauthy-Issuer darf einen Pfad und einen abschliessenden Slash enthalten. Vergleiche ihn exakt mit Discovery und `iss` im Token. Keine stille Normalisierung.
- Fehlende Pflicht-URLs, Secrets, ungültige Produkt-Hosts, ungültige CIDRs oder inkonsistente aktivierte Integrationen müssen den produktiven Start mit einer verständlichen Fehlermeldung verhindern. Niemals Secret-Werte ausgeben.
- Optional deaktivierte Dienste benötigen keine Secrets. Aktivierung ohne vollständige Konfiguration muss fehlschlagen.
- Werte aus der Deployment-Umgebung sind die produktive Quelle. Keine `.env` mit Geheimnissen in Git, Docker-Images, Frontend-Bundles, OpenAPI oder Logs.

### 4.2 Routing pro Host

Registriere alle Produkt-Routen hostgebunden. Laravel Go dokumentiert `Domain(...).Group(...)` und `APIPrefix`; Halogen Go dokumentiert mehrere Panels mit `Domain(...)` und `Path("/")`.

| Host                              | Routen                                                                                          | Sicherheitsgrenze                                     |
| --------------------------------- | ----------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| Accounts                          | `/`, `/profile`, `/privacy`, `/connected-apps`, `/oidc/login`, `/oidc/callback`, `POST /logout` | Web-Session, CSRF, Self-Service-Policies              |
| Developers                        | `/`, `/organizations`, `/applications`, `/oidc/login`, `/oidc/callback`, `POST /logout`         | Web-Session, CSRF, Organisations- und App-Policies    |
| API                               | `/v1/*`, optional `/v1/openapi.json`                                                            | Stateless Bearer-Token, Scopes, Audience, Rate Limits |
| Alle konfigurierten Produkt-Hosts | `/up`; optionale Readiness-Route `/ready`                                                       | Keine sensiblen Diagnoseinfos                         |

Die Pfade sind die verbindlichen Zielrouten; Halogen-generierte Resource-Slugs dürfen nach Prüfung konsistent angepasst werden. Ergänze getrennte Backchannel-Logout-Callbacks, sobald dieser Flow implementiert wird.

Konfiguriere die API-Routen mit `APIPrefix: "/v1"`, damit kein zusätzliches `/api` entsteht. Beschränke die Gruppe auf den API-Host. Die eigentliche Dokumentationswebsite wird nicht im Monolithen geroutet.

**Sicherheitsregeln:**

- Konfiguriere Laravel Gos Trusted-Host-Middleware so, dass genau die drei Monolith-Hosts zulässig sind. Die Default-Regeln für `APP_URL` reichen für Geschwister-Subdomains möglicherweise nicht aus.
- Vertraue Forwarded-Headern nur von den tatsächlich eingesetzten Traefik-IP-Adressen bzw. möglichst engen, geprüften Netzen. Verwende `PLATFORM_TRUSTED_PROXY_CIDRS` und die dokumentierte Proxy-Konfiguration der verwendeten Version. Kein globales Vertrauen und kein `0.0.0.0/0`.
- Unbekannte Hosts und Routen auf dem falschen Host werden abgewiesen (400 oder 404). Keine Catch-all-Weiterleitung. Vermische API- und Panel-Middleware nicht.
- Prüfe Halogen-Assets und Callback-/Logout-Routen auf allen vorgesehenen Hosts. Verhindere Kollisionen mit familienweiten Wildcard-Routen.
- Ein Framework-Health-Endpunkt kann vor Middleware ausgeführt werden; er soll ausschliesslich einen minimalen Status liefern. Readiness prüft mindestens die eigene Datenbank und keine unnötige Abhängigkeit von gerade erreichbarem Rauthy.
- CORS ist standardmässig restriktiv. Server-zu-Server-Clients brauchen kein CORS. Falls Browser-API-Aufrufe hinzukommen, erlaube definierte Origins und benötigte Methoden/Headers nur für `/v1/*`; keine Credentials mit Wildcard-Origin.

### 4.3 Lokale Entwicklung

Beispiel: `accounts.dartsbox.test:8080`, `developers.dartsbox.test:8080`, `api.dartsbox.test:8080` auf Loopback auflösen. Lokal `APP_ENV=local`, eigene DB, eigene Schlüssel und registrierte OIDC-Testclients benutzen. Für rein lokale HTTP-Entwicklung müssen Cookies explizit passend eingestellt sein; bevorzuge lokale TLS-Domains. Rauthys erlaubte Callback-URLs und HTTP-Ausnahmen prüfen. Keine produktive Rauthy-Client-Konfiguration oder Tokens aus Produktion in automatischen Tests verwenden.

## 5. Rauthy: Authentifizierung und Session Bridge

### 5.1 OIDC-Clients

Im bestehenden Rauthy Admin Dashboard zwei eigenständige Confidential Clients anlegen:

| Client-ID (Vorschlag) | Erlaubte Redirect-URI                           |
| --------------------- | ----------------------------------------------- |
| `dartsbox-accounts`   | `https://accounts.dartsbox.com/oidc/callback`   |
| `dartsbox-developers` | `https://developers.dartsbox.com/oidc/callback` |

Client-Secrets separat erzeugen und nur in Coolify hinterlegen. Genau passende Redirect- und Logout-URLs, ohne Wildcards. Für Staging und lokale Entwicklung getrennte Clients. Accounts und Developers sollen nicht denselben Client verwenden. Externe Apps, öffentliche Native Apps und SPAs brauchen jeweils eine eigene Client-Konfiguration mit dem passenden Clienttyp; kein Client-Secret in öffentlichen Clients.

Discovery aktuell: `https://auth.dartsbox.com/auth/v1/.well-known/openid-configuration`. Im Code den konfigurierten Issuer verwenden und Discovery daraus beziehen, statt Token- oder JWKS-Endpunkte fest zu kodieren.

### 5.2 Login

1. Portal leitet über `/oidc/login` zu Rauthy um.
2. Erzeuge kryptografisch zufällige `state`, `nonce` und PKCE-Verifier (S256). Speichere sie kurzlebig, einmalig, serverseitig und portalgebunden.
3. Verwende Authorization Code Flow mit PKCE. Fordere nur benötigte Scopes an.
4. Callback prüft State und tauscht Code serverseitig gegen Tokens.
5. Validiere ID Token mit einer etablierten OIDC-Bibliothek, z.B. `github.com/coreos/go-oidc/v3/oidc` plus `golang.org/x/oauth2` (kompatible Version und vollständigen Validierungsumfang prüfen). Prüfe Signatur, erlaubten Algorithmus, exakten Issuer, Audience, Ablauf, Nonce sowie gegebenenfalls `azp`. Bei UserInfo muss `sub` mit dem ID Token übereinstimmen.
6. Verknüpfe den Benutzer anhand von `(issuer, subject)`. Eindeutiger Datenbank-Constraint. Niemals allein anhand der E-Mail-Adresse verknüpfen.
7. Lege bei erster Anmeldung eine lokale Identitätsreferenz an, nicht ein zweites Passwortkonto. Bei Login lokale Session-ID rotieren. Tokens ausschliesslich serverseitig verschlüsselt speichern, wenn sie benötigt werden.
8. Nutze nur eine erlaubte relative Return-URL des aktuellen Portals. Kein Open Redirect. Fehlerbehandlung ohne Token, Callback-Code oder personenbezogene Daten im Log.

### 5.3 Halogen-Anbindung

- Zwei Panels mit eindeutigen IDs `accounts` und `developers`, eigener Navigation, eigener Zugangsregel und `Domain(configuredHost).Path("/")`.
- Gemeinsame React-Renderer-/Design-Tokens. Renderer und Packages nach den offiziellen Halogen-Instruktionen registrieren.
- In Halogen den nativen Passwort-Login durch die Rauthy-OIDC-Route ersetzen; die dokumentierte `WithoutLogin`-Option ist ein möglicher Ansatz. Erstelle einen hostgebundenen Login-Einstieg, der auch Halogens Named-Route-/Session-Anforderungen erfüllt.
- Der lokale User-Adapter muss die aktuelle Laravel-Go-/Halogen-Schnittstelle `Authenticatable` kompatibel erfüllen. Keine lokale Registrierung, kein Password Reset und keine lokale MFA für Rauthy-Identitäten. Deaktiviere öffentliche lokale Login-Pfade; keine Dummy-Passwörter und keine Hintertüren.
- Rauthy übernimmt Passwort, Passkeys, MFA, Identitätsverifikation und Registrierung. Verweise bei Account-Sicherheitsfunktionen an das Rauthy-Account-Dashboard, bis geeignete Self-Service-Schnittstellen integriert sind.
- Prüfe den kompletten Login-, Session- und Logout-Ablauf zuerst in einem Prototyp. Halogen verwendet einen eigenen Middleware-Stack. Umschliesse die Panel-Routen nicht blind mit dem Standard-Web-/Inertia-Stack.

### 5.4 Sessions und Logout

- Host-only-Cookies, `Secure`, `HttpOnly`, `SameSite=Lax`, Pfad `/`. Kein Cookie-Domain-Wildcard wie `.dartsbox.com`. Verwende eigene produktive `APP_KEY` und verschlüsselte, serverseitige Datenbank-Sessions.
- Jede Portal-Session muss Portal bzw. Client-ID tragen; reject bei falschem Host/Portal. Beide Portale teilen die Rauthy-SSO-Session über Browser-Redirect, nicht durch das Kopieren von Session-Cookies. Ein zweiter Portalbesuch kann ohne erneute Passworteingabe erfolgen.
- Private Schreiboperationen benötigen CSRF-Schutz und autorisierte Services. Keine Auth-Tokens in localStorage, URL-Querystrings oder Inertia Shared Props.
- Lokaler Logout entfernt die entsprechende Session. Globaler Logout leitet an Rauthys per Discovery ermittelten Logout-Mechanismus weiter, falls unterstützt.
- Bei späterem Backchannel Logout: Logout-Token nach Spezifikation verifizieren, Replay verhindern und passende lokale Sessions über `sid` bzw. `sub` plus Client-Kontext invalidieren. Sperrungen und Rechteentzug müssen auch bestehende Sessions beachten. SSO allein bedeutet nicht automatisch Single Logout.

## 6. Accounts

Accounts ist das persönliche Benutzerportal, nicht der Identity Provider. Es soll sich wie ein eigenes, hochwertiges DartsBox-Kundenportal anfühlen. Halogen eignet sich für strukturierte Verwaltungsbereiche; individuell gestaltete React-/Inertia-Seiten für Profilübersicht und Datenschutz sind ausdrücklich erwünscht.

### 6.1 Umfang

| Bereich             | Initial                                       | Später                                                          |
| ------------------- | --------------------------------------------- | --------------------------------------------------------------- |
| Startseite          | Name, Avatar, verifizierte E-Mail, Links      | Sicherheitsaktivitäten                                          |
| Persönliches Profil | Lesen aus Rauthy, eigene Plattformpräferenzen | Geprüfter Self-Service-Adapter für Rauthy-Änderungen            |
| Adresse             | Anzeige nur bei notwendiger Berechtigung      | Bearbeiten via abgesicherte Schnittstelle                       |
| Verbundene Apps     | Link zu nativer Rauthy-Verwaltung             | Eigene Darstellung und Widerruf, falls passende API verifiziert |
| Datenschutz         | Transparente Erklärung und Kontakt            | Export, Account-Löschung mit Workflow                           |
| Bankverbindungen    | Nicht implementieren                          | Eigenes sicheres Auszahlungsmodul                               |

Benutzer dürfen ausschliesslich ihre eigenen Daten verändern, sofern kein explizit autorisierter delegierter Zugriff vorliegt. Änderungen an Rauthy-Profilen und Einwilligungen benötigen eine verifizierte Self-Service-Schnittstelle oder einen minimal berechtigten serverseitigen Management-Adapter mit Ownership-Prüfung. Ohne passende sichere Schnittstelle Rauthys native Kontoseite verwenden. Erfinde keine Rauthy-Endpunkte.

### 6.2 Datenquellen

Rauthy ist Quelle für Login-Identität, Name, E-Mail, verifizierten Status, dort gespeicherte Adresse, Sprache, Profilbild und weitere bewusst im IdP verwaltete Attribute. Die Plattform ist Quelle für fachliche Zusatzdaten, Einstellungen, Organisationen, Entwickler-Apps und Freigabeprozesse. Vermeide doppelt editierbare Stammdaten.

Lokale Caches für Anzeigezwecke sind optional; führe einen Zeitstempel der letzten Synchronisierung und einen klaren Refresh-Pfad ein. Nie aus einer veralteten Profilkopie eine sicherheitskritische Entscheidung ableiten. Private Rauthy-Bilder nicht pauschal öffentlich schalten. URL/Upload-Berechtigungen, Caching und Zugriff separat prüfen; ein eventuell nötiger Bildproxy darf keine beliebigen URLs abrufen.

## 7. Developers

Halogen ist die bevorzugte Oberfläche für die Entwicklerverwaltung mit formular- und tabellenbasierten Funktionen.

### 7.1 Entwicklerorganisationen

- Jeder Entwickler meldet sich über Rauthy an; eine Entwicklerorganisation ist ein eigener fachlicher Datensatz.
- Rollen pro Organisation: `owner`, `admin`, `developer`, `viewer` (initiale Rollen, bei Bedarf präzisieren).
- Organisationsmitgliedschaften bestimmen den Zugriff. Nie eine vom Request gelieferte `organization_id` ohne serverseitige Prüfung akzeptieren.
- Ein Benutzer kann Mitglied mehrerer Organisationen sein. Eine Organisation kann viele Apps besitzen.
- Owner-Wechsel, Einladungen, App-Löschung und Credential-Verwaltung erhalten eigene Policies und Audit-Einträge.

### 7.2 App-Registrierung

Initial manuell verwaltete Rauthy-Clients; keine öffentliche Dynamic Client Registration. Die spätere Selbstregistrierung läuft über einen überprüften Prozess:

1. Entwickler legt einen App-Entwurf an: Name, Beschreibung, Website, Datenschutz-URL, Kontakt, Clienttyp, Redirect-URIs und angefragte Scopes.
2. Validierung der URLs, zulässigen Scopes und Organisationsberechtigungen. Sichere Ausnahmen für Native-/Loopback-Redirects nur nach OIDC-Regeln.
3. Statusmodell `draft -> pending_review -> active`; zusätzlich `rejected`, `suspended`, `revoked`. `rauthy_admin` reviews submitted applications in the Developers portal, approves a subset of requested scopes, and records reviewer and time. Rauthy client provisioning remains manual and must happen before activation.
4. Geprüfte Anträge werden über einen serverseitigen Rauthy-Adapter provisioniert. `PLATFORM_CLIENT_PROVISIONING_ENABLED=false` ist initial verbindlich.
5. Speichere Rauthys Client-ID und Provisionierungsstatus. Verwende idempotente Verarbeitung, Retry und Reconciliation; externe API-Aufrufe sind nicht Teil derselben PostgreSQL-Transaktion.
6. Zeige ein Confidential-Client-Secret nur bei Ausgabe einmalig, nie wieder in Tabellen oder Logs. Rotation hat einen eigenen Flow und invalidiert alte Credentials gemäss Rauthy-Fähigkeit. Speichere Secret-Material nur falls notwendig verschlüsselt; niemals administrative Secrets an externe Entwickler geben.
7. Automatisierte Provisionierung muss bei Teilfehlern sicher scheitern. Suspension muss zukünftige Token-Ausstellung stoppen und API-Zugriff entsprechend sperren.

Rauthy-Managementzugriffe laufen ausschliesslich serverseitig, mit minimalen API-Key-Rechten und expliziter Allowlist der erlaubten Operationen. Native Admin-Rollen in Rauthy sind nicht dasselbe wie DartsBox-Organisationsrollen. Kein öffentliches Proxying beliebiger Rauthy-Admin-Requests.

### 7.3 Späterer Ausbau

App-Logos, verifizierte Publisher, Änderungsprüfung, Client-Rotation, Sandbox-/Production-Trennung, API-Verbrauch, Webhooks, Request-Analytics und App-Review-UI. Ein separates internes Admin-Panel kann später innerhalb derselben Codebasis ergänzt werden, aber ist nicht Teil der drei initialen öffentlichen Hosts.

## 8. Öffentliche API

### 8.1 Schnittstellenvertrag

REST + JSON, Versionierung unter `/v1`, OpenAPI als versioniertes Artefakt. Verwende stabile opaque IDs (z.B. UUID), UTC-Timestamps und konsistente Pagination. Plane einen einheitlichen Fehlervertrag (z.B. RFC 9457 Problem Details mit stabilen Fehlercodes). Keine internen ORM-Modelle oder unkontrollierten Claims serialisieren.

Zur Kompatibilität leiten unversionierte API-Pfade auf dem API-Host mit HTTP 307 zur aktuellsten Version weiter. Methode und Query-Parameter bleiben erhalten. Unbekannte Pfade innerhalb der aktuellen API-Version liefern RFC-9457-Problem-Details als JSON.

Initiale Routen (nur mit tatsächlich implementierter Fachlogik freischalten):

| Methode | Pfad                          | Berechtigung                                                                         |
| ------- | ----------------------------- | ------------------------------------------------------------------------------------ |
| GET     | `/v1/me`                      | Gültiges delegiertes Access Token für die Plattform-API, minimaler Identitätszugriff |
| GET     | `/v1/me/profile`              | `dartsbox.profile.read`                                                              |
| GET     | `/v1/me/preferences`          | `dartsbox.preferences.read`                                                          |
| GET     | `/v1/organizations`           | `dartsbox.organizations.read` und tatsächliche Mitgliedschaft                        |
| GET     | `/v1/openapi.json` (optional) | Öffentliche Spezifikation ohne Geheimnisse                                           |

Die `dartsbox.*`-Scopes sind eigene geplante Scopes. Lege sie vor Verwendung in Rauthy an und konfiguriere Client-Allowlisten; sie sind keine eingebauten Rauthy-Scopes. Definiere bei `/v1/me` im Vertrag einen bewusst minimalen Identifikator, z.B. `dartsbox.identity.read`, sobald dieser Endpoint öffentlich eingesetzt wird. Die externe API bietet zunächst keine Mutation von Profildaten oder App-Verwaltung; diese geschehen über Portal-Use-Cases. Spätere Schreibendpunkte benötigen separate Write-Scopes, Nutzerberechtigungen, Eingabevalidierung und Auditing.

### 8.2 Access-Token-Prüfung

Die API nimmt ausschliesslich für sie ausgestellte Access Tokens an, niemals ID Tokens und niemals Accounts-/Developers-Portal-Session-Cookies. Direkte Top-Level-HTML-Navigationen dürfen einen separaten API-Host-OIDC-Flow starten; dessen Access Token liegt ausschliesslich serverseitig in der verschlüsselten, host-only API-Session. Server-/API-Clients ohne HTML-Navigation erhalten weiter 401 ohne Bearer Token. Der first-party Accounts-Client ist explizit nur für `dartsbox.identity.read` und `dartsbox.profile.read` vertraut. Nutze eine gepflegte JWT/OIDC-Implementierung mit verifizierten JWKS und Algorithmus-Allowlist oder authentifizierte Introspection, je nach Rauthy-Tokentyp. Eine ID-Token-Verifikation allein ist kein Resource-Server-Verifier.

- `iss` entspricht exakt `PLATFORM_OIDC_ISSUER`.
- `aud` muss `PLATFORM_API_AUDIENCE` enthalten. Rauthys Allowed Resources/Default Audiences und RFC-8707-`resource` in der Autorisierungsanfrage passend konfigurieren und am realen Token testen. Verwende nicht einfach die Portal-Client-ID als Audience oder einen grosszügigen Fallback.
- Signatur, erlaubter Algorithmus, zeitliche Claims und erwarteter Token-Typ prüfen. JWKS mit begrenztem Cache und kontrolliertem Refresh bei Key Rotation. Bei nicht prüfbarem Token fail closed.
- Tatsächlich gewährte Scopes aus validiertem Token bzw. Introspection lesen. Keine Berechtigung aus dem ursprünglichen angefragten Scope-String ableiten.
- Token-Clientidentität gemäss tatsächlich ausgestellten Rauthy-Claims oder Introspection verifizieren, ohne unbestätigte Claim-Namen vorauszusetzen. App-Status und zulässige Scopes/Resources serverseitig prüfen.
- Delegierter Benutzerzugriff und Client-Credentials strikt trennen. User-Endpunkte akzeptieren keine rein maschinellen Tokens. Subject-Mapping mit verifiziertem Issuer, Client-Kontext und Ownership.
- Für jeden Endpunkt zusätzlich ressourcenbezogene Policies prüfen. Scope ist eine Obergrenze, keine automatische Freigabe sämtlicher Datensätze.
- 401 für fehlende/ungültige Tokens, 403 für fehlende Berechtigungen (gegebenenfalls 404 gegen Enumeration), 429 bei Rate Limit. Keine Browser-Login-Redirects in der API.
- Rate Limits pro Client und User, nach Bedarf auch vertrauenswürdig ermittelte IP; DB-basierter Cache initial möglich. Limitgrössen nach Lasttests und Produktanforderungen festlegen.

### 8.3 Login, Consent und optionale Daten

DartsBox wird anderen Anwendungen als OIDC-Login angeboten. Sie registrieren einen eigenen Client und integrieren einen gebrandeten «Mit DartsBox anmelden»-Button. Der Button startet den normalen OIDC Authorization Code Flow mit PKCE zu Rauthy.

Rauthy hat eine native Consent-Funktion. Prüfe sie auf der eingesetzten Version und aktiviere sie im separaten Rauthy-Deployment, sofern noch deaktiviert, über `CONSENT_ENABLE=true`. Das ist **keine** Variable der Laravel-Go-App. Vor Änderung Backups und Auswirkungen auf bestehende Refresh Tokens überprüfen. Der normale Portal-Logout soll nur die lokale DartsBox-Sitzung beenden und Rauthy angemeldet lassen, damit eine erteilte Freigabe beim nächsten Portal-Login wiederverwendet werden kann. Vollständiger Rauthy-Logout ist eine separate bewusste Aktion; aktuelle Rauthy-Versionen können danach erneut den Consent-Block anzeigen.

Für direkte Browseraufrufe der API startet der Login über `https://api.dartsbox.com/login`. Dafür nutzt die API den vorhandenen vertraulichen Accounts-Rauthy-Client mit zusätzlicher exakter Callback-URL `https://api.dartsbox.com/oidc/api/callback` (für andere Umgebungen entsprechend deren `PLATFORM_API_URL`). Erlaube auf diesem Client den API-Audience-Identifier und die Scopes `dartsbox.identity.read` sowie `dartsbox.profile.read`. Der API-Host speichert das Access Token in seiner eigenen verschlüsselten Session; Accounts-/Developers-Cookies werden nicht geteilt. Die first-party Client-Ausnahme gilt nur für diese beiden Read-Scopes. Andere API-Clients bleiben am Application-Review gebunden.

- Default Scopes externer Apps minimal halten (typischerweise `openid`). Default Scopes sind bei Rauthy nicht einzeln abwählbar.
- Erlaubte Scopes pro Client beschränken. Optionale Scopes wie `profile`, `email`, `address` und `phone` explizit anfordern und Benutzer sie ablehnen lassen.
- Standard-`profile` umfasst mehrere Claims. Wenn eine feinere Auswahl erforderlich ist (z.B. Profilbild ja, Geburtsdatum nein), entwerfe getrennte Scopes/Claims oder API-Felder und teste Rauthys tatsächliches Mapping. Der Benutzer kann nicht automatisch jeden Claim eines Standardscope einzeln deaktivieren.
- Fachliche Daten bleiben ausserhalb von OIDC-Tokens und werden über gescope-te API-Endpunkte bereitgestellt.
- Widerruf muss künftigen Zugriff begrenzen. Bereits ausgestellte selbstenthaltene JWTs können bis Ablauf gültig bleiben; plane kurze Laufzeiten und geeignete Introspection/Revocation-Checks vor sensiblen Aktionen. Bereits kopierte Drittdaten werden nicht automatisch gelöscht.
- Nutzer können verbundene Apps und Freigaben transparent sehen, bei Bedarf zunächst in Rauthy statt in einer eigenen UI. Validierung und tatsächlicher Widerruf sind Abnahmetests.
- E-Mail-Adresse, Adresse und weitere sensible Profildaten nur bei notwendiger Freigabe; externe Apps müssen fehlende optionale Daten vertragen.
- Bankverbindungen sind **nicht** Teil des Login-Claims, UserInfo-Payloads, normalen Profilscopes oder des MVP. Bevorzugt externe Auszahlungen durch einen geeigneten Zahlungsdienst ohne Weitergabe der IBAN. Falls später notwendig: eigenständige verschlüsselte Ablage, separate geprüfte Scopes und Client-Allowlist, Schritt-für-Schritt Datenschutzkonzept, Step-up-Authentifizierung, Zugriffsaudit und gesonderte API. Keine sensiblen Zahlungsdaten in Logs oder Tokens.

## 9. Datenbank

Eine eigene PostgreSQL-Datenbank für die Plattform, eigener DB-User und eigene Migrationen. Keine Wiederverwendung von Rauthys internen Datenstrukturen. Eine vorhandene PostgreSQL-Instanz in Coolify kann genutzt werden, sofern separate DB und Berechtigungen eingerichtet werden.

### 9.1 Geplante Tabellen

| Tabelle                                   | Zweck / wesentliche Constraints                                                                             |
| ----------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `users`                                   | Lokale User-ID, Status, Zeitstempel; keine Rauthy-Passwörter                                                |
| `identities`                              | user_id, issuer, subject; UNIQUE(issuer, subject), FK user_id                                               |
| `user_preferences`                        | Lokale Sprache/benutzerspezifische Präferenzen, UNIQUE(user_id)                                             |
| `organizations`                           | ID, Name, Status, Zeitstempel                                                                               |
| `organization_memberships`                | organization_id, user_id, role, UNIQUE(organization_id,user_id)                                             |
| `applications`                            | Organisation, Display-Name, Status, Clienttyp, optional registrierte Rauthy-Client-ID (unique wenn gesetzt) |
| `application_redirect_uris`               | App, exakte URI, eindeutige Kombination                                                                     |
| `application_scope_requests`              | App, Scope, beantragt/freigegeben/abgelehnt, Reviewer und Zeit                                              |
| `audit_events`                            | Actor, Aktion, Ressourcentyp/ID, Ergebnis, Zeitpunkt, Request-ID, redigierte Metadaten                      |
| `sessions`, Cache- und Job-Tabellen       | Nach den nativen Laravel-Go-Drivers und Generatoren                                                         |
| `outbox_events`                           | Erst bei asynchronen Integrationen, Zustell-/Retry-Status und eindeutige Idempotenz-ID                      |
| `webhook_endpoints`, `webhook_deliveries` | Erst bei Webhook-Meilenstein                                                                                |

Erzeuge nur Tabellen des jeweils aktuellen Meilensteins, nicht sämtliche Zukunftsfeatures. Nutze FK-Constraints, gezielte Indizes, UTC und explizite Lösch-/Aufbewahrungsregeln. Sichere Mandantentrennung mit Services, SQL-Abfragen und Integrationstests. Externe Consent Grants verbleiben autoritativ in Rauthy; keine dezentrale Datenbankkopie, die divergierende Freigaben erzeugt.

### 9.2 Transaktionen und Hintergrundjobs

Standardmässig PostgreSQL für Sessions, Cache und Queues verwenden, sobald dafür erforderliche Framework-Migrationen eingerichtet sind. Kein Redis als zusätzliche Pflichtkomponente.

- Datenbankänderung und Outbox-Event in derselben Transaktion, falls externer Seiteneffekt erforderlich ist.
- Worker idempotent, begrenzte Retries mit Backoff, Dead-letter-/Failed-Job-Nachvollziehbarkeit.
- Bei Webhooks SSRF-Schutz gegen interne/Link-Local-Netze und Redirect-Umgehung, HTTPS, signierte Events mit Zeitstempel, Retry- und Replay-Schutz.
- IO-/HTTP-Aufrufe mit Timeouts. Secrets aus der Umgebung und nicht in serialisiertem Job-Payload.
- Bei Rauthy-Ausfall keine neuen Logins; bestehende Sessions dürfen nur innerhalb definierten Gültigkeitsgrenzen weiterlaufen. Kritische Änderungen, die Rauthy benötigen, scheitern sicher.

## 10. Fumadocs und OpenAPI

Fumadocs liegt unter `docs/` im Platform-Repository und wird als eigener Next.js-Container gebaut. Der Laravel-Go-Dienst publiziert `openapi/v1.yaml` als maschinenlesbaren, versionierten Vertrag; `scripts/sync-openapi-docs.sh` synchronisiert ihn nach `docs/public/openapi/v1.yaml`. Nutze einen dokumentierten Generator, sofern das tatsächlich eingesetzte Laravel Go kompatible OpenAPI-Integration bietet. Andernfalls verwende eine gepflegte Contract-first-Spezifikation plus Tests zwischen Schema und echten HTTP-Routen.

- Spezifikation enthält echte Server-URLs der jeweiligen Umgebung, Security Schemes, Scopes, Fehler, Beispiele ohne PII und Pagination.
- CI validiert die OpenAPI-Datei und erkennt inkompatible Änderungen an stabilen Endpunkten.
- Docs und API-Vertrag werden aus demselben Repository-Stand gebaut. Öffentliche Docs benötigen keinen Zugriff auf Plattform-Secrets.
- API-Clients können mit `?include=docs` optional einen `Link: rel="help"` auf die API-Referenz anfordern; die URL kommt aus `PLATFORM_DOCS_URL`.
- SDKs erst bei stabilen Endpunkten aus dem Vertrag ableiten. Darts-App kann mit Assent (OIDC) und einem HTTP-Client (API) integrieren.

## 11. Coolify-Deployment

### 11.1 Ressourcen

Erstelle eine Coolify Application aus dem Git-Repository mit Dockerfile Build Pack. Initial reicht ein einzelner Web-Container, eine PostgreSQL-Datenbank (intern erreichbar) und vorhandenes Rauthy. Bei echten asynchronen Jobs kommt ein separater Worker-Prozess hinzu, der dasselbe Image und Release verwendet. Ein Worker ist kein eigenständiger fachlicher Microservice.

| Coolify-Einstellung | Zielwert                                                              |
| ------------------- | --------------------------------------------------------------------- |
| Resource            | Application aus eigenem Git-Repository                                |
| Build Pack          | Dockerfile                                                            |
| Exposed Port        | 8080                                                                  |
| Ports Mappings      | Keine öffentlichen Host-Port-Mappings                                 |
| Health Check        | GET `/up`, interner Port 8080                                         |
| Persistent Storage  | Kein App-Volume für stateless Web; DB mit eigenem persistenten Volume |
| TLS                 | Durch Coolify / Traefik                                               |
| Environment         | Runtime-Werte aus `.env.example`, echte Secrets separat               |
| Deployment          | Zunächst manuell oder nach erfolgreichen CI-Tests                     |

DNS für alle drei Produkt-Hosts auf den Coolify-Proxy zeigen lassen. In Coolify **jede Domain dem gleichen Web-Service zuweisen**, jeweils mit internem Zielport 8080. In der UI mit separat auswählbarem Port:

```text
https://accounts.dartsbox.com:8080
https://developers.dartsbox.com:8080
https://api.dartsbox.com:8080
```

Je nach Coolify-Version werden die Domains einzeln eingetragen oder zusammen als kommaseparierte Liste dargestellt. Der öffentliche Browser nutzt HTTPS/443 ohne `:8080`. Der Port im Coolify-Domainfeld ist das Routing-Ziel im Container und gehört **nicht** in die publizierten `PLATFORM_*_URL`-Werte.

`docs.dartsbox.com` wird als eigene Coolify Application aus demselben Repository-Stand gebaut: Build-Kontext und Dockerfile-Verzeichnis `docs/`, Container-Port `3000`. Es ist ein separater Next.js-Service ohne Plattform-Datenbank- oder Rauthy-Secrets. Beide Services werden gemeinsam versioniert, aber als getrennte Container gebaut und gestartet.

**Die .env-Variablen allein erzeugen keine Traefik-Domainrouten.** Verwende sie als Konfigurationsquelle der Anwendung und halte die drei Coolify-Domainzuordnungen passend. Dokumentiere dies in `deploy/README.md` und prüfe es mit einem Smoke Test. Keine selbst geschriebenen Traefik-Labels, solange Coolify die Domains verwalten kann. Falls später Docker Compose verwendet wird, alle Variablen explizit übergeben, Domains am Web-Service auswählen und niemals Worker/DB öffentlich routen.

### 11.2 Container-Build

Codex soll ein tatsächlich buildbares Multi-Stage-Dockerfile passend zum generierten Projekt liefern:

1. Pinne kompatible Go- und Node-Versionen. Frontend mit Lockfile reproduzierbar bauen (z.B. `npm ci`, `npm run build`, sofern die gewählte Toolchain npm verwendet).
2. Build der Assets muss vor dem Go-Compile erfolgen, wenn Assets eingebettet werden. Offizielle Build-Anleitung beachten.
3. Baue die Go-Anwendung mit `go build -o app .` oder dem nachweislich korrekten Projekt-Entry.
4. Runtime mit nicht-privilegiertem Benutzer, CA-Zertifikaten, gegebenenfalls TZ-Daten und nur benötigten Runtime-Dateien. Falls ein Driver CGO erfordert, Build/Runtime entsprechend wählen; nicht pauschal CGO deaktivieren.
5. Web-Start über das kompilierte Binary ohne Argumente, `SERVER_HOST=0.0.0.0` und `SERVER_PORT=8080`. SIGTERM und Graceful Shutdown testen.
6. Produktionsgeheimnisse werden erst zur Laufzeit injiziert, nicht als Build-Args. Alle Runtime-Assets und Migrationen müssen nachgewiesenermassen im finalen Image enthalten sein.

Halogens eingebauten Renderer bevorzugen; ein zusätzlicher Node-SSR-Prozess ist nicht automatisch erforderlich. Fumadocs erhält `docs/Dockerfile` und einen getrennten Build-Kontext; es läuft nicht im Laravel-Go-Container.

### 11.3 Datenbankmigrationen und Worker

- Migrationen als kontrollierten, einmaligen Deployment-Schritt vor Freigabe der neuen Version ausführen, nicht parallel beim Start mehrerer Instanzen. Der dokumentierte Produktionsbefehl ist `./app migrate --force`; beim gewählten Release in CI prüfen.
- Bei Rolling Updates abwärtskompatible Expand/Contract-Migrationen; alte und neue Revisionen können kurz parallel laufen.
- Wenn Queues verwendet werden, dasselbe Image mit `./app queue:work` als separaten internen Prozess/Service starten; bei jedem Release aktualisieren. Worker bekommt DB-/Integrationsvariablen, jedoch keine öffentliche Domain.
- Falls zeitgesteuerte Jobs nötig werden, einen kontrollierten Scheduler vorsehen, der `./app schedule:run` einmal pro Minute ausführt. Keine Mehrfachausführung bei mehreren Instanzen ohne geprüfte Sperre.
- Prüfe diese CLI-Kommandos anhand der gepinnten Version.
- Backups der PostgreSQL-Datenbank regelmässig erstellen und Restore erproben. Keine produktive DB beim Redeploy löschen. `APP_KEY`, relevante Verschlüsselungsschlüssel und Rauthy-Secrets getrennt gesichert halten.

## 12. Security, Observability, Tests

### 12.1 Mindestanforderungen

- Least Privilege für API-Clients, Rauthy-Management-Keys und DB-User; sichere Rotation.
- OWASP-orientierte Validierung, CSRF für Browser, SSRF- und Open-Redirect-Schutz, SQL-Parameterisierung.
- Serverseitige Autorisierung auch bei direkten Resource-Endpunkten, nicht bloss UI-Visibility. Keine Rollenzuweisung durch untrusted Client-Claims.
- `APP_DEBUG=false` in Produktion; sensible Responses `Cache-Control: no-store`. Geeignete CSP, Referrer-Policy, HSTS am HTTPS-Proxy und sichere Cookies überprüfen.
- Logs strukturiert, Request-ID, Status, Route, Dauer und Client-ID soweit angemessen. Niemals Authorization-Header, Token, Passwörter, Secrets, vollständige Bankdaten oder unnötige PII.
- Audit-Ereignisse für Freigaben, Widerruf, sensitive Änderungen, App-Review, Credential-Operationen und Organisationsrollen.
- Readiness/Liveness, Metriken für Fehlerraten, Latenz, DB, OIDC-, Queue- und Integrationsfehler; Alerts definieren. Keine zusätzliche Monitoring-Infrastruktur vor Bedarf.
- Datenminimierung, klarer Lösch- und Exportprozess, Aufbewahrung nach Produktanforderungen. Datenschutzrechtliche Freigabe vor öffentlichem Launch und sensiblen Datenflüssen.

### 12.2 Abnahmetests

| Testfall                                             | Erwartung                                                       |
| ---------------------------------------------------- | --------------------------------------------------------------- |
| Alle drei Hosts führen zum selben Container          | Jeweilige UI/API, extern HTTPS                                  |
| Unbekannter Host / Route auf falschem Host           | Abgewiesen; keine fremde Oberfläche                             |
| Login auf Accounts, dann Developers                  | Zweite unabhängige Portal-Session per Rauthy-SSO                |
| Manipulierter State / Nonce / PKCE                   | Login schlägt fehl                                              |
| E-Mail geändert, gleicher verifizierter Issuer/Sub   | Weiterhin derselbe lokale Benutzer                              |
| Gleiche E-Mail, anderer Issuer/Sub                   | Keine automatische Kontoverknüpfung                             |
| Fremder Organisationsdatensatz                       | Kein Zugriff; auch per manipuliertem Request                    |
| Fehlendes, abgelaufenes oder falsch signiertes Token | 401                                                             |
| ID Token oder Token für andere Audience an API       | 401                                                             |
| Gültiges Token ohne notwendigen Scope                | 403; keine Daten                                                |
| Optionale Adresse im Consent verweigert              | Weder geschützter Claim noch API-Daten                          |
| Widerruf / App-Suspension                            | Nach definiertem Revocation-Vertrag kein neuer Zugriff          |
| Lokaler Logout und globaler Logout                   | Explizit getrennt und korrekt implementiert                     |
| Erzwungener direkter Halogen-Schreibrequest          | Policies/CSRF verhindern unberechtigte Aktion                   |
| Redeployment                                         | DB, erforderliche Session-Daten, Konfiguration bleiben erhalten |
| Secret-Verhalten                                     | Keine Secrets in API, HTML, Assets, Logs oder OpenAPI           |
| API-Vertrag                                          | Tatsächliche Responses entsprechen dem OpenAPI-Schema           |

Schreibe Unit Tests für fachliche Services und Policies, Integrationstests mit PostgreSQL, Token-/OIDC-Negativtests sowie Browser-E2E-Tests für die kritischen Portal-Flows. Verwende Test-Keys, Mock-Provider und vor dem Launch zusätzlich einen Rauthy-Staging-Client. `go test ./...` und passende Frontend-/Contract-Tests müssen erfolgreich sein.

## 13. Umsetzungsplan

### M0: Projektgrundlage und Machbarkeit

- Offizielles Laravel-Go-Projekt, gepinnte Dependencies, Halogen installieren.
- Konfigurationsmapping, drei Host-Routen, leere gebrandete Panels mit eigener Domain.
- Dockerfile, CI, DB-Verbindung und Health Checks.
- OIDC-Session-Bridge mit zwei Rauthy-Testclients prüfen. Kein Developer-CRUD oder Bankmodul.

**Done:** Lokaler Build und Tests, Domains/Health/Host-Isolation funktionieren. Rauthy-SSO mit sicheren host-only Sessions ist getestet. Tatsächliche Implementierung gegen die gepinnten Framework-APIs verifiziert.

### M1: Accounts MVP

- Identity-Mapping, Profilanzeige, eigene Präferenzen.
- Eigenes Kontodesign, Rauthy-Sicherheits-/Freigabelinks, sichere Session- und Logout-Logik.
- Berechtigungstests und Audit-Basis.

### M2: API MVP

- Access-Token- und Audience-Validierung, Scopes, minimale User-Endpoints.
- OpenAPI-Vertrag, Rate Limits und Contract Tests.
- Erste externe Test-App (z.B. Phoenix) verbindet sich über «Mit DartsBox anmelden».
- Echte Consent-Tests für erlaubte/verweigerte Scopes.

### M3: Developers MVP

- Organisationen, Mitglieder und App-Entwürfe als Halogen-Resources.
- App-Review zunächst manuell, exakte Redirect-URIs und erlaubte Scopes dokumentieren.
- Rauthy-Provisionierung erst nach Freigabe und verifizierten erforderlichen API-Rechten.

### M4: Produktionsreife und Docs

- Datenschutz, Backup-/Restore-Test, Betriebsrunbook, sichere Credential-Rotation.
- Fumadocs mit OIDC-Quickstart, Scope-Erklärung, API-Referenz und Beispielen.
- Weitere geprüfte Features (Webhooks, Exporte, Analytics) nach Bedarf.

### M5: Optionale sensible Dienste

- Nur nach separater Anforderungsanalyse: Auszahlungen, Bankdaten, Hochrisiko-Scopes. Kein automatisches Implementieren aus dieser Anleitung.

## 14. Konkreter erster Auftrag an Codex

Arbeite in kleinen, reviewbaren Änderungen. Beginne ausschliesslich mit M0, wenn der Benutzer keinen anderen Meilenstein vorgibt. Nutze die mitgelieferte `.env.example` als Config-Contract und ergänze eine lokale Beispielumgebung ohne produktive Secrets.

Liefere nach M0:

- Repository-Struktur und tatsächliche Framework-/Toolchain-Versionen.
- Verifizierten Bootstrap mit getrennten Hosts, Halogen-Panels und OIDC-Session-Bridge.
- Buildbares Dockerfile und lokale/stagingfähige Testumgebung.
- Geprüfte Config-Validierung und produktionssichere Defaultwerte.
- Coolify-Anleitung mit allen drei Domains, interner Portzuordnung, DB-Anbindung und Migrationen.
- Testbefehle und Resultate, Liste verbleibender Risiken bzw. fehlender Entscheidungen.

Implementiere keine Dummy-Sicherheitslogik, die im produktiven Build ungeschützte Features freischaltet. Test-Fixtures ausschliesslich in Testumgebungen halten. Falls die Rauthy-Instanz oder die echten Clients nicht verfügbar sind, dokumentiere den blockierten Live-Test, liefere reproduzierbare lokale Tests und behaupte nicht, die Produktionsintegration sei bestätigt.

## 15. Offizielle Referenzen

Bei Implementierungsbeginn erneut prüfen und die Dokumentation der gepinnten Version verwenden. Die Architekturbeispiele oben sind Anforderungen, keine Garantie für alle gegenwärtigen oder späteren Framework-APIs.

- Laravel Go: [Installation](https://laravel.com/go/docs), [Routing](https://laravel.com/go/docs/routing), [Middleware](https://laravel.com/go/docs/middleware), [Sessions](https://laravel.com/go/docs/session), [Deployment](https://laravel.com/go/docs/deployment), [Queues](https://laravel.com/go/docs/main/queues), [Scheduler](https://laravel.com/go/docs/main/scheduling).
- Halogen Go: [Installation](https://halogenhq.dev/go/docs/main/getting-started/installation), [Panels](https://halogenhq.dev/go/docs/main/panels), [Mehrere Panels und Domains](https://halogenhq.dev/go/docs/main/panels/multiple-panels), [Request Lifecycle](https://halogenhq.dev/go/docs/main/concepts/request-lifecycle), [Guest Access](https://halogenhq.dev/go/docs/main/users-and-access/guest-access).
- Rauthy: [OIDC Basics und Resource Indicators](https://sebadob.github.io/rauthy/work/oidc_basics.html), [Config inklusive Consent](https://sebadob.github.io/rauthy/config/config.html), [API Keys](https://sebadob.github.io/rauthy/work/api_keys.html), [Releases](https://github.com/sebadob/rauthy/releases).
- Coolify: [Domains](https://coolify.io/docs/core/networking/domains), [Environment Variables](https://coolify.io/docs/services/configuration/environment-variables), [Docker Compose](https://coolify.io/docs/services/configuration/docker-compose).
- [Fumadocs](https://fumadocs.dev/).
- Standards: [OpenID Connect Core](https://openid.net/specs/openid-connect-core-1_0.html), [OAuth Security BCP (RFC 9700)](https://www.rfc-editor.org/rfc/rfc9700), [Resource Indicators (RFC 8707)](https://www.rfc-editor.org/rfc/rfc8707), [Problem Details (RFC 9457)](https://www.rfc-editor.org/rfc/rfc9457).

### Zusammenfassung der Architektur

Ein Code-Repository mit dem Laravel-Go-Monolithen und der Fumadocs-Anwendung, drei produktbezogene Monolith-Hosts, zwei Halogen-Panels, einer eigenen PostgreSQL-Datenbank, gemeinsamen Fachservices und getrennten Web-/API-Sicherheitsgrenzen. Fumadocs bleibt ein eigener Container und Deployment-Service; Rauthy und die Phoenix Darts-App bleiben unabhängige Projekte. Keine unnötige Infrastruktur. Sicherheitsrelevante Features erst nach nachweisbarer Integration freigeben.
