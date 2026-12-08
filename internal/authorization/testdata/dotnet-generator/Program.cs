using System.IdentityModel.Tokens.Jwt;
using System.Security.Claims;
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;
using Altinn.App.Core.Helpers;
using Altinn.Authorization.ABAC.Xacml.JsonProfile;
using Altinn.Common.PEP.Helpers;
using Altinn.Platform.Storage.Interface.Models;
using Microsoft.IdentityModel.Tokens;

// Generates golden files for the Go authorization package from the real .NET code.
var outDir = args[0];
Directory.CreateDirectory(outDir);
var web = new JsonSerializerOptions(JsonSerializerDefaults.Web);
var pretty = new JsonSerializerOptions { WriteIndented = true, Encoder = System.Text.Encodings.Web.JavaScriptEncoder.UnsafeRelaxedJsonEscaping };

static string B64(byte[] b) => Convert.ToBase64String(b).TrimEnd('=').Replace('+', '-').Replace('/', '_');
static ClaimsPrincipal Principal(string payloadJson)
{
    string header = B64(Encoding.UTF8.GetBytes("{\"alg\":\"none\",\"typ\":\"JWT\"}"));
    string token = header + "." + B64(Encoding.UTF8.GetBytes(payloadJson)) + ".sig";
    var handler = new JwtSecurityTokenHandler();
    var p = handler.ValidateToken(token, new TokenValidationParameters
    {
        SignatureValidator = (t, _) => new JwtSecurityToken(t),
        ValidateIssuer = false, ValidateAudience = false, ValidateLifetime = false, RequireSignedTokens = false,
    }, out _);
    return p;
}

var subjects = new (string name, string payload)[]
{
    ("localtest-user", """{"sub":"urn:altinn:party:uuid:00000000-0000-0000-0000-000000530001","sid":"df15b0ec-896a-4a4d-9b4b-5539baa13cb7","iss":"http://local.altinn.cloud:8000/authentication/api/v1/openid/","urn:altinn:party:uuid":"00000000-0000-0000-0000-000000530001","jti":"df15b0ec-896a-4a4d-9b4b-5539baa13cb7","urn:altinn:partyid":530001,"urn:altinn:userid":"30001","urn:altinn:username":"GunnarSkjema","originaliss":"idporten","acr":"idporten-loa-substantial","actual_iss":"localtest","urn:altinn:authlevel":3,"amr":["TestID"],"urn:altinn:authenticatemethod":"IdportenTestId","auth_time":1796741321,"scope":"openid digdir:dialogporten.noconsent altinn:portal/enduser altinn:instances.read","nbf":1796741321,"exp":1796743121,"iat":1796741321}"""),
    ("idporten-user-level3", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","jti":"j-1","urn:altinn:userid":"1337","urn:altinn:username":"ola","urn:altinn:partyid":501337,"urn:altinn:authenticatemethod":"BankID","urn:altinn:authlevel":3,"acr":"Level3","amr":["BankID"],"scope":"altinn:instances.read altinn:instances.write","exp":1999999999}"""),
    ("self-identified-user", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","jti":"j-2","urn:altinn:userid":"2001","urn:altinn:username":"selfie","urn:altinn:partyid":502001,"urn:altinn:authenticatemethod":"IdportenSelfIdentified","urn:altinn:authlevel":0,"exp":1999999999}"""),
    ("person-uuid-user", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","sid":"s-3","urn:altinn:person:uuid":"11111111-2222-3333-4444-555555555555","urn:altinn:userid":"1337","urn:altinn:partyid":501337,"urn:altinn:authlevel":4,"scope":"altinn:portal/enduser"}"""),
    ("service-owner", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","jti":"j-4","scope":"altinn:serviceowner/instances.read altinn:serviceowner/instances.write","urn:altinn:org":"ttd","urn:altinn:orgNumber":"991825827","urn:altinn:authenticatemethod":"maskinporten","urn:altinn:authlevel":3,"consumer":{"authority":"iso6523-actorid-upis","ID":"0192:991825827"},"exp":1999999999}"""),
    ("organisation-orgnumber", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","jti":"j-5","scope":"altinn:instances.read","urn:altinn:orgNumber":"974760673","urn:altinn:authenticatemethod":"maskinporten","urn:altinn:authlevel":3,"exp":1999999999}"""),
    ("organisation-new-format", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","jti":"j-6","urn:altinn:orgNumber":"974760673","urn:altinn:organization:identifier-no":"974760673","urn:altinn:authlevel":3}"""),
    ("maskinporten-consumer-only", """{"iss":"https://maskinporten.no/","scope":"altinn:instances.read","consumer":{"authority":"iso6523-actorid-upis","ID":"0192:974760673"},"client_id":"abc"}"""),
    ("system-user-array", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","jti":"j-8","scope":"altinn:instances.read","authorization_details":[{"type":"urn:altinn:systemuser","systemuser_id":["aaaaaaaa-bbbb-cccc-dddd-000000000001"],"systemuser_org":{"authority":"iso6523-actorid-upis","ID":"0192:974760673"},"system_id":"991825827_sys"}],"consumer":{"authority":"iso6523-actorid-upis","ID":"0192:974760673"},"urn:altinn:authenticatemethod":"maskinporten"}"""),
    ("system-user-object", """{"iss":"https://platform.altinn.no/authentication/api/v1/openid/","scope":"altinn:instances.read","authorization_details":{"type":"urn:altinn:systemuser","systemuser_id":["aaaaaaaa-bbbb-cccc-dddd-000000000002"],"system_id":"sys"},"urn:altinn:authlevel":3,"urn:altinn:userid":"99"}"""),
    ("sid-then-jti-and-extra-urn", """{"iss":"iss-x","urn:custom:thing":"v1","sid":"S","jti":"J","urn:altinn:resource":"some-resource","urn:altinn:partyid":123,"urn:altinn:authlevel":2,"flag":true,"urn:altinn:flag":true,"urn:altinn:arr":["a","b"],"urn:altinn:num":1.5}"""),
    ("dotnet-test-claims", """{"urn:altinn:partyid":"1337","urn:altinn:authlevel":"3"}"""),
    ("special-chars", """{"iss":"https://iss.example/\u00e5","urn:altinn:userid":"8","urn:altinn:username":"\u00c5se \"Q\" <b>&amp; it's a+b `x` back\\slash/slash \u00e9 \ud83d\ude00 tab\t nl\n","urn:altinn:authlevel":2}"""),
    ("no-issuer", """{"urn:altinn:userid":"7","urn:altinn:partyid":"70","urn:altinn:authlevel":"2"}"""),
};

