# Writes dedup-records.json here with RapidFuzz 3.14.7 and Apache Commons Codec 1.23.0 (../commons-codec/Ref.java) for
# soundex keys: uv run --no-project --with rapidfuzz==3.14.7 python -I dedup.py <commons-codec-1.23.0.jar>.
import json, os, re, subprocess, sys, unicodedata
from rapidfuzz import fuzz_py, utils
from rapidfuzz.distance import JaroWinkler, Levenshtein

here = os.path.dirname(os.path.abspath(__file__))
java, jar = os.path.join(here, '..', 'commons-codec', 'Ref.java'), sys.argv[1]
records = [
    {"name": "John Smith", "city": "New York", "born": "1980-05-01"},
    {"name": "Jon Smith", "city": "New York", "born": "1980-05-01"},
    {"name": "Smith John", "city": "NYC", "born": "1980-05-01"},
    {"name": "Jane Doe", "city": "Boston", "born": "1975-02-11"},
    {"name": "Jane Do", "city": "Boston", "born": ""},
    {"name": "Robert Brown", "city": "Chicago", "born": "1990-12-12"},
    {"name": "Rupert Brown", "city": "Chicago", "born": "1990-12-12"},
    {"name": "Bob Brown"},
    {"name": "张伟", "city": "北京", "born": "1985-03-03"},
    {"name": "张 伟", "city": "北京市", "born": "1985-03-03"},
    {"name": "Maria Garcia", "city": "Madrid", "born": "1970-07-07"},
    {"name": "María García", "city": "Madrid", "born": "1970-07-07", "note": "ignored"},
    {},
]
F = lambda name, metric, **k: dict(name=name, metric=metric, **k)
requests = [
    {"fields": [F("name", "jaro_winkler", weight=2), F("city", "ratio"), F("born", "levenshtein")], "threshold": 0.85, "records": records},
    {"fields": [F("name", "jaro_winkler", weight=2), F("city", "ratio"), F("born", "levenshtein")], "blocking": [{"field": "name", "method": "prefix", "length": 2}], "threshold": 0.85, "records": records},
    {"fields": [F("name", "token_sort_ratio", preprocess="default")], "blocking": [{"field": "name", "method": "phonetic", "algorithm": "soundex"}], "threshold": 0.9, "records": records},
    {"fields": [F("name", "wratio", preprocess="default"), F("city", "jaro")], "blocking": [{"field": "born", "method": "exact"}, {"field": "city", "method": "prefix"}], "threshold": 0.6, "records": records},
    {"fields": [F("name", "ratio")], "threshold": 0, "records": records},
    {"fields": [F("name", "ratio")], "threshold": 0.5, "records": records[:1]},
]

def latin(v):
    v = ''.join(c for c in unicodedata.normalize('NFD', v.upper()) if not unicodedata.combining(c))
    return ' '.join(re.sub(r'[^A-Z ]', '', v).split())

def soundex(values):
    r = subprocess.run(['java', '-cp', jar, java], input=''.join(f'soundex\t{latin(v)}\n' for v in values), capture_output=True, text=True, check=True).stdout.split('\n')
    return {v: c if latin(v) else '' for v, c in zip(values, r)}

sx = soundex([r['name'] for r in records if r.get('name')])
scorers = {
    'jaro_winkler': lambda a, b: JaroWinkler.similarity(a, b, prefix_weight=0.1),
    'jaro': lambda a, b: JaroWinkler.similarity(a, b, prefix_weight=0),
    'levenshtein': Levenshtein.normalized_similarity,
    'ratio': lambda a, b: fuzz_py.ratio(a, b) / 100,
    'token_sort_ratio': lambda a, b: fuzz_py.token_sort_ratio(a, b) / 100,
    'wratio': lambda a, b: fuzz_py.WRatio(a, b) / 100,
}

def keys(rule, v):
    if rule['method'] == 'phonetic':
        return [sx[v]] if sx[v] else []
    v = utils.default_process(v)
    if not v: return []
    return [v[:rule.get('length', 3)] if rule['method'] == 'prefix' else v]

def dedup(req):
    recs, fields = req['records'], req['fields']
    def sim(i, j):
        total = weights = 0.0
        for f in fields:
            a, b = recs[i].get(f['name'], ''), recs[j].get(f['name'], '')
            if not a or not b: continue
            if f.get('preprocess') == 'default': a, b = utils.default_process(a), utils.default_process(b)
            w = f.get('weight', 1)
            total += w * scorers[f['metric']](a, b); weights += w
        return None if weights == 0 else round(total / weights, 6)
    n = len(recs)
    cand = set()
    if not req.get('blocking'):
        cand = {(i, j) for i in range(n) for j in range(i + 1, n)}
    else:
        for r in req['blocking']:
            blocks = {}
            for i, rec in enumerate(recs):
                if rec.get(r['field']):
                    for k in keys(r, rec[r['field']]): blocks.setdefault(k, set()).add(i)
            for b in blocks.values():
                cand |= {(i, j) for i in b for j in b if i < j}
    pairs, parent = [], list(range(n))
    def find(i):
        while parent[i] != i: i = parent[i]
        return i
    for i, j in sorted(cand):
        s = sim(i, j)
        if s is not None and s >= req['threshold']:
            pairs.append({'a': i, 'b': j, 'similarity': s})
            parent[find(j)] = find(i)
    groups = {}
    for i in range(n): groups.setdefault(find(i), []).append(i)
    clusters = sorted([g for g in groups.values() if len(g) > 1], key=lambda g: g[0])
    return {'pairs': pairs, 'clusters': clusters}

cases = [dict(request=q, **dedup(q)) for q in requests]
note = ("Own records and requests. Expected pairs from RapidFuzz 3.14.7 (JaroWinkler with prefix weight 0.1, "
        "Levenshtein.normalized_similarity, the pure-Python fuzz_py scorers divided by 100, utils.default_process) "
        "weighted as the contract says, rounded to 6 places; soundex blocking keys from Apache Commons Codec 1.23.0.")
json.dump({'operation': 'dedupRecords', 'note': note, 'cases': cases}, open(os.path.join(here, 'dedup-records.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
for c in cases: print(len(c['pairs']), c['clusters'])
