# Builds tests/cases/match-abbreviations.json; Latin-script pairs checked against SH.java, the transcription of Schwartz and Hearst (2003).
import json, os, subprocess, sys
java, out = sys.argv[1], sys.argv[2]
latin = [
    ('HSF', 'heat shock transcription factor'), ('HSF', 'heat shock factor'), ('IBM', 'International Business Machines'),
    ('AT&T', 'American Telephone and Telegraph'), ('NASA', 'National Aeronautics and Space Administration'),
    ('WHO', 'World Health Organization'), ('UNESCO', 'United Nations Educational, Scientific and Cultural Organization'),
    ('PKU', 'Peking University'), ('Inc.', 'Incorporated'), ('Ltd', 'Limited'), ('Corp.', 'Corporation'),
    ('ONU', 'Organización de las Naciones Unidas'), ('UE', 'Unión Europea'), ('BBVA', 'Banco Bilbao Vizcaya Argentaria'),
    ('GmbH', 'Gesellschaft mit beschränkter Haftung'), ('S.A.', 'Sociedad Anónima'), ('5-HT', '5-hydroxytryptamine'),
    ('ABC', 'Beijing'), ('MIT', 'Harvard University'), ('test', 'a test case'), ('a', 'apple'), ('123', 'one two three'),
    ('HS', 'the anti-heat shock'), ('IBM', 'International Business'), ('NY', 'the city of New York'),
    ('UN', 'United Nations of the world and its many other peoples'), ('ABCDEFGHIJK', 'a b c d e f g h i j k'),
    ('ca', 'cancer'), ('USA', 'United States of America'), ('Dr', 'Doctor'), ('St', 'Street'), ('Ave', 'Avenue'),
]
res = subprocess.run(['java', java], input=''.join(f'{s}\t{l}\n' for s, l in latin), capture_output=True, text=True, check=True).stdout.split('\n')
cases = []
for (s, l), r in zip(latin, res):
    c = {'short': s, 'long': l, 'match': r != ''}
    if r: c['long_form'] = r
    cases.append(c)
unspaced = [
    ('北大', '北京大学', '北京大学'), ('中石化', '中国石油化工集团有限公司', '中国石油化工集团有限公司'), ('清华', '清华大学', '清华大学'),
    ('港大', '香港大学', '港大学'), ('北大', '国立北京大学', '北京大学'), ('서울대', '서울대학교', '서울대학교'),
    ('東大', '東京大学', '東京大学'), ('北大', '南京大学', None), ('工行', '中国工商银行', '工商银行'), ('大学', '北京大学', None),
]
for s, l, r in unspaced:
    c = {'short': s, 'long': l, 'match': r is not None}
    if r: c['long_form'] = r
    cases.append(c)
note = ("Latin-script pairs: own examples in the manner of Schwartz and Hearst (2003), expected results from the "
        "transcription of their findBestLongForm and the checks of extractAbbrPair (ExtractAbbrev.java as in "
        "https://github.com/TeamCohen/MinorThird); 'HSF, heat shock transcription factor' is the paper's example. "
        "Han, kana and Hangul pairs follow the contract's extension (every such character starts a word) and were "
        "worked out by hand.")
json.dump({'operation': 'matchAbbreviations', 'note': note, 'cases': cases}, open(os.path.join(out, 'match-abbreviations.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
