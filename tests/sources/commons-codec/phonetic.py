# Writes encode-phonetic.json here with Apache Commons Codec 1.23.0 as the reference: python3 -I phonetic.py <dir>
# <commons-codec-1.23.0.jar>, where <dir>/codectest holds src/test/java/org/apache/commons/codec/language/ of
# https://github.com/apache/commons-codec/tree/rel/commons-codec-1.23.0 and <dir>/jellyfish the testdata CSVs of
# https://github.com/jamesturk/jellyfish/tree/v1.3.0/testdata.
import csv, json, os, re, subprocess, sys, unicodedata, random

src, jar = sys.argv[1:3]
here = os.path.dirname(os.path.abspath(__file__))
java = os.path.join(here, 'Ref.java')
FOLDS = {'Æ': 'AE', 'Œ': 'OE', 'Ø': 'O', 'Ł': 'L', 'Đ': 'D', 'Þ': 'TH'}

def latin_words(s, keep=''):
    words, cur, space = [], '', False
    res = ''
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

tests = {
    'soundex': ['SoundexTest.java'], 'refined_soundex': ['RefinedSoundexTest.java'], 'metaphone': ['MetaphoneTest.java'],
    'double_metaphone': ['DoubleMetaphoneTest.java', 'DoubleMetaphone2Test.java'], 'nysiis': ['NysiisTest.java'],
    'match_rating': ['MatchRatingApproachEncoderTest.java'], 'cologne': ['ColognePhoneticTest.java'],
    'caverphone2': ['Caverphone2Test.java'], 'daitch_mokotoff': ['DaitchMokotoffSoundexTest.java'],
}
jelly = {'soundex': 'soundex.csv', 'metaphone': 'metaphone.csv', 'nysiis': 'nysiis.csv', 'match_rating': 'match_rating_codex.csv'}
own = ['Müller', 'Mueller', 'Ærøskøbing', 'Łódź', 'Zoë Saldaña', "O'Brien", 'Smith-Jones', 'José García', 'François',
       'Straße', 'Raj', 'Kowalczyk', 'Schwarzenegger', '王小明', 'Wang Xiaoming', 'Иванов', '', '123', 'Marc-Antoine']
random.seed(1)
values = {}
for algo, files in tests.items():
    lits = []
    for f in files:
        text = open(os.path.join(src, 'codectest', f), encoding='utf-8').read()
        for m in re.findall(r'"((?:[^"\\]|\\.)*)"', text):
            m = re.sub(r'\\u([0-9a-fA-F]{4})', lambda x: chr(int(x.group(1), 16)), m)
            if 2 <= len(m) <= 40 and re.fullmatch(r"[^\W\d_]+(?:[ '\-.,][^\W\d_]+)*", m) and len(m.split()) <= 3 and m not in lits:
                lits.append(m)
    if len(lits) > 80:
        lits = lits[:40] + random.sample(lits[40:], 40)
    if algo in jelly:
        for row in csv.reader(open(os.path.join(src, 'jellyfish', jelly[algo]), encoding='utf-8')):
            if row[0] not in lits: lits.append(row[0])
    values[algo] = lits + [o for o in own if o not in lits]

lines, keys = [], []
for algo, vs in values.items():
    for v in vs:
        if algo == 'daitch_mokotoff': inp = v
        else: inp = latin_words(v, 'Ç' if algo == 'double_metaphone' else '')
        keys.append((algo, v, inp))
        lines.append(f'{algo}\t{inp}')
res = subprocess.run(['java', '-cp', jar, java], input='\n'.join(lines) + '\n', capture_output=True, text=True, check=True).stdout.split('\n')
cases = []
for (algo, v, inp), r in zip(keys, res):
    codes = []
    if inp.strip() if algo != 'daitch_mokotoff' else any(c.isalpha() for c in v):
        for c in r.split('\t'):
            c = c.replace(' ', '') if algo == 'double_metaphone' else c
            if c and c not in codes: codes.append(c)
    if algo == 'daitch_mokotoff' and not any(c.isalpha() for c in v):
        codes = []
    cases.append({'params': {'algorithm': algo}, 'value': v, 'codes': codes})
note = ("Expected codes from Apache Commons Codec 1.23.0 (org.apache.commons.codec.language, default settings) on the "
        "value as the contract prepares it (upper case, diacritics removed, other letters dropped; daitch_mokotoff reads "
        "the value itself); double_metaphone without the space Commons Codec adds to the alternate code after a final J. "
        "Values: the string literals of Commons Codec's tests (src/test/java/org/apache/commons/codec/language/, "
        "https://github.com/apache/commons-codec/tree/rel/commons-codec-1.23.0), at most 80 per algorithm, the inputs of "
        "jellyfish v1.3.0's soundex, metaphone, nysiis and match_rating_codex testdata, and own names with diacritics, "
        "in other scripts and without letters.")
json.dump({'operation': 'encodePhonetic', 'note': note, 'cases': cases}, open(os.path.join(here, 'encode-phonetic.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
print(len(cases), {a: len(v) for a, v in values.items()})
