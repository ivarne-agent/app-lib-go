#!/usr/bin/env python3
"""Turn the logproxy JSONL logs of one app session into per-run exchange files.

render.py LOGDIR OUTDIR

Runs are cut out of the logs by marker requests (GET /__marker/<run>-<step>) that the capture scripts send through
the inbound proxy. Every other inbound request that is not an engine callback is a top-level exchange. Calls are
attributed with the W3C trace id: the app continues the caller's trace for its outgoing calls, so a callback and the
app's calls while handling it share the engine's trace id, and a frontend request and the app's calls share the trace
id the app started. A trace group belongs to the top-level request whose time window contains its first call.
"""
import base64, collections, datetime, hashlib, json, os, re, sys

LOG, OUT = sys.argv[1], sys.argv[2]
os.makedirs(OUT, exist_ok=True)

E = []
for f in ('inbound', 'platform', 'engine', 'pdf'):
    p = os.path.join(LOG, f + '.jsonl')
    if os.path.exists(p):
        E += [json.loads(l) for l in open(p)]
E.sort(key=lambda e: e['seq'])


def ts(s):
    m = re.match(r'(.*T\d\d:\d\d:\d\d)(\.\d+)?(.*)', s)
    frac = (m.group(2) or '.0')[:7]
    return datetime.datetime.fromisoformat(m.group(1) + frac.ljust(7, '0') + m.group(3))


for e in E:
    e['t0'] = ts(e['start'])
    e['t1'] = ts(e['end']) if e.get('end') else e['t0']
    tp = e['reqHeaders'].get('traceparent', [''])[0]
    e['tid'] = tp.split('-')[1] if tp else None
    e['marker'] = e['proxy'] == 'inbound' and e['url'].startswith('/__marker/')
    e['callback'] = e['proxy'] == 'inbound' and '/workflow-engine-callbacks/' in e['url']

# --- runs -------------------------------------------------------------------------------------------------------
markers = [e for e in E if e['marker']]


def segment(run):
    starts = {'A': 'A-01-login-testuser', 'B': 'B-01-login-testuser', 'C': 'C-01-create'}
    first = [m for m in markers if m['url'] == '/__marker/' + starts[run]]
    if not first:
        return None
    s = first[-1]['seq']
    ends = [m['seq'] for m in markers if m['url'] == f'/__marker/{run}-end' and m['seq'] > s]
    return s, (ends[-1] if run == 'C' else ends[0])


# --- classification -----------------------------------------------------------------------------------------------
def jwt_payload(e, where):
    for j in e.get('jwts') or []:
        if j['where'] == where:
            return j['payload'] or {}
    return None


def auth_kind(e):
    kinds = []
    p = jwt_payload(e, 'req:authorization')
    if p is not None:
        if 'commands' in p:
            kinds.append('callback JWT')
        elif 'urn:altinn:userid' in p:
            kinds.append('user JWT')
        elif 'urn:altinn:org' in p:
            kinds.append('org token')
        else:
            kinds.append('bearer ?')
    elif 'authorization' in e['reqHeaders']:
        kinds.append('authorization (not a JWT)')
    if jwt_payload(e, 'req:cookie:AltinnStudioRuntime') is not None and p is None:
        kinds.append('user cookie')
    if 'platformaccesstoken' in e['reqHeaders']:
        kinds.append('platform access token')
    return ' + '.join(kinds) or 'none'


def service(e):
    u = e['url']
    if e['proxy'] == 'engine':
        return 'Engine'
    if e['proxy'] == 'pdf':
        return 'PDF'
    if e['proxy'] == 'inbound':
        return 'App'
    for pre, name in (('/storage/', 'Storage'), ('/register/', 'Register'), ('/profile/', 'Profile'),
                      ('/authorization/', 'PDP'), ('/accessmanagement/', 'AccessMgmt'),
                      ('/authentication/', 'Authentication'), ('/Home/GetTestOrgToken', 'Localtest token'),
                      ('/Home/Localtest', 'Localtest'), ('/events/', 'Events')):
        if u.startswith(pre):
            return name
    return 'Platform'


GUID = r'[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}'


