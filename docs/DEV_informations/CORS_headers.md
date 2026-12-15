# CORS Headers & Middleware Reference (`node/main.go`)

## Overview
When the web dashboard (`http://127.0.0.1:5500`) sends `fetch()` requests to the Go backend nodes (`http://localhost:8081`–`8085`), web browsers enforce **Cross-Origin Resource Sharing (CORS)** security rules because the ports differ.

The `withCORS` middleware in `node/main.go` intercepts incoming requests, handles `OPTIONS` preflight checks, and attaches the required `Access-Control-Allow-*` response headers.

---

## `Access-Control-Allow-*` Response Headers

| Header | Purpose | Example Value |
| :--- | :--- | :--- |
| **`Access-Control-Allow-Origin`** | Specifies which origin(s) (scheme + host + port) are permitted to read responses from the server. | `*` or `http://127.0.0.1:5500` |
| **`Access-Control-Allow-Methods`** | Lists the HTTP methods allowed for cross-origin requests after a preflight check. | `GET, POST, OPTIONS` |
| **`Access-Control-Allow-Headers`** | Lists non-simple request headers (such as `Content-Type` for JSON or `Authorization`) that the client is allowed to send. | `Content-Type, Authorization` |
| **`Access-Control-Allow-Credentials`** | Indicates whether cookies, `Authorization` headers, or TLS client certificates can be included in cross-origin requests. *(Cannot be `true` when `Origin` is `*`.)* | `true` |
| **`Access-Control-Expose-Headers`** | Whitelists custom server response headers so browser JavaScript (`fetch`) can read them. | `X-Leader-Node, X-Term` |
| **`Access-Control-Max-Age`** | Specifies how many seconds the browser can cache a preflight (`OPTIONS`) response before sending another preflight check. | `600` |
| **`Access-Control-Allow-Private-Network`** | Allows requests targeting local/private network addresses (`127.0.0.1`, `localhost`, LAN) when stricter browser Private Network Access checks apply. | `true` |

---

## Preflight (`OPTIONS`) Request Flow
1. **Preflight Check:** Before sending a non-simple request (e.g., `POST` with `Content-Type: application/json`), the browser sends an automatic `OPTIONS` request containing `Access-Control-Request-Method` and `Access-Control-Request-Headers`.
2. **Middleware Response:** `withCORS` responds immediately with `200 OK` and the `Access-Control-Allow-*` permission headers without invoking route handlers.
3. **Actual Request:** Once verified, the browser sends the real `POST` request (`next.ServeHTTP(w, r)`).

---

## Current Configuration in `node/main.go`
* **Allowed Origins:** `*` (all origins permitted for local cluster testing)
* **Allowed Methods:** `GET, POST, OPTIONS`
* **Allowed Headers:** `Content-Type`