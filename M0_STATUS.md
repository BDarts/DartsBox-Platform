# M0 Status

## Implementiert

- Laravel Go `v0.7.0`, Halogen `v0.8.0`, Go `1.27.5` und Node `26.15.1` sind gepinnt. Node wurde für M3 angehoben, weil das offizielle `@halogenhq/react@0.8.0` Node `>=26` voraussetzt.
- Zwei Halogen-React-Panels (`accounts`, `developers`) verwenden die konfigurierten Hosts und `Path("/")`.
- Die Framework-Konfiguration validiert Produkt-Origin, eindeutige Accounts-/Developers-/API-Hosts, API-Audience und optionale Proxy-CIDRs.
- Accounts-, Developers- und API-Routen sind an die Produkt-Hosts gebunden; API-Routen verwenden `/v1`.
- Globales Trusted-Host-Middleware erlaubt die drei konfigurierten Produkt-Hosts. Forwarded-Header werden nur von konfigurierten Proxy-CIDRs akzeptiert.
- Eine globale Host-/Pfadgrenze liefert für API-Routen auf den Portalhosts 404 und blockiert Portalrouten auf dem API-Host.
- Produktionsstart verweigert fehlende APP_KEY/DATABASE_URL, aktiviertes Debugging, unsichere Session-Cookies, globale Proxy-CIDRs und unvollständig konfigurierte optionale Integrationen.
- OIDC Authorization Code + PKCE für die beiden getrennten Rauthy-Clients: kurzlebige State-/Nonce-/Verifier-Werte in verschlüsselter serverseitiger Session, ID-Token-Signatur/Issuer/Audience/Expiry/Nonce/`azp`-Prüfung und Login ohne lokale Passwortprüfung.
- Lokale Identitätszuordnung über eindeutiges `(issuer, subject)`; gleiche E-Mail mit anderem Subject wird nicht verknüpft. Nicht verifizierte E-Mail-Claims werden nicht gespeichert.
- Portalmarker in jeder angemeldeten Session; die Halogen-Panels weisen Sessions des anderen Portals zurück. Halogen-Logout bleibt lokaler Logout.
- Beide produktiven Client-IDs und ihre exakten Redirect-URIs wurden vom Rauthy-Authorization-Endpunkt akzeptiert (HTTP 200). Discovery und JWKS sind erreichbar.
- Die tatsächliche Umgebung dieser beiden konfigurierten Clients (Staging oder Produktion) ist in den Dateien nicht ausgewiesen. Die Live-Abfrage startete keinen Benutzerlogin und verwendete keine produktiven Credentials.
- Docker Multi-Stage-Build, CI-Grundlage und Coolify-Betriebshinweise sind vorhanden.

## M0-Abnahme / offene manuelle Abnahmen

- Der komplette browserbasierte Login bis zum erfolgreichen Callback wurde nicht mit einem echten Rauthy-Benutzerkonto durchgeführt. Der lokale OIDC-Testserver prüft S256, Code-Verifier, ID-Token-Signatur, Audience, Issuer und Nonce; live wurden Discovery, JWKS und beide Authorization-Anfragen geprüft.
- Die in M0 ursprünglich offene API-Sicherheitsgrenze ist in M2 umgesetzt. Ein echtes Rauthy-Staging-Access-Token und Consent-Verhalten sind weiterhin nicht live geprüft; API-Zugriff bleibt bis zur Aktivierung eines geprüften App-Datensatzes geschlossen.
- Vertrauenswürdige Coolify-/Traefik-Proxy-CIDRs sind nicht bekannt und bleiben leer. Dadurch werden Forwarded-Header nicht akzeptiert.
- Der Deployment-Migrationsbefehl `./app migrate --force` wurde inzwischen mit der gepinnten Laravel-Go-CLI verifiziert.

## Abweichungen von der Architekturvorgabe

1. Die aktuelle Architekturvorgabe und `env.example` stimmen beim Issuer `https://auth.dartsbox.com/auth/v1/` überein. Ein älterer M0-Bericht dokumentierte zwischenzeitlich eine Abweichung; sie besteht im aktuellen Architekturstand nicht.
2. Halogen `WithoutLogin()` verlangt eine Laravel-Go-Route namens `login`; deshalb ist der benannte Einstieg hostungebunden registriert. Der Handler akzeptiert ausschliesslich die Accounts- und Developers-Hosts und wählt pro Host getrennten Client und Callback.
3. Node wurde für die offizielle Halogen-React-Paketanforderung auf `26.15.1` angehoben; Docker und CI verwenden dieselbe Version.

## Befehle

```sh
go test ./...
go vet ./...
go build ./...
npm ci
npm run build
docker build -t dartsbox-platform:m0 .
```
