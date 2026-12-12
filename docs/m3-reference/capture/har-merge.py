#!/usr/bin/env python3
"""Merge Playwright HARs into one and redact them: har-merge.py OUT IN...

Cookie values, Set-Cookie values and X-XSRF-TOKEN headers are replaced (a JWT cookie keeps header and payload, its
signature becomes <sig>); JWT signatures anywhere else become <sig>. JS/CSS/fonts were already left out by the
recorder's URL filter.
"""
import json, re, sys

JWT = re.compile(r'(eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+)\.[A-Za-z0-9_-]+')


def red(v):
    return JWT.sub(r'\1.<sig>', v) if JWT.search(v) else '<redacted>'


def cookie_header(v):
    return '; '.join(p.split('=', 1)[0] + '=' + red(p.split('=', 1)[1]) if '=' in p else p for p in v.split('; '))


def walk(o):
    if isinstance(o, dict):
        return {k: walk(v) for k, v in o.items()}
    if isinstance(o, list):
        return [walk(x) for x in o]
    if isinstance(o, str):
        return JWT.sub(r'\1.<sig>', o)
    return o


out, ins = sys.argv[1], sys.argv[2:]
merged = None
for p in ins:
    h = json.load(open(p))
    for e in h['log']['entries']:
        for side in ('request', 'response'):
            r = e[side]
            for c in r.get('cookies', []):
                c['value'] = red(c['value'])
            for hd in r.get('headers', []):
                n = hd['name'].lower()
                if n == 'cookie':
                    hd['value'] = cookie_header(hd['value'])
                elif n == 'set-cookie':
                    k, _, rest = hd['value'].partition('=')
                    val, sep, attrs = rest.partition(';')
                    hd['value'] = k + '=' + red(val) + sep + attrs
                elif n in ('x-xsrf-token',):
                    hd['value'] = '<redacted>'
    if merged is None:
        merged = h
    else:
        merged['log']['pages'] += h['log'].get('pages', [])
        merged['log']['entries'] += h['log']['entries']
merged = walk(merged)
json.dump(merged, open(out, 'w'), indent=1, ensure_ascii=False)
print(out, len(merged['log']['entries']), 'entries')
