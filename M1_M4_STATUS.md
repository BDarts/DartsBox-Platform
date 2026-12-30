# M1–M4 Umsetzung

## M1 – Accounts

- Halogen-Account-Seite zeigt die zuletzt beim verifizierten Rauthy-Login synchronisierten Stammdaten. Unverifizierte E-Mail-Adressen werden nicht persistiert.
- Eigene Sprache (`en`, `de`, `fr`, `it`) und Zeitzone liegen in `user_preferences`; Änderung und Export sind usergebunden.
- Halogens lokaler Logout bleibt unter `/logout`. `/oidc/logout` verwendet Rauthys Discovery-Endsession-URL und das ID-Token aus der verschlüsselten serverseitigen Session.
- Logout-, Login-, Preference-, App- und Privacy-Aktionen erzeugen Audit-Ereignisse. Lokale Exportdaten enthalten Profilcache, Identitätsreferenzen, Präferenzen und Memberships.
- Löschung ist ein gespeicherter manueller Antrag, keine automatische Rauthy- oder Plattformlöschung.

## M2 – API

- `GET /v1/me`, `/me/profile`, `/me/preferences` und `/organizations` sind auf dem API-Host geschützt; `/version` bleibt ein öffentlicher Runtime-Marker.
- Tokens benötigen Rauthy-Signatur via Discovery-JWKS, erlaubten Algorithmus, exakten Issuer, API-Audience, gültige Zeitclaims, `typ=at+jwt`, `sub`, `client_id`, Endpoint-Scope und eine aktive Plattform-App mit freigegebenem Scope.
- Nur synthetische EdDSA-Keys wurden für akzeptierte und negative Tokenfälle verwendet. Es wurde kein echtes Rauthy-Staging-Access-Token und keine Consent-Ablehnung getestet.
- OpenAPI 3.1 liegt in `openapi/v1.yaml`; Redocly lintet den Vertrag. Plattform-Login fordert kein API-Resource an, weil die Portalclients keine API-Tokens benötigen. Externe Clients fordern das konfigurierte `resource` selbst an.
- API-Responses können mit `?include=docs` optional den Docs-Link als `Link: rel="help"`-Header zurückgeben; die Basis-URL ist `PLATFORM_DOCS_URL`.
- Limits sind 60 Requests pro Minute pro IP; Framework-IPv6-Buckets umfassen jeweils ein `/64`.

## M3 – Developers

- Halogen-Seite zeigt Organisationen, Mitglieder und Appstatus. Owner/Admin können vorhandene Membership-Rollen ändern oder Nicht-Owner entfernen; Owner kann Ownership auf bestehende Mitglieder übertragen.
- Owner, Admin und Developer können Web-App-Drafts mit HTTPS-Redirect-URIs und begrenzten DartsBox-Scopes anlegen und einreichen. Native/Loopback-Redirects und E-Mail-Einladungen sind nicht implementiert.
- Operatoren aktivieren manuell angelegte Rauthy-Clients über `developers:activate-application`; die API prüft Client-ID, Appstatus und freigegebene Scopes erneut. `PLATFORM_CLIENT_PROVISIONING_ENABLED=false` bleibt verbindlich.
- `developers:suspend-application` blockiert die Plattform-API sofort; der Rauthy-Client muss zusätzlich separat deaktiviert werden.

## M4 – Betrieb und Docs

- Fumadocs liegt unter `docs/` im selben Repository und hat OAuth-, API-, Security- und Betriebsseiten sowie einen eigenen Node-26-Dockerbuild. CI prüft beide Anwendungen; OpenAPI wird als `docs/public/openapi/v1.yaml` kopiert.
- Coolify-/Migrations-/Backup-/Restore-/Rotations-Runbook wurde ergänzt. `./app migrate --force` wurde mit der gepinnten Laravel-Go-CLI als Hilfekommando verifiziert; Migrationen wurden in Testdatenbanken ausgeführt.
- Kein Produktionsbackup, isolierter Restore, echtes Staging-Consent, globaler Browserlogout oder Datenschutz-Löschlauf wurde aus diesem Workspace durchgeführt. Diese Abnahmen erfordern Deployment- und Rauthy-Zugriff.

## Abweichungen / offene Punkte

1. `DARTSBOX_MONOLITH.md` und `env.example` stimmen beim Rauthy-Issuer überein. Der ältere M0-Bericht enthält dazu noch den historischen Abweichungsvermerk.
2. Die Rauthy-Account-Dashboard-URL ist nicht als Runtime-Konfiguration geliefert. Die Accounts-Seite beschreibt die native Rauthy-Verwaltung, verlinkt aber keine erfundene Route.
3. M3 implementiert keine Einladungszustände oder Mailversand; Memberships können nur vorhandene User betreffen.
4. Privacy deletion bleibt ein manueller Antrag, bis Ownership-Transfer, Rauthy-Löschung, Retention und Audit-Aufbewahrung als operativer Ablauf freigegeben sind.
5. Rauthy-spezifische `dartsbox.*` Scopes und API-Resource-Allowlisten müssen ausserhalb dieses Repositories eingerichtet werden. Die API bleibt bis zur Aktivierung eines geprüften App-Datensatzes geschlossen.
