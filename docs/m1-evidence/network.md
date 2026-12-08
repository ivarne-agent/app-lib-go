# M1 browser run: network log of the Go app next to the .NET capture

Run 2026-12-08, Chromium (Chrome for Testing via `playwright-cli`), test user Gunnar Skjema (30001) at level 3, `ttd/go-form-app` on the
Go runtime, platform stack minimal mode at `http://local.altinn.cloud:8000`. The list is what `playwright-cli requests` reported (non-static
requests: XHR/fetch and document loads; JS/CSS/fonts are filtered out). Request numbers are the tool's. The .NET column is `docs/m1-reference/exchanges`.
Instance guids: first run `6bcde365-...`, second (app root opened again) `992a8713-...`. No request in the normal flow answered 4xx or 5xx.

## Step 1: login, instantiate, form shown (screenshot `01-after-instantiate.png`)

| # | Go: request | Status | .NET exchange | Same? |
|---|---|---|---|---|
| 12 | `POST /instances?instanceOwnerPartyId=530001&language=nb` | 201 | 04 | yes |
| 13 | `GET /instances/530001/{guid}/enriched` | 200 | 05 | yes |
| 14 | `GET /instances/530001/{guid}/enriched` | 200 | 06 | yes (twice, as in .NET) |
| 16 | `GET /api/v1/parties?allowedtoinstantiatefilter=true` | 200 | 07 | yes |
| 19 | `GET /api/authentication/keepAlive` | 200 | 08 | yes |
| 20 | `GET /instances/530001/{guid}/bootstrap-form/Task_1?language=nb` | 200 | 09 | yes |
| 21 | `GET /altinn-app-frontend/schemas/json/layout/layout.schema.v1.json` | 200 | (in `flow.har`, not an exchange file: it is not an app API call) | yes |

(`altinncdn.no/img/Altinn-logo-blue.svg` was also fetched, a third-party static file.)

## Step 2: typing (screenshot `02-form-filled.png`)

Eleven `PATCH /instances/530001/{guid}/data?language=nb`, all **200**, in the order: navn, etternavn, alder, radio ja, kommentar text,
radio nei, add row, row navn, row antall, clear navn, refill navn. .NET: eleven PATCHes, all 200 (exchanges 10 to 20), same fields in the same order.
No 409 or 422.

On screen after the responses: `Fullt navn` showed `Ola NORDMANN` after etternavn (task hook, only from the PATCH response), `Antall totalt` showed 0 after the row was added and 3 after
the quantity (data type hook), the comment field appeared on `ja` and disappeared on `nei` (frontend expression), clearing navn showed the required label
(frontend only; the backend has no validation until M2) and `Fullt navn` became `NORDMANN`, refilling gave `Kari NORDMANN`. `Innsender (parti-id)` was `530001` from the first render (OnInstantiate hook).

## Step 3: reload (screenshot `03-after-reload.png`)

| # | Go: request | Status | .NET exchange |
|---|---|---|---|
| 42 | `GET /instances/530001/{guid}/enriched` | 200 | 22 |
| 44 | `GET /api/v1/parties?allowedtoinstantiatefilter=true` | 200 | 23 |
| 45 | `GET /api/authentication/keepAlive` | 200 | 24 |
| 46 | `GET /instances/530001/{guid}/bootstrap-form/Task_1?language=nb` | 200 | 25 |
| 47 | layout schema | 200 | |

All fields, the radio, the row and the three computed fields were back. Stored in Storage afterwards (read directly, 250 bytes, `application/json`):
`{"etternavn":"Nordmann","alder":42,"harKommentar":"nei","kommentar":"Hei kommentar","fulltNavn":"Kari NORDMANN","eier":"530001","antallTotalt":3,"varer":[{"altinnRowId":"5ef24195-...","navn":"Epler","antall":3}],"navn":"Kari"}`
(`navn` is last because it was removed and set again; see `docs/m1-result.md`, known differences.)

## Step 4: app root again, party selection, instance selection (screenshot `04-instance-selection.png`)

| Go | Status | .NET exchange |
|---|---|---|
| `GET /ttd/go-form-app/` then `POST /instances?...` (new instance `992a8713-...`), `enriched` x2, `parties`, `keepAlive`, `bootstrap-form` | 200/201 | 26 to 32 (same sequence; the app root instantiates again) |
| `GET /party-selection/explained` (page "Hvem vil du sende inn for?"), `parties`, `keepAlive` | 200 | 33 to 35 |
| `GET /instance-selection`, `parties`, `GET /instances/530001/active`, `keepAlive` | 200 | 36 to 39 |

Difference seen on screen: both rows of the instance selection list say "Gunnar Skjema" as "Endret av". .NET showed an empty value for the instance that was last
changed by the system (workflow engine) and the user's name for the one the user had edited. Here the instance is created and its data written with the user's token (no workflow engine
before M3), so `lastChangedBy` is the user. Expected gap.

## Step 5: `GET /api/v1/parties` loop

See `docs/m1-result.md`, "Parties loop". Failing response injected with `playwright-cli route "**/api/v1/parties*" --status=500`: 2118 requests in 10 s.
