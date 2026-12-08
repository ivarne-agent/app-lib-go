# M1 browser run: console messages

`playwright-cli console` after each step of the normal flow (login, instantiate, form, 11 PATCHes, reload, app root again, party selection,
instance selection): **Total messages: 0 (Errors: 0, Warnings: 0)** every time. No JS exception, no failed resource.

Only in the deliberate parties-loop run (parties answered 500 by `playwright-cli route`, see `docs/m1-result.md`): the console log had about 2150 lines after 10 s (one per failed request), all of the form

    [ERROR] Failed to load resource: the server responded with a status of 500 (Internal Server Error) @ http://local.altinn.cloud:8000/ttd/go-form-app/api/v1/parties?allowedtoinstantiatefilter=true:0

Run with the Access Management endpoint at a closed port: 0 console messages, one `GET /api/v1/parties` (200).
