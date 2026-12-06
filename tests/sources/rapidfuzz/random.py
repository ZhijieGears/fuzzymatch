# Writes random-pairs.json here: random pairs for every metric, scored by RapidFuzz 3.14.7 (distance, fuzz_py), for the
# differential test (sources_test.go): uv run --no-project --with rapidfuzz==3.14.7 python -I random.py 100.
import json, os, random, sys
from rapidfuzz import fuzz_py
from rapidfuzz.distance import Levenshtein, DamerauLevenshtein, OSA, Hamming, LCSseq, Indel, Jaro, JaroWinkler
random.seed(1)
alphabets = ['ab ', 'abcdef  ', 'aábcç日本  ', 'abcdefghijklmnopqrstuvwxyz     ']
edit = {'levenshtein': Levenshtein, 'damerau_levenshtein': DamerauLevenshtein, 'osa': OSA, 'hamming': Hamming, 'lcs': LCSseq, 'indel': Indel}
sim = {'jaro': Jaro.similarity, 'jaro_winkler': JaroWinkler.similarity}
fz = {'ratio': fuzz_py.ratio, 'partial_ratio': fuzz_py.partial_ratio, 'token_sort_ratio': fuzz_py.token_sort_ratio,
      'token_set_ratio': fuzz_py.token_set_ratio, 'token_ratio': fuzz_py.token_ratio,
      'partial_token_sort_ratio': fuzz_py.partial_token_sort_ratio, 'partial_token_set_ratio': fuzz_py.partial_token_set_ratio,
      'partial_token_ratio': fuzz_py.partial_token_ratio, 'wratio': fuzz_py.WRatio}
def rnd():
    al = random.choice(alphabets)
    n = random.choice([random.randint(0, 8), random.randint(0, 70), random.randint(60, 200)])
    return ''.join(random.choice(al) for _ in range(n))
def mutate(s):
    s = list(s)
    for _ in range(random.randint(0, 6)):
        op = random.random()
        i = random.randint(0, len(s))
        if op < 0.3: s.insert(i, random.choice('abc 日'))
        elif op < 0.6 and i < len(s): del s[i]
        elif op < 0.8 and i + 1 < len(s): s[i], s[i+1] = s[i+1], s[i]
        elif i < len(s): s[i] = random.choice('xyz')
    return ''.join(s)
n = int(sys.argv[1])
vectors = []
for metric in list(edit) + list(sim) + list(fz):
    for _ in range(n):
        a = rnd(); b = mutate(a) if random.random() < 0.7 else rnd()
        if metric.startswith('partial') or metric == 'wratio':
            a, b = a[:120], b[:120]
        if metric in edit:
            r = {'distance': edit[metric].distance(a, b), 'similarity': round(edit[metric].normalized_similarity(a, b), 6)}
        elif metric in sim:
            r = {'similarity': round(sim[metric](a, b), 6)}
        else:
            r = {'similarity': round(fz[metric](a, b) / 100, 6)}
        vectors.append({'metric': metric, 'a': a, 'b': b, **r})
note = f'RapidFuzz 3.14.7: {n} random pairs a metric, distance and normalized_similarity, fuzz_py scorers divided by 100, rounded to 6 places.'
json.dump({'note': note, 'vectors': vectors}, open(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'random-pairs.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=0)
