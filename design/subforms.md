# Subforms

Status: design, written 2026-12-26 from reading source only. Nothing in it was built or run. The owner decided on
2026-12-26 that subforms are built in full: creating and deleting form data elements through the data API with prefill
and a hook, and the Subform component in the layout model, validation and PDF (`docs/to-discuss.md`, "Attachments").

Path prefixes (as in [`m4.md`](m4.md)):

| Prefix | Root |
| --- | --- |
| `NET/` | `altinn-studio` `src/App/backend/src/` at `origin/main` `c4e645bea2`; `Api/` = `Altinn.App.Api/`, `Core/` = `Altinn.App.Core/` |
| `SI/` | `altinn-studio` `src/platform/storage/src/Storage.Interface/` |
| `FE/` | `altinn-studio` `src/App/frontend/src/` at the same commit |
| `APPS/` | `altinn-studio` `src/test/apps/` |
| `GO/` | this repository |

## 0. Summary

Most of a subform already works in Go, because M2 ported the layout model from .NET with the Subform component in it.
What is missing is small and well bounded:

| Part | Today in Go | Needed |
| --- | --- | --- |
| `POST data/type/{dataType}` of a form data type | 501 (`GO/internal/api/attachments.go:285-288`) | Create the element: body or empty document, prefill, a creation hook, task hooks, calculations, save, `DataPostResponse` |
| `DELETE data/{id}` of a form data element | Works (`GO/internal/api/attachments.go:449-525`, `deleteProblem` `:117-130`) | Nothing but tests with several elements |
| Prefill (`models/{type}.prefill.json`) | Not built anywhere; the file is read and ignored (`GO/internal/appfiles/files.go:120`), a prefill at task start fails the callback (`GO/internal/api/callback_commands.go:149-150`) | A prefill package: ER, DSF, UserProfile, `allowOverwrite`; used at instantiation, at task start and on POST |
| A hook for a new element | `OnInstantiate` runs at instantiation only (`GO/app/hooks.go:262-277`, Q6); `OnDataWrite` data type hooks skip created elements (`GO/app/hooks_run.go:50-52`) | A data type hook that runs for every form data element the runtime creates |
| Subform in the layout model | Parsed and expanded per data element (`GO/internal/layout/parse.go:252-258`, `GO/internal/layout/state.go:207-236`) | Startup checks; tests against a real app |
| Validation of subform elements | Required, expression, schema and count validation already reach them when the data type is bound to the task (`GO/internal/api/validation.go:116-206`) | Tests; a startup check that the data type is bound |
| `bootstrap-form/{folder}?dataElementId=` | Built as .NET (`GO/internal/api/bootstrap.go:40-56,96-101`) | Nothing but tests |
| Hidden data and shadow fields at task end | Reach subform elements through the task's layout (`GO/internal/api/callback_commands.go:51-88`) | Tests |
| PDF of the task, with subforms | The frontend renders them; the backend serves the requests above | A run on the full stack |
| `subformPdf` service task (one PDF per element) | Not supported (`GO/design/process.md:833,1072`) | Optional, see O3 |
| Test app | none | `navigation-test-subform` converted, as `expression-validation-test` was |

## 1. What .NET does

### 1.1 UI folders instead of layout sets

v9 has no `layout-sets.json`. `GET api/layoutsets` answers 400 (`NET/Api/Controllers/ResourceController.cs:93-101`). A UI
folder is `ui/<folder>/` with a `Settings.json` that names `defaultDataType` (`NET/Core/Models/LayoutSettings.cs:21`);
a task's folder is named after the task id, and a subform folder is any other folder. The Subform component's
`layoutSet` property names the subform folder. Nothing maps a data type to its folder except that folder's
`defaultDataType`; when a folder has none, the default is the first data type with a `classRef`
(`NET/Core/Implementation/AppResourcesSI.cs:223-228`). `GetLayoutModelForFolder` loads every folder and makes the
requested one the default (`AppResourcesSI.cs:140-159`).

In `APPS/navigation-test-subform/App/`: data types `model` (autoCreate, `taskIds: [Task_1]`, max 1, min 1) and
`subform` (`taskIds: [Task_1]`, `maxCount: 10`); `ui/subform/Settings.json` has `"defaultDataType": "subform"`; the
Subform component is in `ui/Task_1/layouts/cars.json:6-12` with `"layoutSet": "subform"`.

### 1.2 Creating a form data element: `DataController.Post`

Routes `POST data/{dataType}` and `POST data/type/{dataType}` (`NET/Api/Controllers/DataController.cs:179-180`), policy
`INSTANCE_WRITE` (`:178`), query `ignoredValidators` and `language` (`:197-198`). The obsolete `POST data?dataType=`
(`:104-164`) answers 201 with the bare element and never validates; the frontend does not use it.

`PostImpl` (`:218-410`) in order:

1. Instance read (404) and data type (400 if unknown) (`:1399-1419`).
2. `GetCreateProblem` (`NET/Core/Internal/Data/DataElementAccessChecker.cs:166-217`): first the checks common to every
   mutation (`:95-163`): `ref-data-as-pdf` 403; `taskIds` not empty and without the current task 409 (only `taskIds`;
   `NET/Core/Extensions/DataTypeExtensions.cs:8-23`); `actionRequiredToWrite` denied by the PDP 403 (`:127-135`);
   instance archived or deleted 409; `allowedContributors` 403 (only service owners can match,
   `NET/Core/Helpers/AllowedContributorsHelper.cs:13-59`); process status not idle 409 `instance-processing`. Then the
   create checks: `maxCount > 0` and the count already at `maxCount` 409 (`:181-191`); `disallowUserCreate` for a caller
   who is not a service owner 400 (`:206-214`). `minCount` is not checked.
