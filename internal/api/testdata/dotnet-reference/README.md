Captured 2026-12-08 from the localtest-v2 stack and the .NET reference app `ttd/dotnet-form-app`
(docs/m1-reference). User 30001 (Gunnar Skjema), party 530001, level 3.

- `platform-profile.json`: `GET /profile/api/v1/users/30001`
- `platform-register-party.json`: `GET /register/api/v1/parties/530001`
- `platform-authorizedparties.json`: `GET /accessmanagement/api/v1/enduser/authorizedparties?...`
- `platform-altinn-orgs.json`: the `ttd` entry of `https://altinncdn.no/orgs/altinn-orgs.json`
- `expected-*.json`: the members of `window.altinnAppGlobalData` the .NET app wrote for that user, byte for byte
  (`userProfile`, `selectedParty`, `orgName`), cut from `docs/m1-reference/index.html`.
