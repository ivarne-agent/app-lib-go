* `GET /ttd/dotnet-form-app/api/v1/applicationmetadata`
* `GET /ttd/dotnet-form-app/api/v1/meta/authorizationpolicy`
* `GET /ttd/dotnet-form-app/api/v1/applicationlanguages`
* `GET /ttd/dotnet-form-app/api/v1/texts/en`
* `GET /ttd/dotnet-form-app/api/v1/texts/nb`
* `GET /ttd/dotnet-form-app/`
    - [platform] GET /profile/api/v1/users/30001
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
    - [platform] GET /orgs/altinn-orgs.json
* `POST /ttd/dotnet-form-app/instances?instanceOwnerPartyId=530001&language=nb`
    - [platform] POST /register/api/v1/parties/partylist?*
    - [platform] POST /authorization/api/v1/decision
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
    - [storage] POST /storage/api/v1/instances?*
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [workflow-engine] POST /api/v1/ttd%2Fdotnet-form-app/workflows
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/AcquireProcessingStatus`
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/CommitProcessState`
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/CleanupGeneratedFromTask`
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/CommonTaskInitialization`
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/ReleaseProcessingStatus`
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/workflows?*
    - [storage] GET /storage/api/v1/instances/530001/{guid}
* `GET /ttd/dotnet-form-app/instances/530001/{guid}/enriched`
    - [platform] POST /authorization/api/v1/decision
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [storage] PUT /storage/api/v1/instances/530001/{guid}/readstatus?*
    - [platform] POST /register/api/v1/parties/partylist?*
    - [platform] POST /authorization/api/v1/decision
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
* `GET /ttd/dotnet-form-app/api/v1/parties?allowedtoinstantiatefilter=true`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/instances/530001/{guid}/bootstrap-form/Task_1?language=nb`
* `GET /ttd/dotnet-form-app/api/authentication/keepAlive`
    - [platform] POST /authorization/api/v1/decision
    - [platform] GET /authentication/api/v1/refresh
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [storage] GET /storage/api/v1/instances/530001/{guid}/data/{guid}
* `GET /ttd/dotnet-form-app/api/v1/meta/authorizationpolicy`
* `GET /ttd/dotnet-form-app/api/v1/applicationlanguages`
* `GET /ttd/dotnet-form-app/api/v1/texts/en`
* `GET /ttd/dotnet-form-app/api/v1/texts/nb`
* `PATCH /ttd/dotnet-form-app/instances/530001/{guid}/data?language=nb`
    - [platform] POST /authorization/api/v1/decision
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [storage] GET /storage/api/v1/instances/530001/{guid}/data/{guid}
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
* `GET /ttd/dotnet-form-app/instance/530001/{guid}/Task_1/Side1`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/instances/530001/{guid}/enriched`
    - [platform] POST /authorization/api/v1/decision
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [storage] PUT /storage/api/v1/instances/530001/{guid}/readstatus?*
    - [platform] POST /register/api/v1/parties/partylist?*
    - [platform] POST /authorization/api/v1/decision
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
* `GET /ttd/dotnet-form-app/api/v1/parties?allowedtoinstantiatefilter=true`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/api/authentication/keepAlive`
    - [platform] GET /authentication/api/v1/refresh
* `GET /ttd/dotnet-form-app/instances/530001/{guid}/bootstrap-form/Task_1?language=nb`
    - [platform] POST /authorization/api/v1/decision
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [storage] GET /storage/api/v1/instances/530001/{guid}/data/{guid}
* `GET /ttd/dotnet-form-app/`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `POST /ttd/dotnet-form-app/instances?instanceOwnerPartyId=530001&language=nb`
    - [platform] POST /register/api/v1/parties/partylist?*
    - [platform] POST /authorization/api/v1/decision
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
    - [storage] POST /storage/api/v1/instances?*
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [workflow-engine] POST /api/v1/ttd%2Fdotnet-form-app/workflows
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/AcquireProcessingStatus`
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/CommitProcessState`
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/CleanupGeneratedFromTask`
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/CommonTaskInitialization`
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
* `POST /ttd/dotnet-form-app/instances/530001/{guid}/workflow-engine-callbacks/ReleaseProcessingStatus`
    - [platform] GET /Home/GetTestOrgToken?*
    - [storage] POST /storage/api/v1/instances/530001/{guid}/mutations
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/workflows?*
    - [storage] GET /storage/api/v1/instances/530001/{guid}