3. No current task: 409 "No current task" (`DataController.cs:252-261`).
4. Unit of work for the current task (`:262`), which loads the task folder's layout
   (`NET/Core/Internal/Data/InstanceDataUnitOfWork.cs:153`).
5. The model (`:265-286`): no `Content-Type` gives an empty model from `classRef` (`:268-271`), and any body is
   ignored; otherwise the body is deserialized as XML (content type contains `application/xml`) or JSON (contains
   `application/json`) (`NET/Core/Helpers/Serialization/ModelSerializationService.cs:150,169-180`); a failure is 400.
6. `IPrefill.PrefillDataModel(partyId, dataType, model)` (`DataController.cs:290-294`): `models/{type}.prefill.json`
   with sources `ER`, `DSF`, `UserProfile` (`NET/Core/Implementation/PrefillSI.cs:24-27,79`), filling only empty fields
   unless `allowOverwrite` (`:237`). It runs over a body the client sent, too.
7. `IInstantiationProcessor.DataCreation(mutator, model, prefill: null)` (`DataController.cs:295-296`).
8. `AddFormDataElement` stages the element as Created (`:299`, `InstanceDataUnitOfWork.cs:333-371`, row ids initialized
   at `:352`).
9. `RunDataProcessors` (`DataController.cs:370`): every `IDataWriteProcessor` with the Created change; the legacy
   `IDataProcessor.ProcessDataWrite` is skipped for created and deleted elements
   (`NET/Api/Helpers/Patch/InternalPatchService.cs:293-297`). The built-in calculator is one of the write processors
   (`NET/Core/Extensions/ServiceCollectionExtensions.cs:188`) and takes a created element only when its data type is
   bound to the current task (`NET/Core/Features/DataProcessing/DataModelFieldCalculator.cs:99-106`).
