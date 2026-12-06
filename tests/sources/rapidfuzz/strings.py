# Writes compare-strings.json and match-strings.json here with RapidFuzz 3.14.7 (and regex 2026.12.2) as the reference:
# uv run --no-project --with rapidfuzz==3.14.7 --with regex==2026.12.2 python -I strings.py <dir>, where <dir>/jellyfish
# holds the testdata CSVs of https://github.com/jamesturk/jellyfish/tree/v1.3.0/testdata.
import csv, json, sys, os
import regex
from rapidfuzz import fuzz, fuzz_py, process, utils
from rapidfuzz.distance import Levenshtein, DamerauLevenshtein, OSA, Hamming, LCSseq, Indel, Jaro, JaroWinkler

src = sys.argv[1]
here = os.path.dirname(os.path.abspath(__file__))
pairs = []
def add(a, b):
    if (a, b) not in pairs: pairs.append((a, b))
for f in ['levenshtein.csv', 'damerau_levenshtein.csv', 'hamming.csv', 'jaro_distance.csv', 'jaro_winkler.csv']:
    for row in csv.reader(open(os.path.join(src, 'jellyfish', f), encoding='utf-8')):
        add(row[0], row[1])
for a, b in [
    ('this is a test', 'this is a test!'), ('fuzzy wuzzy was a bear', 'wuzzy fuzzy was a bear'),
    ('new york mets', 'the wonderful new york mets'), ('new york mets vs atlanta braves', 'atlanta braves vs new york mets'),
    ('js', 'vue js'), ('physics 2 vid', 'study physics physics 2'), ('ax b', 'a b a c b'), ('South Korea', 'North Korea'),
    ('b', ' b daadabbb'), ('hello', 'hello' + 'abcde' * 7), ('CA', 'ABC'), ('CA', 'AC'), ('aaaa', 'bbbb'),
    ('a' * 65 + 'CA' + 'a' * 65, 'b' + 'a' * 64 + 'AC' + 'a' * 64 + 'b'), ('0' * 64, '0' * 65), ('milyarder', 'milyarderlik'),
    ('北京大学', '北京大學'), ('東京都港区', '東京都 港区'), ('中国石油化工集团有限公司', '中国石化集团公司'), ('서울특별시', '서울시'),
    ('Ελλάδα', 'Ελλαδα'), ('Иванов Иван', 'Иван Иванова'), ('café', 'café'), ('Müller', 'Mueller'),
    ('🇩🇪 Berlin', '🇩🇰 Berlin'), ('こんにちは', 'こんにちわ'), ('Zoë', 'Zoëy'),
]:
    add(a, b)

edit = {'levenshtein': Levenshtein, 'damerau_levenshtein': DamerauLevenshtein, 'osa': OSA, 'hamming': Hamming,
        'lcs': LCSseq, 'indel': Indel}
sim = {'jaro': Jaro.similarity, 'jaro_winkler': JaroWinkler.similarity}
scorers = {'ratio': fuzz_py.ratio, 'partial_ratio': fuzz_py.partial_ratio, 'token_sort_ratio': fuzz_py.token_sort_ratio,
           'token_set_ratio': fuzz_py.token_set_ratio, 'token_ratio': fuzz_py.token_ratio,
           'partial_token_sort_ratio': fuzz_py.partial_token_sort_ratio, 'partial_token_set_ratio': fuzz_py.partial_token_set_ratio,
           'partial_token_ratio': fuzz_py.partial_token_ratio, 'wratio': fuzz_py.WRatio}

def graphemes(s): return regex.findall(r'\X', s)

def token_sort_clusters(a, b):
    def sort(s):
        tokens, cur = [], []
        for g in s:
            if g.isspace():
                if cur: tokens.append(tuple(cur)); cur = []
            else: cur.append(g)
        if cur: tokens.append(tuple(cur))
        out = []
        for t in sorted(tokens): out += list(t) + [' ']
        return out[:-1]
    return Indel.normalized_similarity(sort(a), sort(b)) * 100

def score(metric, a, b):
    if metric == 'token_sort_ratio' and isinstance(a, list):
        return {'similarity': round(token_sort_clusters(a, b) / 100, 6)}
    if metric in edit:
        m = edit[metric]
        return {'distance': m.distance(a, b), 'similarity': round(m.normalized_similarity(a, b), 6)}
    if metric in sim:
        return {'similarity': round(sim[metric](a, b), 6)}
    return {'similarity': round(scorers[metric](a, b) / 100, 6)}

def long(s): return len(s) > 64

cases = []
for metric in list(edit) + list(sim) + list(scorers):
    for a, b in pairs:
        c = {'params': {'metric': metric}, 'a': a, 'b': b}
        c.update(score(metric, a, b))
        cases.append(c)
for metric in ['levenshtein', 'osa', 'jaro_winkler', 'ratio', 'token_sort_ratio', 'partial_ratio']:
    for a, b in [('café', 'café'), ('🇩🇪 Berlin', '🇩🇰 Berlin'), ('Zoë', 'Zoëy'), ('👨‍👩‍👧 family', 'family 👨‍👩‍👦'),
                 ('नमस्ते', 'नमस्कार'), ('été', 'ete')]:
        c = {'params': {'metric': metric, 'unit': 'grapheme'}, 'a': a, 'b': b}
        c.update(score(metric, graphemes(a), graphemes(b)))
        cases.append(c)
