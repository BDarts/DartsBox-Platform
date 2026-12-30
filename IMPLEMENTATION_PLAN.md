# DartsBox Platform Implementierungsplan

Die Reihenfolge und Abnahmekriterien folgen `DARTSBOX_MONOLITH.md`. Es wird immer nur der freigegebene Meilenstein umgesetzt.

| Meilenstein | Umfang | Abnahme / Abhängigkeiten |
| --- | --- | --- |
| M0 – Grundlage und Machbarkeit | Laravel-Go-Skeleton, gepinnte Toolchain, Halogen-Panel-Shells, Host-/Config-Isolation, PostgreSQL-Basis, Docker/CI/Health, OIDC-Session-Bridge, minimale `(issuer, subject)`-Zuordnung | Builds und Tests; alle drei Hosts isoliert; Discovery, JWKS, Authorization-Anfragen beider Clients und lokaler OIDC-Negativtest bestätigt. Ein echter Benutzer-Callback bleibt als manuelle Staging-Abnahme offen. |
| M1 – Accounts MVP | Rauthy-Profilcache, lokale Präferenzen, lokale/globale Logout-Flows, Datenschutzexport/-antrag, Audit-Basis | Ownership- und Sessiontests; echter Browser-/Rauthy-Logout bleibt Staging-Abnahme. |
| M2 – API MVP | Signatur/JWKS, exakte konfigurierte Audience, `at+jwt`, Scope und aktive App-Prüfung, User-Endpunkte, OpenAPI, IP-Rate-Limit | Synthetische Token-Negativtests und OpenAPI-Lint; echtes Rauthy-Token und Consent-Tests bleiben stagingabhängig. |
| M3 – Developers MVP | Organisationen, Rollen/Ownership-Transfer, App-Drafts, Redirect-/Scope-Validierung, kontrollierte manuelle Aktivierung | Fremdorg-Zugriffe und Policies geprüft; Einladungen fehlen. Rauthy-Provisionierung bleibt deaktiviert. |
| M4 – Produktionsreife und Docs | Datenschutz-Export/Antrag, Restore-Runbook, Rotation, Fumadocs unter `docs/`, Docker/CI und OpenAPI-Sync | Dokumente und Build sind vorhanden; produktiver Backup-/Restore-Probe und Löschabnahme erfordern Deployment-Zugriff. Fumadocs wird als eigener Container aus demselben Repository gebaut. |
| M5 – Optionale sensible Dienste | Separat analysierte Auszahlungen, Bankdaten oder Hochrisiko-Scopes | Nur nach eigener Anforderungsanalyse und separater Freigabe; nicht Bestandteil des MVP. |

## Aktueller technischer Stand

- Laravel Go `v0.7.0`, Halogen `v0.8.0`, Go `1.27.5`, Node `26.15.1`, npm `11.19.1`. Node wurde von `24.22.1` angehoben, weil das offizielle Halogen-React-Paket Node `>=26` verlangt.
- Details zum M0-Code, offenen Voraussetzungen und Architekturabweichungen stehen in [M0_STATUS.md](M0_STATUS.md).
- Umsetzung und verbleibende externe Abnahmen zu M1–M4 stehen in [M1_M4_STATUS.md](M1_M4_STATUS.md).