10. Abandon (`:372-375`), else `SaveChanges` (`:377-378`): the element is created in Storage here.
11. Validation only when `ignoredValidators` is present, as incremental validation of the current task (`:380-392`).
12. 200 `DataPostResponse {newDataElementId, instance, validationIssues, newDataModels}` (`:398-404`,
    `NET/Api/Models/DataPostResponse.cs:17-36`). The instance is not filtered by read access (PATCH's is, `:719`).

There is no other creation hook: `IInstantiationProcessor` is the only one
(`NET/Core/Features/IInstantiationProcessor.cs:9-44`), and the same prefill + `DataCreation` pair runs at instantiation
(`NET/Api/Controllers/InstancesController.cs:1564-1565,2221-2224`) and at every task start for `autoCreate` types, there
with the instantiation prefill (`NET/Core/Internal/WorkflowEngine/Commands/ProcessNext/TaskStart/CommonTaskInitialization.cs:73-75`).

### 1.3 Deleting: `DataController.Delete`

`DELETE data/{dataGuid}` (`DataController.cs:749-845`): 404 for an unknown instance or element; `GetDeleteProblem`
(`DataElementAccessChecker.cs:237-274`): the common checks, 400 for a type with `classRef`, `maxCount 1` and
`minCount 1` (`:251-261`, "Not sure why this restriction is required"), 400 for `disallowUserDelete` and a caller who is
not a service owner. No `minCount` check. No current task throws (500, A32). Then `RemoveDataElement`, the write
processors with the Deleted change, save, validation only with `ignoredValidators`, and 200
`DataDeleteResponse {instance, validationIssues, newDataModels}` (`:829-835`).

### 1.4 Layout model and expressions

- `SubFormComponent.Parse` requires a string `layoutSet` (`NET/Core/Models/Layout/Components/SubFormComponent.cs:17-44`).
  `tableColumns`, `showAddButton` and `showDeleteButton` are frontend-only; the backend does not read them.
- Contexts are generated for the task folder only, from the first element of its `defaultDataType`, and there are none
  when that element is missing (`NET/Core/Models/Layout/LayoutModel.cs:41-56`).
- `SubFormComponent.GetContext` (`SubFormComponent.cs:59-81`) adds, for each element of the subform folder's
  `defaultDataType` on the instance, one context per subform page with that element as default data element and no row
  indexes. It does not filter by task binding or read access. Children of a hidden component are hidden
  (`NET/Core/Models/Expressions/ComponentContext.cs:84-88`), so a hidden Subform hides every field of every entry.
- The `component` lookup is limited to contexts of the same data element
  (`NET/Core/Internal/Expressions/LayoutEvaluatorState.cs:118-122`). A binding without a data type or with the
  context's data type reads the context's element; another type must have `maxCount 1`, or it throws "must be part of a
  subform" (`NET/Core/Features/IInstanceDataAccessor.cs:254-309`).
- `GetFormData<T>(dataType)` throws unless `maxCount 1` (`IInstanceDataAccessor.cs:220-241`);
  `GetDataElementsForType` returns all (`:314-344`).

### 1.5 Validation

At `process/next`, `GET validate` and in the bootstrap, `ValidateInstanceAtTask` runs the validators of the task
(`NET/Core/Internal/Validation/IValidatorFactory.cs:122-138`):

- **Required** uses the task layout, so subform entries are validated per element with that element's id
  (`NET/Core/Features/Validation/Default/RequiredLayoutValidator.cs:31-35`, `NET/Core/Internal/Expressions/LayoutEvaluator.cs:121-176`).
- **Expression** runs for each element of each task-bound type with `validation.json`, with that element as context;
  no layout is involved except for hidden fields
  (`NET/Core/Features/Validation/Default/ExpressionValidator.cs:54-59,89-134`).
- **DataAnnotations** and `IFormDataValidator("*")` run on every form data element of the instance, task-bound or not
  (`NET/Core/Features/Validation/Wrappers/FormDataValidatorWrapper.cs:51-74`).
- **`DefaultTaskValidator`** checks `maxCount` and `minCount` per task-bound type, without a data element id
  (`NET/Core/Features/Validation/Default/DefaultTaskValidator.cs:32-48`). This is the only backend check of the Subform's
  "minimum number of entries"; the frontend raises its own (2.7).
- Incremental validation after `PATCH data` (`NET/Core/Internal/Validation/ValidationService.cs:116-210`) is the same
  for subform elements; `FolderOfIssue` maps an issue to a subform folder by its element's type (`:412-457`).

### 1.6 Task end and process end

`CommonTaskFinalization` (`NET/Core/Internal/WorkflowEngine/Commands/ProcessNext/TaskEnd/CommonTaskFinalization.cs:61-71`)
runs `TaskFormDataCleaner.Clean` (`NET/Core/Internal/Data/TaskFormDataCleaner.cs:26-89`): row ids removed from
task-bound elements, then hidden data removed through the task layout, subform entries included, then shadow fields per
element (`CommonTaskFinalization.cs:131-179`). A hidden Subform component empties its entries but keeps the elements.
`appLogic.autoDeleteOnProcessEnd` deletes every element of the type at process end
(`.../ProcessEnd/DeleteDataOnProcessEnd.cs:21-45`).

### 1.7 PDF

The backend renders nothing itself. The task PDF opens the instance page with `?pdf=1`; the frontend renders every
Subform in full (2.6) and fetches each element's bootstrap with `pdf=true`. `bootstrap-form?pdf=true` runs no
validation and sends no validation or calculation config (`NET/Core/Features/Bootstrap/FormBootstrapService.cs:139-142,271,283`).

The `subformPdf` service task (`NET/Core/Internal/Process/ProcessTasks/ServiceTasks/SubformPdfServiceTask.cs`) makes one
PDF per element of the folder named in `<altinn:subformPdfConfig><altinn:subformUiFolder>` (`:80-94,143-186`), as the
service owner, in sequence. Each one is stored as `ref-data-as-pdf` with `generatedFromTask` and metadata
`subformUiFolder` and `subformDataElementId`. The page URL gets `&subformUiFolder=…&subformDataElementId=…`
(`NET/Core/Internal/Pdf/PdfService.cs:156-200`). Startup checks reject a task folder used as subform folder (`:105-110`).

### 1.8 `bootstrap-form/{uiFolder}`

`NET/Api/Controllers/FormBootstrapController.cs:81-92,342-402`: unknown folder 404; with `dataElementId`, the element
must exist (404) and be of the folder's `defaultDataType` (400); without it, more than one element of that type is 400
"Missing data element ID". Only the default data type uses `dataElementId`; another referenced type with more than one
element throws (A38). Validation is the whole current task, and only the issues of the loaded elements are attached
(`FormBootstrapService.cs:471-538`), so issues of other subform entries are dropped there; the frontend gets them from
`GET validate`. Neither the folder's relation to the current task nor `actionRequiredToRead` is checked.

## 2. What the frontend does

All paths below are under `/{org}/{app}`; `{inst}` is `instances/{partyId}/{instanceGuid}`.

### 2.1 Configuration and data type

Subform properties (`FE/layout/Subform/config.ts:27-182`): `layoutSet`, `showAddButton`, `showDeleteButton`,
`entryDisplayName`, `tableColumns[{headerContent, cellContent: {value|query, default}}]`, `summaryDelimiter`, text
bindings, Summary2 `display`. The data type is `altinnAppGlobalData.ui.folders[layoutSet].defaultDataType`
(`FE/features/form/ui/index.ts:21-45`, used at `FE/layout/Subform/SubformComponent.tsx:48`); the entries are
`instance.data` of that type (`FE/features/instance/InstanceContext.tsx:152-156`). App metadata fields read: `minCount`,
`maxCount` (`FE/layout/Subform/useValidateSubform.ts:78-79`) and `appLogic.disallowUserCreate` (a config diagnostic,
`FE/layout/Subform/SubformValidator.tsx:28`). Not read: `disallowUserDelete`, `taskIds`, `allowedContributors`.

### 2.2 Add

`POST {inst}/data/type/{dataType}` with body `{}` and `Content-Type: application/json`, no query parameters
(`FE/core/queries/queries.ts:119-129`). It reads `newDataElementId` and `instance.data`, and fails if the element is not
in `instance.data` (`:124-127`). A 409 shows "max count reached", any other error "could not add"
(`FE/core/queries/subform/index.tsx:30-37`). Then the instance is refetched (`GET {inst}/enriched`), pending changes are
saved, `GET {inst}/validate?onlyIncrementalValidators=true` is fetched, and the browser goes to
`/instance/{p}/{g}/{taskId}/{pageKey}/{componentId}/{dataElementId}` (`FE/hooks/useNavigatePage.ts:394-397`).

### 2.3 Inside a subform

Routes `…/{componentId}/{dataElementId}[/{subformPage}]` (`FE/hooks/navigation.ts:17-27`). A nested form provider uses
the subform folder and the element id (`FE/layout/Subform/SubformWrapper.tsx:44-69`) and fetches
`GET {inst}/bootstrap-form/{folder}?dataElementId={id}[&pdf=true]&language={lang}`
(`FE/core/queries/formBootstrap/index.ts:51-57`). The response's `dataModels[defaultDataType].dataElementId` must be the
requested element; its `initialValidationIssues` go into the validation store (`FE/features/form/FormProvider.tsx:96-109`).
No separate layouts, layout settings or schema requests. Saves are the multi-patch `PATCH {inst}/data?language=` with
the subform element's id (`FE/features/formData/FormDataWrite.tsx:125-155`). Leaving saves, refetches
`GET validate?onlyIncrementalValidators=true` and navigates back; only unparsable input blocks leaving, client-side
(`FE/features/validation/callbacks/onSubformExitValidation.ts:8-25`).

### 2.4 Delete

`DELETE {inst}/data/{dataElementId}` with no query and no confirmation dialog; any 2xx, body ignored
(`FE/core/queries/queries.ts:131-135`, `FE/layout/Subform/SubformComponent.tsx:305-316`).

### 2.5 Table on the main form

Each row fetches `GET {inst}/data/{id}?includeRowId=true` (`FE/layout/Subform/utils.ts:21-24`) and fills
`tableColumns` from that JSON. The same request serves Summary1, the Summary2 table and the navigation sidebar.

### 2.6 Summaries and PDF

Summary2 renders every entry in full unless `display: 'table'`, with a read-only nested form that fetches the entry's
bootstrap (`FE/layout/Subform/Summary/SubformSummaryComponent2.tsx:118-225`). The task PDF renders all subforms in full
(`FE/features/pdf/PdfFromLayout.tsx:78-79`). A single-entry PDF is the page with
`?pdf=1&lang=…&subformUiFolder={folder}&subformDataElementId={id}` (`FE/features/pdf/PdfWrapper.tsx:56-63`).

### 2.7 Validation display

The Subform component raises its own `minCount`/`maxCount` errors and an error when any entry has error issues
(`FE/layout/Subform/useValidateSubform.ts:8-81`). Backend issues are grouped by `dataElementId`; issues of elements not
mounted go to "other data element" maps that this check reads
(`FE/features/validation/validationContext.tsx:200-240`).

### 2.8 Endpoints the Go runtime must serve

| Method | Path | Query | Body | Response used | Go today |
| --- | --- | --- | --- | --- | --- |
| POST | `{inst}/data/type/{dataType}` | (`ignoredValidators`, `language` optional) | `{}` JSON | `newDataElementId`, `instance.data`; 409 = max count | **501** |
| DELETE | `{inst}/data/{id}` | none | none | any 2xx | yes |
| GET | `{inst}/bootstrap-form/{folder}` | `dataElementId`, `pdf`, `language` | none | `layouts`, `dataModels{…}`, `staticOptions`, `validationIssues` | yes |
| GET | `{inst}/data/{id}` | `includeRowId=true` | none | the model JSON with row ids | yes |
| PATCH | `{inst}/data` | `language` | `{patches[{dataElementId, patch}], ignoredValidators}` | `validationIssues`, `newDataModels`, `instance` | yes |
| GET | `{inst}/validate` | `language`, `onlyIncrementalValidators` | none | issues with `dataElementId` | yes |
| GET | `{inst}/enriched` | none | none | instance | yes |
| GET | `{inst}/pdf/preview` | `taskId`, `dataElementId`, `language` | none | PDF (devtools only) | no (out of scope) |

The index page's global data must carry `ui.folders[<subform folder>]` with `defaultDataType` and `pages.order`; Go
serves every folder (`GO/internal/appfiles/documents.go:80-111`).

## 3. What the Go runtime has today

- **Layout model.** Every UI folder is parsed into a `LayoutSet`, and each folder's model holds all sets, "because a
  subform shows another set" (`GO/internal/api/formlogic.go:54-78`). `KindSubform` with `subformSet`
  (`GO/internal/layout/parse.go:252-258`); contexts per data element of the subform set's default data type, with the
  cycle check .NET lacks (L1) (`GO/internal/layout/state.go:207-236`); `FindContext` filters by data element
  (`:245-268`); `formData` resolves bindings as `GetFormDataWrapper`, including the "must be part of a subform" error
  (`:295-333`). The model is complete for subforms, covered by unit tests only (`docs/m2-result.md:104`,
  `docs/m2-expressions-notes.md:381`).
- **One element per type**, where it is assumed:
  - `DefaultDataElementID` and `firstElementOfType` take the first element (`GO/internal/layout/state.go:89-115`): right for
    the task folder's own type, as .NET.
  - `DataAccessor.FormDataOfType` fails with `ErrMultipleDataElements` (`GO/app/data.go:19-42,172-188`). Hooks have
    `DataElements()` and `FormData(id)` for several elements; there is no `FormDataElementsOfType(dataType)` helper.
  - Gateway conditions use the first element of `connectedDataTypeId` (`GO/internal/api/process.go:578-601`), as .NET.
  - `bootstrap-form` refuses two elements of a non-default referenced type (400, A38) (`GO/internal/api/bootstrap.go:102-108`).
- **POST.** `handleUpload` answers 501 for a form data type before anything is written
  (`GO/internal/api/attachments.go:285-288`). The pieces it needs exist: `createProblem` with `maxCount` and
  `disallowUserCreate` (`:95-114`), `runElementHooks` (task hooks, calculations, save, `:396-427`), `elementValidation`
  (`:432-444`), `dataPostResponse` (`:236-241`), staged adds in `saveWork` (`GO/internal/api/data.go:216-285`).
- **DELETE** of form data works today with the .NET checks (`GO/internal/api/attachments.go:117-130,449-525`).
- **Hooks.** `OnInstantiate` runs only at instantiation (`GO/internal/api/instances.go:253`); auto-create at a later task
  creates the document and runs calculations, no hook (`GO/internal/api/callback_commands.go:142-150`, Q6). Data type
  `OnDataWrite` hooks skip created elements (`GO/app/hooks_run.go:50-52`), as `IDataProcessor` does. Task hooks get a
  `Change` with `Created`.
- **Prefill.** Not built. `ModelFiles.Prefill` is loaded (`GO/internal/appfiles/files.go:63,120`); a task start with a
  prefill payload fails (`GO/internal/api/callback_commands.go:149-150`). Register (`GetParty` with `Person` and
  `Organization`, `GO/internal/platform/register/party.go:40-78`) and Profile (`GetUserProfile`,
  `GO/internal/platform/profile/profile.go:187`) clients exist.
- **Validation** (`GO/internal/api/validation.go:99-232`): Required over the task model (subform entries included);
  expression and schema validation for each form data element **bound to the task** (`:116-122`; .NET's schema
  validation takes every element, Go's takes the bound ones); `DefaultTaskValidator` counts (`GO/internal/validate/datacount.go:89-127`).
  A subform data type without `taskIds` gets Required and nothing else, as in .NET except for the schema.
- **Data types.** Only `taskIds` binds (`GO/internal/appfiles/model.go:13-17`). `allowUserCreate`, `allowUserDelete`
  and `allowInSubform`, which the test apps write, are not read by Go, .NET or the frontend (A51).
- **Task end** (`GO/internal/api/callback_commands.go:51-88`): row ids and shadow fields per bound element, hidden data
  through the task model, as .NET.
- **Callback state** carries every form data element of the instance (`GO/internal/api/process.go:606-615`), so ten
  subform entries are ten more documents in the sealed state (limit `workflow.MaxEscapedStateSize`).
- **PDF.** The `pdf` service task opens `instance/{id}/{task}?pdf=1&lang=` as the service owner
  (`GO/internal/api/pdftask.go:68-77`); `subformPdf` is not parsed (`GO/design/process.md:833`).

## 4. Proposed Go design

### 4.1 `POST data/{dataType}` and `data/type/{dataType}` for form data

A new `handleCreateFormData`, called from `handleUpload` where the 501 is now. Order:

1. As today: auth, Storage read of the instance with the user's token, data type (400), `createProblem`, current task
   (409).
2. The document. No body, an empty body or no `Content-Type`: `NewFormData(dataType)` (empty, complete, schema
   attached). A `Content-Type` of `application/json` (any parameters) with a body: decode and adopt into the schema
   (`docSource.Adopt`), 400 with the first problem if it does not fit. Any other content type, XML included: 415. Body
   limit: the PATCH limit (`maxPatchBody`).
3. Prefill (4.3), then the creation hooks of the data type (4.2), on the document only. Nothing is written yet.
4. Storage create of the element with the document (row ids initialized), with the user's token.
5. Task hooks with the `Created` change and the real element id, calculations, save of what they changed:
   `runElementHooks`, as an upload. If a task hook fails, the element is deleted again (best effort, logged) and the
   answer is 500.
6. Validation only with `ignoredValidators`, as .NET and as uploads (A27).
7. 200 `DataPostResponse`, with `newDataModels` including the new element's document as saved (after the task hooks and
   calculations), which .NET also returns.

Why create before the task hooks instead of staging all of it: task hooks then see the real id, and can store it (for
example in a list in the main model); with a staged `pending-N` id they could not. The price is a compensating delete on
failure. The creation hooks run before the write, so a failing creation hook leaves nothing.

### 4.2 The creation hook

```go
// OnFormDataCreated runs for every form data element of dataType that the runtime creates: auto-created at
// instantiation or at a later task, or created through POST data/{dataType}. It runs after prefill and before the
// element is saved, on the new document only.
a.OnFormDataCreated("subform", func(ctx context.Context, c *app.FormDataCreation) error {
	return c.Data.Set("registrert", time.Now().Format(time.DateOnly))
})

type FormDataCreation struct {
	Instance *instance.Instance // read only; the new element is not on it yet
	DataType string
	TaskID   string
	Language string
	Reason   CreationReason // CreatedAtInstantiation, CreatedAtTaskStart, CreatedByRequest
	Data     *formdata.Document
	Prefill  map[string]string // the instantiation prefill, nil for a request
}
```

It is a data type hook in the sense of [`hooks.md`](hooks.md): one data type, one document, no access to other data.
Work across data elements belongs in a task `OnDataWrite` hook, which sees the `Created` change (4.1 step 5).

`OnInstantiate` stays as it is: instantiation only, with the mutator. This settles Q6 of `docs/to-discuss.md` without
changing its default: data auto-created at a later task gets `OnFormDataCreated`, not `OnInstantiate`.

Differences from `IInstantiationProcessor.DataCreation`, on purpose: per data type instead of one processor that
switches on the model type; no mutator (in .NET the same mutator lets the processor add more elements, which then get no
`DataCreation` of their own); the reason is given instead of guessed. Elements that a hook adds through
`DataMutator.AddFormData` do not get `OnFormDataCreated`, as in .NET, so a hook cannot recurse.

### 4.3 Prefill

A package `internal/prefill`: parse `models/{type}.prefill.json` at startup (unknown source or a path the schema does
not have stops the start, as `calculation.json` does) and apply it to a document:

- `ER`: the organisation of the instance owner (`Party.Organization`), `DSF`: the person (`Party.Person`),
  `UserProfile`: the profile of the acting user; `allowOverwrite` to replace values that are already set. The source
  fields and their names are taken from `PrefillSI.cs` and its tests.
- Used at instantiation (with the instantiation prefill dictionary once multipart instantiation exists), at task start
  for auto-created data (removes the `prefill at task start is not supported` failure), and on POST.
- Register and Profile are read with the user's token in a request. In a callback there is no user: ER and DSF need the
  service owner token, and `UserProfile` needs the acting user's id from the callback state. Open question O4.
- Unlike .NET, the `allowOverwrite` setting is per file, not kept on a shared service (A48).

### 4.4 Layout model and startup checks

No change to `internal/layout` is needed for the model itself. Startup checks, added where `newFormLogic` builds the
models (`GO/internal/api/formlogic.go`), each an error that names the file:

1. A Subform's `layoutSet` is a UI folder that has layouts and a `defaultDataType`.
2. That data type exists and is form data.
3. The folder is not a task's folder (as `SubformPdfServiceTask.cs:105-110` checks for its own config).
4. The data type's `taskIds` include the task of every task folder that shows it. This is the deliberate difference:
   .NET lets a subform type without `taskIds` be created in any task, and then validates and cleans it only in part
   (A43). With the check, Required, expression, schema, count validation, calculations and task-end cleanup all apply to
   every entry.
5. A warning, not an error, when the data type has `maxCount 1` (a subform of at most one entry works, but is usually a
   mistake).

The cycle check of `state.go:212-216` already refuses a subform that shows itself.

A helper for hooks: `DataAccessor.FormDataElementsOfType(dataType) []instance.DataElement`, so a task hook or validator
can walk the entries without filtering `DataElements()` by hand.

### 4.5 Validation

Already in place; the work is evidence. One choice to confirm: Go's schema validation takes only task-bound elements
(`GO/internal/api/validation.go:116-122`) where .NET's DataAnnotations takes every form data element. With check 4 above
the two agree for subforms. The bootstrap of a subform folder drops the issues of other entries, as .NET; the frontend
fetches them from `GET validate`, so Go mirrors it.

No backend check of a minimum number of entries at POST or DELETE, as .NET: `minCount` is enforced at `process/next` by
the count validator and shown by the frontend.

### 4.6 DELETE

As today. Tests for a subform element: allowed when `maxCount != 1`, the task hooks see `Deleted`, the response has
`instance` without the element.

### 4.7 PDF

The task PDF needs no new backend code: pdf3 opens the instance page as the service owner, and the frontend fetches
`bootstrap-form/{folder}?dataElementId=…&pdf=true` and `data/{id}?includeRowId=true` per entry. The evidence is a run
on the full stack with two entries and the PDF text checked, as `scripts/smoke-m4-pdf.sh` does for the main form.

The `subformPdf` service task is a separate, optional package (O3): parse `subformPdfConfig` in the BPMN reader, plan a
stage per element (or one stage that loops, as .NET), page URL with `subformUiFolder` and `subformDataElementId`, PDF
file name evaluated in the entry's context, metadata on the created element, and the startup checks of
`SubformPdfServiceTask.cs:31-128`.

### 4.8 What is deliberately different from .NET

| .NET | Go | Why |
| --- | --- | --- |
| JSON or XML body | JSON only, 415 for anything else | Scope: no XML |
| `IInstantiationProcessor.DataCreation` for every creation | `OnFormDataCreated(dataType)`; `OnInstantiate` stays for instantiation | One hook shape per purpose; settles Q6 |
| Staged create, all hooks before the write | Creation hooks before the write, task hooks after it with the real id, compensating delete | Hooks can use the id |
| A subform type without `taskIds` is allowed and half validated | Refused at startup | A43 |
| Prefill's `allowOverwrite` kept on the service | Per file | A48 |
| `subformPdf` | Later, optional | O3 |

Mirrored on purpose: validation on POST and DELETE only with `ignoredValidators` (A27); no `minCount` check on DELETE;
`disallowUserCreate`/`disallowUserDelete` as 400; the full instance in the POST and DELETE answers (A44, until the owner
decides); bootstrap drops issues of other entries (A46).

## 5. Work breakdown

Sizes are agent working days, judged from the M4 attachments work, which built upload, delete and tags with tests and a
smoke script in about three days.

| WP | What | Depends on | Size | Evidence |
| --- | --- | --- | --- | --- |
| S1 | `POST` of form data (4.1), `OnFormDataCreated` (4.2) at all three creation points, `FormDataElementsOfType` | none (prefill behind an interface that does nothing until S2) | M, 3 days | Handler tests for every check and status of 1.2 (409 max count, 400 disallow, 409 task, 415, 400 schema), hook order, compensating delete; hook tests for the three reasons; `hooks.md` updated |
| S2 | `internal/prefill` (4.3) and its use at instantiation, task start and POST | none; S1 for the POST wiring (a few lines) | M, 3 days | Unit tests from `PrefillSI` tests; a test app with a prefill file on localtest (ER and UserProfile of the test users) |
| S3 | Startup checks (4.4) and evidence that the layout model, validation, bootstrap and task end handle several entries | none | S, 2 days | Unit and handler tests: two entries, Required per entry, expression and schema issues with the right `dataElementId`, hidden Subform clears all entries at task end, `minCount` at `GET validate`, bootstrap with and without `dataElementId` |
| S4 | Convert `navigation-test-subform` to `examples/navigation-test-subform` | S1 and S3 to pass; the files can be converted in parallel | M, 3 days | `scripts/smoke-subforms.sh` through the front door (add two, edit, delete one, `validate`, `process/next` to the end); the spec `navigation-test-subform/navigation.ts` (8 tests) run unmodified on the minimal stack; a browser walk with screenshots; PDF text with both entries on the full stack |
| S5 | `subformPdf` service task (4.7) | S1, S4 for a test; only if O3 says yes | M, 3 days | Process tests; a test app with a `subformPdf` task; one PDF per entry on the full stack |
| S6 | `subform-test` converted (stretch): `IDataWriteProcessor`, two `IFormDataValidator`, `IValidator`, `IDataElementValidator` as Go hooks; two subform folders, `minCount 1`, attachments | S1–S4 | L, 4–5 days | Its 7 specs (22 tests), `pdf.ts` on the full stack |
| S7 | Review of S1–S4 and a result document | S1–S4 | S, 1 day | `docs/review/`, `docs/subforms-result.md` |

Order: S1, S2 and S3 in parallel (they touch different files: S1 `internal/api/attachments.go` and a new
`internal/api/formdata_create.go` plus `app/hooks*.go`; S2 `internal/prefill`, `internal/api/instances.go` and
`callback_commands.go`; S3 `internal/api/formlogic.go` and tests). S1 and S2 meet in one call site; whoever merges second
wires it. S4 starts with the file conversion at once and runs the tests after S1 and S3. S5 and S6 after S4. Without S5
and S6: about 2 weeks of agent time, 1 week elapsed with three agents.

Cypress candidates (`docs/m4-cypress-app-candidates.md:61,65-66,117-134`): `navigation-test-subform` has no C#
(`Program.cs` registers nothing), one spec of 757 lines with 8 generated tests, and data → pdf → confirmation → end; it
is the first target. `subform-test` has five C# classes (`APPS/subform-test/App/Program.cs:9-13`, 275 lines in all) and
is the second. `service-task` uses `subformPdf` with `eFormidling` and a custom `fail` task, so only its subform PDF test
could be used, and only after S5.

## 6. Open questions for the owner

| # | Question | Default if not answered |
| --- | --- | --- |
| O1 | `OnFormDataCreated(dataType)` beside `OnInstantiate`, or make `OnInstantiate` run at every creation (as .NET's `DataCreation`)? | The new hook (4.2) |
| O2 | Refuse at startup a Subform whose data type is not bound to the task (4.4 check 4)? .NET allows it | Refuse |
| O3 | Build the `subformPdf` service task (S5), or only the task PDF that shows all entries? | Task PDF only; S5 later |
| O4 | Prefill in a workflow callback (auto-create at a later task): `UserProfile` of which user, read with which token? | ER and DSF with the service owner token; `UserProfile` of the user who sent `process/next`, from the callback state |
| O5 | Task hooks after the Storage create with a compensating delete (4.1), or all staged before the write as .NET? | After, with the real id |
| O6 | Filter the `instance` of the POST and DELETE answers by read access, as PATCH does in .NET (A44)? | Mirror .NET (no filter); Go has no `actionRequiredToRead` filter anywhere yet |
| O7 | S6 (`subform-test`) in this round? | After S4, if wanted |

## 7. Not verified

Everything here is from reading source. Nothing was built or run, and no .NET app with subforms was recorded.

- The .NET and frontend line numbers in sections 1 and 2 come from two read-only passes over `origin/main`
  `c4e645bea2`; the key ones (`DataController.cs:262-300,717-720,749-760`, `DataElementAccessChecker.cs:250-262`,
  `DataModelFieldCalculator.cs:95-108`, `FormBootstrapService.cs:520-540`, `LayoutModel.cs:40-50`,
  `FormDataValidatorWrapper.cs:50-56`, `PrefillSI.cs:84-92`) were read a second time; the others were not.
- What `FolderOfIssue` (`ValidationService.cs:412-457`) changes for the frontend: not traced.
- Which user and token `PrefillSI` uses for `UserProfile` when it runs in a workflow callback.
- That the frontend accepts a 2xx other than 200 on POST, and that Go's `instance` shape in `DataPostResponse` is enough
  for `instance.data` lookup (it is for uploads, which the frontend reads the same way).
- That the localtest Storage accepts concurrent creates past `maxCount`: neither .NET nor Go stops two concurrent POSTs
  from both passing the count check; `DefaultTaskValidator` catches it at `process/next`.
- The size of the callback state with many entries against `workflow.MaxEscapedStateSize`.
- Whether `navigation-test-subform`'s spec passes against Go beyond the subform parts (its navigation and "validates
  returns" tests use the confirmation task and UI settings, `docs/m4-cypress-app-candidates.md:124-134`).
- That `allowUserCreate`, `allowUserDelete` and `allowInSubform` are read nowhere: a `git grep` over the backend, Storage
  interface and frontend sources found them only in test data and test names.

## For docs/to-discuss.md

Merged on 2026-12-26 into `docs/to-discuss.md`, section "M5 (2026-12-26)", "Subforms".

Under "M4 (2026-12-13)" → "Attachments", after the decided subforms line:

- **Subforms design** ([`design/subforms.md`](../design/subforms.md)): the layout model, validation and bootstrap already
  handle several elements of a type; the gaps are `POST` of form data, prefill (not built at all) and a creation hook.
  Questions O1 to O7 there; the defaults: a new `OnFormDataCreated(dataType)` hook beside `OnInstantiate` (settles Q6),
  a subform data type must be bound to its task (startup error), task PDF only (no `subformPdf` task yet), task hooks
  after the Storage create with a compensating delete.

## For docs/dotnet-oddities.md

Merged on 2026-12-26 into `docs/dotnet-oddities.md` as A43 to A51 (the former SF1 to SF9) and L3 (the former SF10); the rows
below carry the permanent ids.

Proposed ids SF1 to SF10 in the "API/other" table. A21, A24, A27, A32 and A38
already cover the dead `dataType` check of DELETE, the contributor entry without `:`, opt-in validation, DELETE without
a task and the bootstrap's 500.

| ID | Area | What | Shared test | Go mirrors |
| --- | --- | --- | --- | --- |
| A43 | API/other | A subform data type without `taskIds` can be created and edited in any task (`NET/Core/Extensions/DataTypeExtensions.cs:22-23`), but calculations skip it (`NET/Core/Features/DataProcessing/DataModelFieldCalculator.cs:99-106`) while the bootstrap still sends its `calculationConfig` (`FormBootstrapService.cs:283`), expression validation skips it (`ExpressionValidator.cs:89`), and DataAnnotations (`FormDataValidatorWrapper.cs:52`), Required and hidden-data removal (`SubFormComponent.cs:66-79`, `TaskFormDataCleaner.cs:79-85`) reach it | n/a | no (startup error, proposed) |
| A44 | API/other | POST and DELETE of data answer with the whole instance (`DataController.cs:398-404,829-835`), PATCH with only the elements the caller may read (`:719`) | n/a | yes |
| A45 | API/other | `bootstrap-form/{uiFolder}` checks neither `actionRequiredToRead` (GET data does, `DataController.cs:473`) nor that the folder belongs to the current task (`FormBootstrapController.cs:81-108`) | n/a | yes (Storage decides reads) |
| A46 | API/other | The bootstrap validates the whole task but attaches only the issues of the elements it loaded; issues of other subform entries are dropped (`FormBootstrapService.cs:471-538`) | n/a | yes |
| A47 | API/other | Prefill and `DataCreation` run over a body the client sent (`DataController.cs:289-296`); with `allowOverwrite` the prefill replaces what the client posted | n/a | yes (proposed) |
| A48 | API/other | `PrefillSI` keeps `allowOverwrite` in an instance field (`PrefillSI.cs:28,86-90`), so a reused service can carry it from one data type's file to another's | n/a | no (per file) |
| A49 | API/other | DELETE refuses a `classRef` type with `maxCount 1` and `minCount 1` "Not sure why this restriction is required" (`DataElementAccessChecker.cs:251-261`), but checks `minCount` nowhere else; create checks `maxCount` but not `minCount` | n/a | yes |
| A50 | API/other | DELETE declares `DataPostResponse` (`DataController.cs:751,759`) and returns `DataDeleteResponse` (`:830`) | n/a | n/a (OpenAPI only) |
| A51 | API/other | Test apps (`APPS/navigation-test-subform/App/config/applicationmetadata.json`, `APPS/subform-test/...`) set `appLogic.allowUserCreate`, `allowUserDelete` and `allowInSubform`, which no backend, Storage interface or frontend code reads; the real switches are `disallowUserCreate`/`disallowUserDelete` | n/a | yes (ignored) |
| L3 | Layout | When the task folder's own default data element is missing, `GenerateComponentContexts` returns nothing (`NET/Core/Models/Layout/LayoutModel.cs:44-47`), so subform entries get no Required validation and no hidden-data removal | none | yes (`GO/internal/layout/state.go:54-58`) |
