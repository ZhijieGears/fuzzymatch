# Writes random-names.json here: random names for every algorithm, encoded by Apache Commons Codec 1.23.0, for the
# differential test (sources_test.go): python3 -I random.py <commons-codec-1.23.0.jar> 200.
import json, os, random, subprocess, sys, unicodedata
here = os.path.dirname(os.path.abspath(__file__))
java, jar, n = os.path.join(here, 'Ref.java'), sys.argv[1], int(sys.argv[2])
vectors = []
FOLDS = {'Æ': 'AE', 'Œ': 'OE', 'Ø': 'O', 'Ł': 'L', 'Đ': 'D', 'Þ': 'TH'}
def latin_words(s, keep=''):
    res, space = '', False
    for ch in s.upper():
        if not ch.isalpha():
            space = len(res) > 0
            continue
        if ch in keep: add = ch
        elif ch in FOLDS: add = FOLDS[ch]
        else: add = ''.join(d for d in unicodedata.normalize('NFD', ch) if 'A' <= d <= 'Z')
        if not add: continue
        if space: res += ' '; space = False
        res += add
    return res
random.seed(2)
syll = ['a', 'e', 'i', 'o', 'u', 'y', 'b', 'c', 'ch', 'sch', 'ck', 'cz', 'd', 'dg', 'f', 'g', 'gh', 'gn', 'h', 'j', 'k', 'kn',
        'l', 'll', 'm', 'mb', 'n', 'p', 'ph', 'q', 'r', 's', 'sh', 'sz', 't', 'th', 'tch', 'tz', 'v', 'w', 'wh', 'x', 'z',
        'ç', 'ñ', 'ö', 'ü', 'ß', 'ą', 'ę', 'ł', 'ţ', ' ', '-', "'", 'van ', 'mc', 'mac']
algos = ['soundex', 'refined_soundex', 'metaphone', 'double_metaphone', 'nysiis', 'match_rating', 'cologne', 'caverphone2', 'daitch_mokotoff']
rows = []
for a in algos:
    for _ in range(n):
        v = ''.join(random.choice(syll) for _ in range(random.randint(1, 8)))
        v = v.capitalize() if random.random() < 0.5 else v
        rows.append((a, v, v if a == 'daitch_mokotoff' else latin_words(v, 'Ç' if a == 'double_metaphone' else '')))
res = subprocess.run(['java', '-cp', jar, java], input=''.join(f'{a}\t{i}\n' for a, _, i in rows), capture_output=True, text=True, check=True).stdout.split('\n')
for (a, v, inp), r in zip(rows, res):
    codes = []
    has = any(c.isalpha() for c in v) if a == 'daitch_mokotoff' else inp != ''
    if has:
        for c in r.split('\t'):
            c = c.replace(' ', '') if a == 'double_metaphone' else c
            if c and c not in codes: codes.append(c)
    vectors.append({'algorithm': a, 'value': v, 'codes': codes})
note = f'Apache Commons Codec 1.23.0: {n} random names an algorithm, prepared as in encode-phonetic.json.'
json.dump({'note': note, 'vectors': vectors}, open(os.path.join(here, 'random-names.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=0)