def template(e):
    u = re.sub(GUID, '{guid}', e['url'].split('?')[0])
    u = re.sub(r'/530001/', '/{party}/', u)
    u = re.sub(r'/ttd/dotnet-process-app', '/{org}/{app}', u)
    return u


def short_url(e):
    u = e['url'].replace('/ttd/dotnet-process-app', '')
    u = re.sub(r'/instances/530001/' + GUID, '/instances/{p}/{g}', u)
    u = re.sub(r'collections/' + GUID, 'collections/{g}', u)
    u = re.sub(r'collectionKey=' + GUID, 'collectionKey={g}', u)
    u = re.sub(r'/data/' + GUID, '/data/{d}', u)
    u = re.sub(r'scopes=[^&]*', 'scopes=...', u)
    u = re.sub(r'(authorizedparties)\?.*', r'\1?...', u)
    return u


def slug(e):
    u = template(e)
    if e['callback']:
        return 'callback-' + u.rsplit('/', 1)[1]
    u = u.replace('/{org}/{app}', '').replace('/instances/{party}/{guid}', '').strip('/')
    u = re.sub(r'[^A-Za-z0-9]+', '-', u).strip('-') or 'index'
    return f"{e['method'].lower()}-{u}"[:60]


# --- body rendering -------------------------------------------------------------------------------------------------
shown_once = set()  # keys of things shown in full once (signed state, big read bodies)
first_file = {}


def jdump(o):
    return json.dumps(o, indent=2, ensure_ascii=False)


def maybe_json(t):
    try:
        return json.loads(t)
    except Exception:
        return None


SIG_RE = re.compile(r'"signature"\s*:\s*"[A-Za-z0-9+/=]{20,}"')


HMAC_RE = re.compile(r'(signature\\*"\s*:\s*\\*")((?:[A-Za-z0-9+/=]|\\+u002[BbFf])+)')


def cut_hmac(text):
    return HMAC_RE.sub(lambda m: m.group(1) + '<hmac>', text)


def cut_state_sig(s):
    return SIG_RE.sub('"signature":"<hmac>"', s)


def decode_state(state):
    """signed state string -> dict with payload decoded"""
    d = maybe_json(state)
    if not isinstance(d, dict):
        return state
    out = dict(d)
    if isinstance(d.get('payload'), str):
        out['payload'] = maybe_json(d['payload']) or d['payload']
    if 'signature' in out:
        out['signature'] = f"<hmac, {len(d['signature'])} chars base64>"
    return out


def state_summary(state):
    d = decode_state(state)
    if not isinstance(d, dict) or not isinstance(d.get('payload'), dict):
        return f'<signed state, {len(state)} chars>'
    p = d['payload']
    inst = p.get('instance') or {}
    proc = inst.get('Process') or {}
    ct = (proc.get('CurrentTask') or {}).get('ElementId')
    return (f"<signed state, {len(state)} chars: payload keys {sorted(p.keys())}, instance.Process.Status="
            f"{proc.get('Status')}, CurrentTask={ct}, Ended={proc.get('Ended')}, instanceVersion={p.get('instanceVersion')}, "
            f"processStateVersion={p.get('processStateVersion')}, formData={len(p.get('formData') or [])} element(s), "
            f"Data={len(inst.get('Data') or [])} element(s); signature <hmac>, secretId {d.get('secretId')}>")


def render_callback_body(obj, fname, label):
    """Callback request/response JSON: decode payload, summarise the signed state after its first full showing."""
    notes = []
    o = dict(obj)
    if isinstance(o.get('state'), str):
        if 'state' not in shown_once:
            shown_once.add('state')
            first_file['state'] = fname
            notes.append(f'`state` ({label}) decoded once in full (on the wire it is a JSON string holding '
                         '`{"payload": "<JSON string>", "signature": "<base64 HMAC>", "secretId": "local-dev"}`; '
                         'later files only summarise it):\n\n```json\n' + jdump(decode_state(o['state'])) + '\n```')
            o['state'] = '<signed state, decoded below>'
        else:
            o['state'] = state_summary(o['state']) + f' (structure in {first_file["state"]})'
    if isinstance(o.get('payload'), str):
        dec = maybe_json(o['payload'])
        if dec is not None:
            o['payload'] = '<JSON string, decoded below>'
            notes.append('`payload` decoded (on the wire a JSON string):\n\n```json\n' + jdump(dec) + '\n```')
    return '```json\n' + jdump(o) + '\n```\n' + ''.join('\n' + n + '\n' for n in notes)