* `GET /ttd/dotnet-form-app/instances/530001/{guid}/enriched`
    - [platform] POST /authorization/api/v1/decision
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [storage] PUT /storage/api/v1/instances/530001/{guid}/readstatus?*
    - [platform] POST /register/api/v1/parties/partylist?*
    - [platform] POST /authorization/api/v1/decision
    - [workflow-engine] GET /api/v1/ttd%2Fdotnet-form-app/collections/{guid}
* `GET /ttd/dotnet-form-app/api/v1/parties?allowedtoinstantiatefilter=true`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/api/authentication/keepAlive`
    - [platform] GET /authentication/api/v1/refresh
* `GET /ttd/dotnet-form-app/instances/530001/{guid}/bootstrap-form/Task_1?language=nb`
    - [platform] POST /authorization/api/v1/decision
    - [storage] GET /storage/api/v1/instances/530001/{guid}
    - [storage] GET /storage/api/v1/instances/530001/{guid}/data/{guid}
* `GET /ttd/dotnet-form-app/party-selection/explained`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/api/v1/parties?allowedtoinstantiatefilter=true`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/api/authentication/keepAlive`
    - [platform] GET /authentication/api/v1/refresh
* `GET /ttd/dotnet-form-app/instance-selection`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/api/v1/parties?allowedtoinstantiatefilter=true`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/instances/530001/active`
    - [storage] GET /storage/api/v1/instances?*
    - [platform] GET /register/api/v1/organizations/991825827
* `GET /ttd/dotnet-form-app/api/authentication/keepAlive`
    - [platform] GET /authentication/api/v1/refresh
* `GET /ttd/dotnet-form-app/`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/api/v1/applicationmetadata`
* `GET /ttd/dotnet-form-app/api/v1/applicationlanguages`
* `GET /ttd/dotnet-form-app/api/v1/texts/nb`
* `GET /ttd/dotnet-form-app/api/v1/texts/en`
* `GET /ttd/dotnet-form-app/api/v1/texts/xx`
* `GET /ttd/dotnet-form-app/api/v1/footer`
* `GET /ttd/dotnet-form-app/api/v1/meta/process`
* `GET /ttd/dotnet-form-app/api/v1/meta/authorizationpolicy`
* `GET /ttd/dotnet-form-app/api/v1/applicationsettings`
* `GET /ttd/dotnet-form-app/api/layouts/Task_1`
* `GET /ttd/dotnet-form-app/api/layoutsettings/Task_1`
* `GET /ttd/dotnet-form-app/api/layoutsets`
* `GET /ttd/dotnet-form-app/api/jsonschema/skjema`
* `GET /ttd/dotnet-form-app/api/xsdschema/skjema`
* `GET /ttd/dotnet-form-app/api/validationconfig/skjema`
* `GET /ttd/dotnet-form-app/api/authentication/keepAlive`
    - [platform] GET /authentication/api/v1/refresh
* `GET /ttd/dotnet-form-app/instance/530001/{guid}/Task_1/Side1`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/party-selection/explained`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/instance-selection`
    - [platform] GET /accessmanagement/api/v1/enduser/authorizedparties?*
* `GET /ttd/dotnet-form-app/health`
* `GET /ttd/dotnet-form-app/api/layouts/Nope`
* `GET /ttd/dotnet-form-app/api/options/nope`