var calls = new (string name, string kind, JsonObject spec)[]
{
    ("instantiate-no-instance", "decision", JsonNode.Parse("""{"org":"ttd","app":"go-form-app","action":"instantiate","party":530001}""")!.AsObject()),
    ("read-instance-task", "decision", JsonNode.Parse("""{"org":"ttd","app":"go-form-app","action":"read","party":530001,"instanceGuid":"1dd16477-187b-463c-8adf-592c7fa78459","task":"Task_1"}""")!.AsObject()),
    ("write-instance-no-task", "decision", JsonNode.Parse("""{"org":"tdd","app":"test-app","action":"write","party":1337,"instanceGuid":"1dd16477-187b-463c-8adf-592c7fa78459"}""")!.AsObject()),
    ("multi-task", "multi", JsonNode.Parse("""{"instance":{"id":"1337/1dd16477-187b-463c-8adf-592c7fa78459","org":"tdd","appId":"tdd/test-app","ownerPartyId":"1337","task":"Task_1","endEvent":"EndEvent_1"},"actions":["read","write","sign","reject"]}""")!.AsObject()),
    ("multi-endevent", "multi", JsonNode.Parse("""{"instance":{"id":"1337/1dd16477-187b-463c-8adf-592c7fa78459","org":"tdd","appId":"tdd/test-app","ownerPartyId":"1337","endEvent":"EndEvent_1"},"actions":["read","write"]}""")!.AsObject()),
    ("multi-guid-only-id", "multi", JsonNode.Parse("""{"instance":{"id":"1dd16477-187b-463c-8adf-592c7fa78459","org":"tdd","appId":"tdd/test-app","ownerPartyId":"1337","task":"Task_1"},"actions":["read"]}""")!.AsObject()),
};

