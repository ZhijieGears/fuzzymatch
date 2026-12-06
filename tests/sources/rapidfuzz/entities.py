# Writes compare-entities.json here: cores and forms reviewed by hand in entities-reviewed.json, similarity from
# RapidFuzz 3.14.7: uv run --no-project --with rapidfuzz==3.14.7 python -I entities.py.
import json, os, sys, unicodedata
from rapidfuzz import fuzz_py
from rapidfuzz.distance import JaroWinkler

def unspaced(c):
    n = unicodedata.name(c, '')
    return n.startswith(('CJK UNIFIED', 'CJK COMPATIBILITY IDEOGRAPH', 'HIRAGANA', 'KATAKANA', 'HANGUL SYLLABLE'))

def words(core):
    out = []
    for piece in core.split(' '):
        run = ''
        for c in piece:
            if unspaced(c):
                if run: out.append(run); run = ''
                out.append(c)
            else:
                run += c
        if run: out.append(run)
    return out

def score(a, b):
    if not unspaced(a[0]) and not unspaced(b[0]) and (len(a) == 1 and b[0] == a[0] or len(b) == 1 and a[0] == b[0]):
        return 1.0
    return JaroWinkler.similarity(a, b, prefix_weight=0.1)

def name_similarity(a, b):
    if not a or not b:
        return 1.0 if len(a) == len(b) else 0.0
    pairs = sorted(((i, j, score(x, y)) for i, x in enumerate(a) for j, y in enumerate(b)), key=lambda p: -p[2])
    ua, ub, total, n = set(), set(), 0.0, 0
    for i, j, s in pairs:
        if i not in ua and j not in ub:
            ua.add(i); ub.add(j); total += s; n += 1
    for w in [w for i, w in enumerate(a) if i not in ua] + [w for j, w in enumerate(b) if j not in ub]:
        if unspaced(w[0]) or len(w) > 1:
            n += 1
    return total / n

here = os.path.dirname(os.path.abspath(__file__))
reviewed = os.path.join(here, 'entities-reviewed.json')
cases = []
for m in json.load(open(reviewed, encoding='utf-8')):
    a, b = m['a']['core'], m['b']['core']
    kind = m['params']['kind']
    if kind == 'person':
        sim = round(name_similarity(words(a), words(b)), 6)
    else:
        sim = round(fuzz_py.token_sort_ratio(a, b) / 100, 6)
    assert sim == m['similarity'], (m, sim)
    c = {'params': m['params'], 'a_text': m['a_in'], 'b_text': m['b_in'], 'similarity': sim, 'a': m['a'], 'b': m['b']}
    for k in ('forms_match', 'numbers_match'):
        if m.get(k) is not None:
            c[k] = m[k]
    cases.append(c)
note = ("Pairs: own, in English, German, French, Spanish, Chinese, Japanese and Korean. Cores and forms worked out by "
        "hand from the contract's rules and the data packages legalforms (GLEIF ELF code list v1.6, https://www.gleif.org/en/about-lei/code-lists/iso-20275-entity-legal-forms-code-list; for CN "
        "also the 2023 classification of entity types, Company Law article 7 and the partnership registration rules) "
        "and libpostal (libpostal v1.1.4 dictionaries, https://github.com/openvenues/libpostal/tree/v1.1.4/resources/dictionaries); without country or languages, all of them. Similarity: RapidFuzz 3.14.7 fuzz_py.token_sort_ratio / 100 of the cores (company, address); "
        "for person the pairing of words in the contract, with RapidFuzz's JaroWinkler (prefix weight 0.1).")
json.dump({'operation': 'compareEntities', 'note': note, 'cases': cases}, open(os.path.join(here, 'compare-entities.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
print(len(cases))