def decode_payload_strings(o):
    if isinstance(o, dict):
        r = {}
        for k, v in o.items():
            if k in ('payload', 'initialState', 'stateOut', 'stateIn') and isinstance(v, str):
                d = maybe_json(v)
                if k != 'payload' and d is not None:
                    r[k] = decode_state(v)
                else:
                    r[k] = decode_payload_strings(d) if d is not None else v
            else:
                r[k] = decode_payload_strings(v)
        return r
    if isinstance(o, list):
        return [decode_payload_strings(x) for x in o]
    return o


def summarise_workflows(d):
    out = []
    for w in d.get('data', []):
        out.append({
            'operationId': w.get('operationId'), 'overallStatus': w.get('overallStatus'), 'role': w.get('role'),
            'idempotencyKey': w.get('idempotencyKey'), 'labels': w.get('labels'), 'dependencies': w.get('dependencies'),
            'createdAt': w.get('createdAt'), 'updatedAt': w.get('updatedAt'),
            'steps': [f"{s.get('processingOrder')}: {s.get('operationId')} {s.get('status')} retries={s.get('retryCount')} defers={s.get('deferCount')}" for s in w.get('steps', [])],
        })
    return {'summary_of': f"{len(d.get('data', []))} workflow(s); full record in engine-records/",
            'workflowKeys': sorted(d['data'][0].keys()) if d.get('data') else [], 'workflows': out,
            'pageSize': d.get('pageSize'), 'totalCount': d.get('totalCount'), 'nextCursor': d.get('nextCursor')}


def body_block(e, which, fname, run):
    b = e['reqBody'] if which == 'req' else e['resBody']
    if not b.get('size'):
        return '(empty)\n'
    if b.get('omitted'):
        return f"({b['omitted']}, {b['size']} bytes, md5 {b.get('md5') or '?'}, starts `{(b.get('text') or '')[:40]!r}`)\n"
    t = b.get('text', '')
    o = maybe_json(t)
    if o is None:
        if len(t) > 3000:
            return f'({len(t)} bytes, first 3000 shown)\n```\n{t[:3000]}\n```\n'
        return '```\n' + t + '\n```\n'
    tpl = (e['proxy'], e['method'], template(e), which)
    if e['callback'] and isinstance(o, dict):
        return render_callback_body(o, fname, 'request' if which == 'req' else 'response')
    if e['proxy'] == 'engine' and which == 'res' and 'workflows' in e['url'] and e['method'] == 'GET':
        return '(summarised)\n```json\n' + jdump(summarise_workflows(o)) + '\n```\n'
    if e['proxy'] == 'engine' and which == 'req':
        o = decode_payload_strings(o)
        for w in o.get('workflows') or []:
            if isinstance(w.get('state'), str):
                if 'wfstate' not in shown_once:
                    shown_once.add('wfstate')
                    first_file['wfstate'] = fname
                    w['state'] = decode_state(w['state'])
                else:
                    w['state'] = state_summary(w['state']) + f" (shown decoded in {first_file['wfstate']})"
        return ('(JSON strings decoded in place for reading: each step\'s `payload`, and the workflow `state`, the signed '
                'state the first time; on the wire they are JSON strings)\n```json\n' + jdump(o) + '\n```\n')
    mutating = e['method'] in ('POST', 'PUT', 'PATCH', 'DELETE') and service(e) == 'Storage'
    big_read = len(t) > 1200 and not mutating and e['proxy'] != 'inbound' and service(e) not in ('Engine', 'PDF')
    key = (run,) + tpl
    if big_read:
        if key in shown_once:
            return f"({len(t)} bytes, JSON, same kind shown in full in {first_file[key]})\n"
        shown_once.add(key)
        first_file[key] = fname
    return '```json\n' + cut_state_sig(jdump(o)) + '\n```\n'