string Build(ClaimsPrincipal user, string kind, JsonObject spec)
{
    XacmlJsonRequestRoot req;
    if (kind == "decision")
    {
        Guid? guid = spec["instanceGuid"] is { } g ? Guid.Parse(g.GetValue<string>()) : null;
        req = DecisionHelper.CreateDecisionRequest(spec["org"]!.GetValue<string>(), spec["app"]!.GetValue<string>(), user,
            spec["action"]!.GetValue<string>(), spec["party"]!.GetValue<int>(), guid, spec["task"]?.GetValue<string>());
    }
    else
    {
        var i = spec["instance"]!;
        var inst = new Instance
        {
            Id = i["id"]!.GetValue<string>(), Org = i["org"]!.GetValue<string>(), AppId = i["appId"]!.GetValue<string>(),
            InstanceOwner = new InstanceOwner { PartyId = i["ownerPartyId"]!.GetValue<string>() },
            Process = new ProcessState
            {
                CurrentTask = i["task"] is { } t ? new ProcessElementInfo { ElementId = t.GetValue<string>() } : null,
                EndEvent = i["endEvent"]?.GetValue<string>(),
            },
        };
        req = MultiDecisionHelper.CreateMultiDecisionRequest(user, inst, spec["actions"]!.AsArray().Select(a => a!.GetValue<string>()).ToList());
    }
    return JsonSerializer.Serialize(req, web);
}

var reqDocs = new JsonArray();
int n = 0;
foreach (var (sname, payload) in subjects)
{
    var user = Principal(payload);
    foreach (var (cname, kind, spec) in calls)
    {
        string wire = Build(user, kind, spec);
        var doc = new JsonObject
        {
            ["name"] = $"{sname}/{cname}",
            ["claims"] = JsonNode.Parse(payload),
            ["kind"] = kind,
            ["call"] = JsonNode.Parse(spec.ToJsonString()),
            ["wire"] = wire,
        };
        reqDocs.Add(doc);
        n++;
    }
}
File.WriteAllText(Path.Combine(outDir, "requests.json"), reqDocs.ToJsonString(pretty) + "\n");
Console.WriteLine($"wrote {n} request goldens");

// Decision validation goldens.
var responses = new (string name, string json)[]
{
    ("permit-no-obligation", """{"response":[{"decision":"Permit","status":{"statusCode":{"value":"urn:oasis:names:tc:xacml:1.0:status:ok"}}}]}"""),
    ("permit-empty-obligations", """{"response":[{"decision":"Permit","obligations":[]}]}"""),
    ("deny", """{"response":[{"decision":"Deny"}]}"""),
    ("not-applicable", """{"response":[{"decision":"NotApplicable"}]}"""),
    ("indeterminate", """{"response":[{"decision":"Indeterminate","status":{"statusCode":{"value":"urn:oasis:names:tc:xacml:1.0:status:syntax-error"}}}]}"""),
    ("lowercase-permit", """{"response":[{"decision":"permit"}]}"""),
    ("two-results", """{"response":[{"decision":"Permit"},{"decision":"Permit"}]}"""),
    ("no-results", """{"response":[]}"""),
    ("min-level-3", """{"response":[{"decision":"Permit","obligations":[{"id":"urn:altinn:obligation:authenticationLevel1","attributeAssignment":[{"attributeId":"urn:altinn:minimum-authenticationlevel","value":"3","category":"urn:altinn:minimum-authenticationlevel","dataType":"http://www.w3.org/2001/XMLSchema#integer"}]}]}]}"""),
    ("min-level-3-and-org-2", """{"response":[{"decision":"Permit","obligations":[{"id":"o1","attributeAssignment":[{"attributeId":"urn:altinn:minimum-authenticationlevel","value":"3","category":"urn:altinn:minimum-authenticationlevel"}]},{"id":"o2","attributeAssignment":[{"attributeId":"urn:altinn:minimum-authenticationlevel-org","value":"2","category":"urn:altinn:minimum-authenticationlevel-org"}]}]}]}"""),
    ("min-level-3-and-org-4", """{"response":[{"decision":"Permit","obligations":[{"id":"o1","attributeAssignment":[{"attributeId":"x","value":"3","category":"urn:altinn:minimum-authenticationlevel"},{"attributeId":"y","value":"4","category":"urn:altinn:minimum-authenticationlevel-org"}]}]}]}"""),
    ("min-level-4-and-systemuser-3", """{"response":[{"decision":"Permit","obligations":[{"id":"o1","attributeAssignment":[{"attributeId":"x","value":"4","category":"urn:altinn:minimum-authenticationlevel"},{"attributeId":"y","value":"3","category":"urn:altinn:minimum-authenticationlevel-systemuser"}]}]}]}"""),
    ("min-level-3-systemuser-only-obligation-4", """{"response":[{"decision":"Permit","obligations":[{"id":"o1","attributeAssignment":[{"attributeId":"x","value":"3","category":"urn:altinn:minimum-authenticationlevel"},{"attributeId":"y","value":"4","category":"urn:altinn:minimum-authenticationlevel-systemuser"}]}]}]}"""),
    ("obligation-other-category-only", """{"response":[{"decision":"Permit","obligations":[{"id":"o1","attributeAssignment":[{"attributeId":"x","value":"9","category":"urn:altinn:something-else"}]}]}]}"""),
    ("deny-with-level-obligation", """{"response":[{"decision":"Deny","obligations":[{"id":"o1","attributeAssignment":[{"attributeId":"x","value":"4","category":"urn:altinn:minimum-authenticationlevel"}]}]}]}"""),
};
var levelSubjects = new[] { "idporten-user-level3", "self-identified-user", "service-owner", "system-user-array", "system-user-object", "no-issuer", "organisation-orgnumber" };
var decDocs = new JsonArray();
int m = 0;
foreach (var (rname, rjson) in responses)
{
    foreach (var sname in levelSubjects)
    {
        var payload = subjects.First(s => s.name == sname).payload;
        var user = Principal(payload);
        var resp = JsonSerializer.Deserialize<XacmlJsonResponse>(rjson, web)!;
        string authorized;
        string? required = null;
        try
        {
            var detailed = DecisionHelper.ValidatePdpDecisionDetailed(resp.Response, user);
            authorized = detailed.Authorized ? "true" : "false";
            required = detailed.FailedObligations?["RequiredAuthenticationLevel"];
        }
        catch (Exception e) { authorized = "error:" + e.GetType().Name; }
        var doc = new JsonObject
        {
            ["name"] = $"{rname}/{sname}",
            ["claims"] = JsonNode.Parse(payload),
            ["response"] = JsonNode.Parse(rjson),
            ["authorized"] = authorized,
            ["requiredAuthenticationLevel"] = required,
        };
        decDocs.Add(doc);
        m++;
    }
}
File.WriteAllText(Path.Combine(outDir, "decisions.json"), decDocs.ToJsonString(pretty) + "\n");
Console.WriteLine($"wrote {m} decision goldens");

