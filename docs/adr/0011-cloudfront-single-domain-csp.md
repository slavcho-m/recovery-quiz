# ADR 0011: CloudFront as the single origin: no CORS, strict CSP

Status: Accepted (18 Dec 2026)

## Context

The browser app and the API should be one origin, TLS must terminate at the edge, and the page must not load anything from third parties.

## Decision

CloudFront serves `quiz.mickovski.com`. The default behaviour serves the static site from a private S3 bucket through Origin Access Control; `/v1/*` and `/healthz` go to the HTTP API (caching disabled, all viewer headers except Host forwarded). A CloudFront Function rewrites paths without a file extension to `/index.html` so deep links work, and only for the site behaviour, so API errors keep their real status. A response headers policy adds HSTS (2 years), `nosniff`, `X-Frame-Options: DENY`, a referrer policy and this CSP: `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'`. The DNS record at Cloudflare is DNS-only (not proxied), so nothing can be injected in front of the page.

## Alternatives considered

- A separate API host with CORS. Rejected: more configuration, and the browser would make cross-origin calls.
- Proxying through Cloudflare. Rejected: a proxy can inject scripts (a real rum-script incident motivated this), which would break the no-tracking promise.
- Custom error responses (403/404 to index.html). Rejected: they apply to the whole distribution, so a real API 404 would come back as HTML with status 200.

## Consequences

- The client uses relative URLs; there is no CORS configuration to get wrong.
- The fonts are bundled with the app (`@fontsource/figtree`), so `font-src 'self'` is enough.
- A WAF could be attached to this one distribution later.