def headers_block(h, e, which):
    lines = []
    for k, vs in sorted(h.items()):
        for v in vs:
            if k in ('authorization', 'platformaccesstoken') and '.<sig>' in v:
                where = 'req:' + k
                p = jwt_payload(e, where)
                v = v.split(' ')[0] + ' <JWT header.payload.<sig>>' if k == 'authorization' else '<JWT header.payload.<sig>>'
                v += ' claims ' + json.dumps(p, ensure_ascii=False)
            elif k in ('cookie', 'set-cookie'):
                v = re.sub(r'eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.<sig>', '<user JWT, signature cut; claims in README>', v)
            elif len(v) > 400:
                v = v[:400] + f'... ({len(v)} chars)'
            lines.append(f'{k}: {v}')
    return '```\n' + '\n'.join(lines) + '\n```\n'


def ms(a, b):
    return (b - a).total_seconds() * 1000


# --- per run --------------------------------------------------------------------------------------------------------
summary = {}
for run in ('A', 'B', 'C'):
    seg = segment(run)
    if not seg:
        continue
    s0, s1 = seg
    R = [e for e in E if s0 <= e['seq'] <= s1]
    tops = [e for e in R if e['proxy'] == 'inbound' and not e['marker'] and not e['callback']]
    cb_tids = {e['tid'] for e in R if e['callback'] and e['tid']}
    groups = collections.defaultdict(list)
    for e in R:
        if e['proxy'] != 'inbound' and e['tid']:
            groups[e['tid']].append(e)
    owner = {}

    def containing(t0, pred=lambda t: True):
        c = [t for t in tops if t['t0'] <= t0 <= t['t1'] and pred(t)]
        return max(c, key=lambda t: t['t0']) if c else None

    for tid, g in groups.items():
        if tid in cb_tids:
            continue
        o = containing(g[0]['t0'])
        owner[tid] = o['seq'] if o else None
    # callback workflows (one trace id per engine workflow)
    cbs = collections.defaultdict(list)
    for e in R:
        if e['callback']:
            cbs[e['tid']].append(e)
    cb_owner = {}
    for tid, g in cbs.items():
        o = containing(g[0]['t0'], lambda t: t['method'] in ('POST', 'PUT'))
        cb_owner[tid] = o['seq'] if o else None

    step = 'start'
    marker_at = {}
    for e in R:
        if e['marker']:
            step = e['url'].split('/__marker/')[1]
        marker_at[e['seq']] = step

    index_rows = []
    for n, t in enumerate(tops, 1):
        st = marker_at[t['seq']]
        fname = f"C-{st[2:]}.md" if run == "C" else f"{run}-{n:02d}-{slug(t)}.md"
        children = []
        for tid, o in owner.items():
            if o == t['seq']:
                children += groups[tid]
        for tid, o in cb_owner.items():
            if o == t['seq']:
                children += cbs[tid] + groups.get(tid, [])
        children.sort(key=lambda e: e['seq'])
        # nesting depth: calls inside a callback's window and trace are indented under it
        cb_list = [c for c in children if c['callback']]

        def parent_cb(c):
            if c['callback'] or c['tid'] not in cb_tids:
                return None
            ps = [p for p in cb_list if p['tid'] == c['tid'] and p['t0'] <= c['t0'] <= p['t1']]
            return max(ps, key=lambda p: p['t0']) if ps else None

        L = []
        L.append(f"# {run}-{n:02d} {t['method']} {t['url']}\n")
        L.append(f"Run {run}, step `{marker_at[t['seq']]}`, proxy seq {t['seq']}, started {t['start'][11:23]}, "
                 f"took {t['durationMs']:.0f} ms, status **{t['status']}**, auth: {auth_kind(t)}.\n")
        L.append('## Request\n')
        L.append(f"`{t['method']} {t['url']}` (Host `{t['host']}`)\n")
        L.append(headers_block(t['reqHeaders'], t, 'req'))
        L.append(body_block(t, 'req', fname, run))
        L.append(f"\n## Response: {t['status']}\n")
        L.append(headers_block(t['resHeaders'], t, 'res'))
        L.append(body_block(t, 'res', fname, run))
        if children:
            L.append(f"\n## Calls while handling it ({len(children)})\n")
            L.append('Indented rows are calls the app made while handling the engine callback above them. `+ms` is from the '
                     'start of the incoming request.\n')
            L.append('| seq | +ms | ms | from -> to | method | URL | auth | status |\n|---|---|---|---|---|---|---|---|')
            for c in children:
                pc = parent_cb(c)
                ind = '&nbsp;&nbsp;&nbsp;&nbsp;' if pc else ''
                frm = 'Engine -> App' if c['callback'] else f"App -> {service(c)}"
                u = short_url(c)
                if c['callback']:
                    u = '**' + u.rsplit('/', 1)[1] + '**'
                L.append(f"| {c['seq']} | {ms(t['t0'], c['t0']):.0f} | {c['durationMs']:.0f} | {ind}{frm} | {c['method']} | `{u}` | {auth_kind(c)} | {c['status']} |")
            L.append('\n## Call details\n')
            for c in children:
                frm = 'Engine -> App callback' if c['callback'] else f"App -> {service(c)}"
                L.append(f"### seq {c['seq']}: {frm}: {c['method']} {c['url']}\n")
                L.append(f"+{ms(t['t0'], c['t0']):.0f} ms, took {c['durationMs']:.1f} ms, target `{c['target']}`, auth: {auth_kind(c)}\n")
                L.append('Request headers:\n' + headers_block(c['reqHeaders'], c, 'req'))
                if c['reqBody'].get('size'):
                    L.append('Request body:\n' + body_block(c, 'req', fname, run))
                L.append(f"Response **{c['status']}**" + (f", content-type `{c['resHeaders'].get('content-type', [''])[0]}`" if c['resHeaders'] else '') + ':\n')
                if c['proxy'] == 'inbound' or c['resHeaders'].get('location') or c['resHeaders'].get('etag'):
                    extra = {k: v for k, v in c['resHeaders'].items() if k in ('location', 'etag', 'x-instance-version', 'x-process-state-version')}
                    if extra:
                        L.append(headers_block(extra, c, 'res'))
                L.append(body_block(c, 'res', fname, run) + '\n')
        open(os.path.join(OUT, fname), 'w').write(cut_hmac('\n'.join(L)))
        index_rows.append((fname, t, children))
    summary[run] = index_rows