// Multi decision validation.
var multiResp = """{"response":[{"decision":"Permit","category":[{"categoryId":"urn:oasis:names:tc:xacml:3.0:attribute-category:action","attribute":[{"attributeId":"urn:oasis:names:tc:xacml:1.0:action:action-id","value":"read","dataType":"http://www.w3.org/2001/XMLSchema#string","includeInResult":true}]}]},{"decision":"Deny","category":[{"categoryId":"urn:oasis:names:tc:xacml:3.0:attribute-category:action","attribute":[{"attributeId":"urn:oasis:names:tc:xacml:1.0:action:action-id","value":"write","includeInResult":true}]}]},{"decision":"Permit","obligations":[{"id":"o","attributeAssignment":[{"attributeId":"x","value":"4","category":"urn:altinn:minimum-authenticationlevel"}]}],"category":[{"attribute":[{"attributeId":"urn:oasis:names:tc:xacml:1.0:action:action-id","value":"sign"}]}]},{"decision":"Permit","category":[{"attribute":[{"attributeId":"urn:oasis:names:tc:xacml:1.0:action:action-id","value":"unrequested"},{"attributeId":"urn:altinn:instance-id","value":"1/2"}]}]}]}""";
var multiDocs = new JsonArray();
int k = 0;
foreach (var sname in new[] { "idporten-user-level3", "service-owner" })
{
    var payload = subjects.First(s => s.name == sname).payload;
    var user = Principal(payload);
    var resp = JsonSerializer.Deserialize<XacmlJsonResponse>(multiResp, web)!;
    var actions = new Dictionary<string, bool> { ["read"] = false, ["write"] = false, ["sign"] = false, ["reject"] = false };
    var result = MultiDecisionHelper.ValidatePdpMultiDecision(actions, resp.Response, user);
    var doc = new JsonObject
    {
        ["name"] = $"multi/{sname}",
        ["claims"] = JsonNode.Parse(payload),
        ["requested"] = new JsonArray("read", "write", "sign", "reject"),
        ["response"] = JsonNode.Parse(multiResp),
        ["result"] = JsonNode.Parse(JsonSerializer.Serialize(result)),
    };
    multiDocs.Add(doc);
    k++;
}
File.WriteAllText(Path.Combine(outDir, "multidecisions.json"), multiDocs.ToJsonString(pretty) + "\n");
Console.WriteLine($"wrote {k} multi-decision goldens");
