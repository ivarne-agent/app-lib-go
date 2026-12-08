# M0 browser network log

Chromium (playwright-cli), `http://local.altinn.cloud:8000/ttd/go-form-app/`, anonymous start, login through the stack's
test-user picker as Gunnar Skjema (30001, level 2). Captured 2026-12-08 with `playwright-cli requests --static`.

First 17 requests, in order (request 16 was a repeat of the parties call):

    1. [GET] http://local.altinn.cloud:8000/ttd/go-form-app/ => [302] Found
    2. [GET] http://local.altinn.cloud:8000/authentication/api/v1/authentication?goto=http%3A%2F%2Flocal.altinn.cloud%3A8000%2Fttd%2Fgo-form-app => [302] Found
    3. [GET] http://local.altinn.cloud:8000/localtest/api/idporten/authorize?response_type=code&client_id=localtest&redirect_uri=http%3A%2F%2Flocal.altinn.cloud%3A8000%2Fauthentication%2Fapi%2Fv1%2Fupstream%2Fcallback&scope=openid&state=a681db3501a3b8a0316212f1b01086cc&nonce=3853c9fe449b352f95a3740ed119d0f8&code_challenge=hvmz84obU5mc1fmKtNiPItRVBw5sQnA8qzSyQsMwoJM&code_challenge_method=S256 => [200] OK
    4. [POST] http://local.altinn.cloud:8000/localtest/api/idporten/authorize => [302] Found
    5. [GET] http://local.altinn.cloud:8000/authentication/api/v1/upstream/callback?code=5e16865d646a62c0bc4a9edf9d43a8c2&state=a681db3501a3b8a0316212f1b01086cc&iss=http%3A%2F%2Flocal.altinn.cloud%3A8000%2Flocaltest%2Fapi%2Fidporten => [302] Found
    6. [GET] http://local.altinn.cloud:8000/ttd/go-form-app => [301] Moved Permanently
    7. [GET] http://local.altinn.cloud:8000/ttd/go-form-app/ => [200] OK
    8. [GET] http://local.altinn.cloud:8000/ttd/go-form-app/altinn-app-frontend/altinn-app-frontend.css => [200] OK
    9. [GET] http://local.altinn.cloud:8000/ttd/go-form-app/altinn-app-frontend/altinn-app-frontend.js => [200] OK
    10. [GET] https://altinncdn.no/fonts/inter/v4.1/inter.css => [200] OK
    11. [GET] https://altinncdn.no/fonts/altinn-din/altinn-din.css => [200] OK
    12. [POST] http://local.altinn.cloud:8000/ttd/go-form-app/instances?instanceOwnerPartyId=530001&language=nb => [501] Not Implemented
    13. [GET] https://altinncdn.no/fonts/inter/v4.1/Inter-Medium.woff2 => [200] OK
    14. [GET] https://altinncdn.no/fonts/inter/v4.1/Inter-Regular.woff2 => [200] OK
    15. [GET] https://altinncdn.no/img/Altinn-logo-blue.svg => [200] OK
    17. [GET] https://altinncdn.no/img/illustration-help-circle.svg => [200] OK

After request 12 the only repeated request is `GET /ttd/go-form-app/api/v1/parties?allowedtoinstantiatefilter=true`
-> 501, issued in a tight loop (1128 of 1144 requests after about 40 s, still running at about 150 per second; the app
log shows the same). Console: only `Failed to load resource: ... 501` for that URL (185 errors in the capture, none
else; no JS exceptions, no CSP or CORS messages).

Screenshot: `frontend-stuck-at-501.png` (Altinn skeleton "Vent litt, vi henter det du trenger").
