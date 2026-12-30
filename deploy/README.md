# M0 Deployment-Grundlage

## Coolify

- Als Dockerfile Application deployen und intern Port `8080` freigeben.
- `accounts`, `developers` und `api` jeweils auf denselben Web-Service und Zielport 8080 routen.
- `docs` auf einen separaten Service aus `docs/Dockerfile` mit Build-Kontext `docs/` und Zielport `3000` routen. Go-Monolith und Fumadocs werden aus demselben Repository-Stand gebaut, bleiben aber getrennte Container.
- Die Browser-Origins bleiben HTTPS ohne `:8080`; der Port ist nur Coolifys interner Zielport.
- Eine eigene PostgreSQL-Datenbank und einen eigenen DB-User verwenden. `DATABASE_URL` als Runtime-Variable injizieren.
- Die tatsächlichen Coolify-/Traefik-Proxy-CIDRs unter `PLATFORM_TRUSTED_PROXY_CIDRS` eintragen. Ohne diese Freigabe ignoriert die Anwendung Forwarded-Header; ein HTTPS-Aufruf kann intern als HTTP erkannt werden und auf eine `http://`-Login-URL umleiten. Keine pauschalen Netze wie `0.0.0.0/0` eintragen.
- Health Check: `GET /up` auf Port 8080.

Die Domains in Coolify und `PLATFORM_*_URL` müssen übereinstimmen. Environment-Variablen allein richten keine Proxy-Routen ein.

## Migrationen und Betrieb

Migrationen laufen als kontrollierter einmaliger Deployment-Schritt, nicht beim Start jedes Web-Containers. Mit Laravel Go `v0.7.0` wurde `./app migrate --force` gegen die gepinnte CLI geprüft. Das Kommando muss auf einem Release-Build mit geschützter Runtime-Datenbank einmal vor dem Traffic-Switch laufen.

## M0 OIDC-Abnahme

Beide Halogen-Panels leiten Gäste zur benannten `login`-Route. Die Bridge verwendet Discovery, Authorization Code + PKCE, State/Nonce, ID-Token-Prüfung und getrennte Portalmarker in host-only Sessions. Das ID-Token verbleibt für Rauthy Global Logout verschlüsselt in der serverseitigen Session; Access- und Refresh-Tokens werden nicht gespeichert. Vor Produktionsfreigabe den kompletten Browserlogin und lokalen/globalen Logout mit einem autorisierten Staging-Benutzer durchführen. Für `/signed-out` je Portal die exakte Post-Logout-URL im jeweiligen Rauthy-Client registrieren. Secrets nur als Runtime-Variablen setzen und nie in Logs oder Tickets kopieren.

## Manuelle App-Freigabe

Rauthy-Client-Provisionierung bleibt deaktiviert. Erst nach Review den Client manuell in Rauthy anlegen und dessen API-Resource sowie erlaubte Scopes prüfen. Danach kann ein berechtigter Operator den Draft mit `./app developers:activate-application --id=ID --client-id=EXACT_RAUTHY_CLIENT_ID --approved-scopes=dartsbox.profile.read,dartsbox.identity.read --reviewer-user-id=LOCAL_REVIEWER_ID` aktivieren. Die API prüft danach weiterhin App-Status, Client-ID und den für die Route freigegebenen Scope. Bei Vorfall zuerst `./app developers:suspend-application --id=ID --reviewer-user-id=LOCAL_REVIEWER_ID` ausführen und den Rauthy-Client separat deaktivieren.

Laravel Go 0.7.0 und Halogen 0.8.0 sind gepinnt. Halogen 0.8.0 unterstützt Laravel Go 0.7. Siehe [M0-Status](../M0_STATUS.md).