for metric in ['ratio', 'token_set_ratio', 'wratio', 'levenshtein']:
    for a, b in [('new york mets', 'new YORK mets'), ('  Hello, World!  ', 'hello world'), ('İstanbul', 'istanbul'),
                 ('a_b-c', 'A B C'), ('Ⅻ ½', 'ⅻ ½')]:
        c = {'params': {'metric': metric, 'preprocess': 'default'}, 'a': a, 'b': b}
        c.update(score(metric, utils.default_process(a), utils.default_process(b)))
        cases.append(c)

note = ("Expected values from RapidFuzz 3.14.7 (rapidfuzz.distance, and the pure-Python rapidfuzz.fuzz_py divided by 100, rounded to 6 "
        "places). Pairs: the testdata CSVs of jellyfish v1.3.0 (levenshtein, damerau_levenshtein, hamming, jaro_distance, "
        "jaro_winkler; https://github.com/jamesturk/jellyfish/tree/v1.3.0/testdata), the examples of RapidFuzz's "
        "tests/test_fuzz.py and tests/distance/ (https://github.com/rapidfuzz/RapidFuzz/tree/v3.14.7/tests), and own "
        "pairs in CJK, Hangul, Greek, Cyrillic, with combining marks and flags. grapheme: RapidFuzz on the lists of "
        "extended grapheme clusters that the regex module's \\X gives. preprocess default: RapidFuzz's "
        "utils.default_process. fuzz_py rather than the C++ fuzz: the C++ scorers do not split tokens at U+0085 and U+00A0 "
        "(jellyfish's 'Hello,Â\\u00a0world!'), and for needles over 64 symbols try only some alignments of partial_ratio.")
json.dump({'operation': 'compareStrings', 'note': note, 'cases': cases}, open(os.path.join(here, 'compare-strings.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)

choices = ['New York Mets', 'New York Yankees', 'Atlanta Braves', 'New York Giants', 'Dallas Cowboys', 'new york mets',
           'Mets', '北京大学', '北京大學', '北京理工大学', '清华大学']
mcases = []
def extract(q, metric, limit, cutoff, pre):
    qq = utils.default_process(q) if pre else q
    scored = []
    for i, ch in enumerate(choices):
        cc = utils.default_process(ch) if pre else ch
        s = score(metric, qq, cc)['similarity']
        if s >= cutoff: scored.append((s, i))
    scored.sort(key=lambda t: (-t[0], t[1]))
    return [{'index': i, 'similarity': s} for s, i in scored[:limit]]
for q in ['new york', 'NY Mets', 'braves', '北京大学', 'zzz']:
    for metric, limit, cutoff, pre in [('wratio', 3, 0.5, False), ('ratio', 5, 0, True), ('token_set_ratio', 2, 0.8, True), ('jaro_winkler', 4, 0.6, False)]:
        params = {'metric': metric, 'choices': choices, 'limit': limit, 'cutoff': cutoff}
        if pre: params['preprocess'] = 'default'
        mcases.append({'params': params, 'query': q, 'matches': extract(q, metric, limit, cutoff, pre)})
# 1000 choices, where RapidFuzz 3.14.7 scores one query against many with its cached scorers.
first = ['Acme', 'Northern', 'Global', 'Pacific', 'Atlas', 'Summit', 'Golden', 'Silver', 'Royal', 'United']
second = ['Star', 'River', 'Bridge', 'Harbor', 'Valley', 'Peak', 'Field', 'Stone', 'Lake', 'Forest']
third = ['Trading', 'Holdings', 'Logistics', 'Foods', 'Energy', 'Systems', 'Partners', 'Motors', 'Textiles', 'Media']
many = [f'{a} {b} {c}' for c in third for b in second for a in first]
for q in ['northern star trading co', 'Acme Hldgs']:
    for metric, limit, cutoff, pre in [('wratio', 5, 0.6, False), ('ratio', 5, 0, True)]:
        choices = many
        params = {'metric': metric, 'choices': choices, 'limit': limit, 'cutoff': cutoff}
        if pre: params['preprocess'] = 'default'
        mcases.append({'params': params, 'query': q, 'matches': extract(q, metric, limit, cutoff, pre)})
for c in mcases:
    p = c['params']
    choices = p['choices']
    proc = utils.default_process if p.get('preprocess') else None
    sc = {'wratio': fuzz.WRatio, 'ratio': fuzz.ratio, 'token_set_ratio': fuzz.token_set_ratio, 'jaro_winkler': lambda a, b, **k: JaroWinkler.similarity(a, b, **k) * 100}[p['metric']]
    got = process.extract(c['query'], choices, scorer=sc, processor=proc, limit=None)
    ref = [i for _, s, i in got if round(s / 100, 6) >= p['cutoff']][:p['limit']]
    sims = [m['similarity'] for m in c['matches']]
    if len(set(sims)) == len(sims) and ref != [m['index'] for m in c['matches']]:
        print('order differs', c['query'], p['metric'], ref, c['matches'])
mnote = ("Expected values from RapidFuzz 3.14.7: each choice scored as in compare-strings.json, those at or above cutoff "
         "sorted by similarity, then by position; where no similarities tie the order is the one of "
         "rapidfuzz.process.extract. Queries and choices are own examples; four cases score 1000 choices built from fixed word lists.")
json.dump({'operation': 'matchStrings', 'note': mnote, 'cases': mcases}, open(os.path.join(here, 'match-strings.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
print(len(cases), len(mcases))