# --- index of calls per incoming request ----------------------------------------------------------------------------
L = ['# Calls per incoming request, all runs\n',
     'Generated by `capture/render.py` from the proxy logs. One block per request that reached the app from outside '
     '(browser or curl through the front door); engine callbacks are listed under the request whose process/next or '
     'instantiation they served, with the calls the app made while handling each callback indented.\n']
for run, rows in summary.items():
    L.append(f'\n## Run {run}\n')
    for fname, t, children in rows:
        L.append(f"\n### [{fname[:-3]}](exchanges/{fname}): {t['method']} `{short_url(t)}` -> {t['status']} ({t['durationMs']:.0f} ms, {auth_kind(t)})\n")
        if not children:
            continue
        L.append('| seq | +ms | ms | from -> to | method | URL | auth | status |\n|---|---|---|---|---|---|---|---|')
        cbl = [c for c in children if c['callback']]
        for c in children:
            inside = (not c['callback']) and any(p['tid'] == c['tid'] and p['t0'] <= c['t0'] <= p['t1'] for p in cbl)
            ind = '&nbsp;&nbsp;&nbsp;&nbsp;' if inside else ''
            frm = 'Engine -> App' if c['callback'] else f"App -> {service(c)}"
            u = short_url(c)
            if c['callback']:
                u = '**' + u.rsplit('/', 1)[1] + '**'
            L.append(f"| {c['seq']} | {ms(t['t0'], c['t0']):.0f} | {c['durationMs']:.0f} | {ind}{frm} | {c['method']} | `{u}` | {auth_kind(c)} | {c['status']} |")
open(os.path.join(OUT, '..', 'calls-by-request.md'), 'w').write('\n'.join(L) + '\n')

json.dump({run: [r[0] for r in rows] for run, rows in summary.items()}, open(os.path.join(OUT, '..', '.render-index.json'), 'w'), indent=1)
print({k: len(v) for k, v in summary.items()})
