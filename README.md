# fuzzymatch

字符串与记录的模糊匹配。每个操作收一批（最多 1000 对，一组查询对一组候选，或一组记录），按顺序给出每一项的结果；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/`。
- Go：`github.com/ZhijieGears/fuzzymatch`；`fuzzymatch.New(dataDir, config)` 读数据包目录、实现生成的 `gen.Handler`，并给出它的加载单位（gearkit 的 `*Units`，`bench/load` 用它量加载）；`fuzzymatch.Open(dataDir, config)` 给出 `http.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-fuzzymatch serve --data DIR [--fetch]` 加 `--socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

功能目录分给这个 Gear 的功能：

- 模糊字符串匹配：编辑距离、读音（转写后比）、简称
- 实体对齐：公司名、地址、人名的不同写法
- 多字段记录去重（阈值）

操作：

- `compareStrings`：按一种度量比较每一对字符串，给出相似度（0 到 1，六位小数），编辑距离一类还给出距离。度量有 Levenshtein、不限制的 Damerau–Levenshtein、OSA、Hamming、LCS、Indel、Jaro、Jaro-Winkler，以及 RapidFuzz 3.14 的九种比率（`ratio`、`partial_ratio`、`token_sort_ratio`、`token_set_ratio`、`token_ratio`、三种 `partial_token_` 与 `wratio`），结果与 RapidFuzz 3.14.7 一致（两处例外见契约）。符号默认是 Unicode 码位，`unit: grapheme` 时是扩展字素簇（UAX #29，Unicode 18.0），带组合符号的字母、旗帜与表情序列算一个符号。`preprocess: default` 先照 RapidFuzz 的 `default_process` 处理（小写，非字母与数字变成空格）。
- `matchStrings`：每个查询在一组候选（最多 10000 个）里找最相似的，按相似度从高到低给出候选的下标，相同时按候选的次序；`limit` 与 `cutoff` 限定个数与最低相似度。
- `encodePhonetic`：名字的读音码，码相同就算读音相近：Soundex、Refined Soundex、Metaphone、Double Metaphone、NYSIIS、Match Rating、Kölner Phonetik、Caverphone 2 与 Daitch–Mokotoff，照 Apache Commons Codec 1.23.0 的默认设置。除了 Daitch–Mokotoff，值先转成大写、去掉变音符号，A–Z 以外的字母不读。拉丁字母以外的名字先转写（lexical 的 `toPinyin`、`romanize`）再编码：读音的比较就是“转写后比”。
- `matchAbbreviations`：简称是不是全称的缩写（IBM 与 International Business Machines，北大 与 北京大学），照 Schwartz 与 Hearst（2003）的算法；汉字、假名与谚文音节都算词首。对上时给出简称对应的那一段全称。
- `compareEntities`：同一家公司、同一个人、同一个地址的两种写法有多像（`kind`: `company`、`person`、`address`）。两边先做大小写折叠、切成词（汉字、假名与谚文音节一字一词）。公司名去掉两端的组织形式（GmbH、Inc.、S.A.、株式会社、有限公司）再按 `token_sort_ratio` 比，两边都有组织形式时 `forms_match` 说它们是不是同一种；人名去掉称谓（Dr.、Mr）、后缀与学位（Jr.、PhD），“姓, 名”倒回来，再逐词配对（Jaro-Winkler，首字母与以它开头的词算相同，没配上的首字母不扣分）；地址把街道类型、方位、单元、楼层与邮政信箱的缩写写全（St. → street，Hauptstr. → haupt straße），有几种全称的缩写（Tr：terrace、trail）取对方有的那一种，再按 `token_sort_ratio` 比，`numbers_match` 说门牌这类带数字的词是不是一样。结果带两边比较的核心部分与去掉的词，调用方看得到依据。
- `dedupRecords`：一批记录（最多 10000 条）里哪些是同一个：每个字段一种度量与权重，两边都有值的字段加权平均，不低于阈值的成对，按传递关系并成簇。分块规则（完整值、前几个字、读音码）决定哪些记录要比；不分块时两两都比，记录多时会用完时间预算而报 `gear.timeout`。

字符串按给出的样子比较：Unicode 规范形式、全半角、大小写、繁简与转写（拼音、罗马字）都不在这里做，调用方先用 lexical 的 `normalizeText`、`convertChinese`、`toPinyin`、`romanize`。

组织形式、称谓与地址用词是两个数据包，按许可分开，各自整个发布、在包里原地查（launchpad 的 Gear 规范 3.3 节）：

- **`legalforms`**（CC0）：各国的组织形式，取自 GLEIF 发布的 ISO 20275 组织形式代码表 v1.6（本地名称、转写与缩写）。中国另加国家统计局与市场监管总局的《关于市场主体统计分类的划分规定》（2023）里的登记类型、《公司法》第七条的“有限公司”“股份公司”与《合伙企业登记管理办法》第七条的“普通合伙”“特殊普通合伙”“有限合伙”（法律、法规与规范性文件不受著作权保护，《著作权法》第五条）；每个名称构建时都核对在存档的原文里。代码表里有的词都算组织形式，Bank 在一些国家是组织形式，所以没给国家时 Bank of America 的核心部分是 of america（两边一样去掉，不影响比较）。libpostal 的 `company_types` 没有用：其中有 group、chartered 这类不是组织形式的词。
- **`libpostal`**（MIT）：各语言的称谓、后缀、学位与地址用词，取自 libpostal v1.1.4 的词表（`personal_titles`、`personal_suffixes`、`academic_degrees`、`street_types`、`directionals`、单元、楼层、邮政信箱与连写后缀）。
- **包里的行**：每个国家或语言一组行，另有全部国家或语言合起来的一组（请求没给 `country` 或 `languages` 时用），构建时就合好，查询只按键查一次。
- **构建与发布**：来源原文存档在 `data/<表>/sources/`（各带 `sources.json`），随包带上。`go run ./data/build build <表> data/<表>/sources <目录>` 建包，`go run ./data/build list <表> <目录> https://github.com/ZhijieGears/fuzzymatch gear.yaml` 写好 `gear.yaml` 的条目（gearkit go/v0.5.1）。它们是快照：只在需要时重取来源、发新的一版。两张表都不设更新周期（gearkit 的 `Recipe.Updates`），也不写内容截至的日期（`Meta.Covers`）：GLEIF 只说会不定期（“periodically”）发布代码表的新版，中国的组织形式随法规修改，libpostal 不按计划发版（最近的发布 v1.1 在 2018 年），来源都没有说内容截至哪天；照 Gear 规范 3.3 节，先发数据包（标签 `data/<表>/<版本>`），再改清单、测试在新数据上跑过，发 Gear 的末位版本。
- **请求用哪些**：`compareEntities` 的公司比较用 `legalforms` 里请求的 `country` 的组织形式，没给就用全部国家的；人名与地址用 `libpostal` 里 `languages` 的词，没给就用全部语言的。包里没有的国家或语言列在结果的 `no_data_for`，不加词，照样比较。要用的包没装时报 `data_missing`（503），不退回到不去组织形式的比较：结果会悄悄变差，调用方看不出来。其余操作照常。
- **加载**（launchpad 性能规范第 2 节）：两个包与 Daitch–Mokotoff 的规则表各是一个加载单位；加载一个包时映射（mmap）它、取出查询要用的索引。默认启动时加载全部单位；配置 `lazy`（gearkit 的共用配置，`serve --config FILE`，例如 `{"lazy":["libpostal"]}`）列出的单位第一次用到时才加载。全部用例在启动时加载的方式下跑，每个单位另有一个用例在懒加载的方式下跑（`gear_test.go` 的 `unitCase`）。三个单位一起加载约 0.61 ms、堆约 161 KB（Daitch–Mokotoff 约 62 µs，legalforms 约 0.13 ms，libpostal 约 0.53 ms；`bench/load`，2026-12-07 在 10a5176 上量）。

## 用例

每个用例写明期望值的出处（`source`）：`compare-entities.json` 的核心部分、去掉的词、`forms_match` 与 `numbers_match` 按契约的规则对照代码表手算，`source` 是组织形式或词表的出处网址；其余是 `reference`，由别的语言的参照实现算出。参照的输出存在 `tests/sources/`（Gear 规范 2.4 节的差分核对），头部 `reference` 写明 `name`（与 `candidates.yaml` 里的候选名一字不差）、`version`、`runtime` 与调用方式 `settings`；`reference_test.go` 逐条比：带 `cases` 的文件每个用例一条，结果就是用例的期望值；带 `operation` 的文件是随机的输入，结果与本 Gear 自己的回答比。只比参照给得出的字段（`not_expressed` 写明其余的为什么不比），条目的 `differs` 写明参照答得不同的理由、`skip` 写明整条不比的理由、`asked` 记下参照被问到的用例字段（例如实体的核心部分，变了说明向量过时）；缺用例、重复、没写理由、写了不同却一致的，测试都报错。导出的程序不在仓库里：照 v0.2.2 的 `tests/sources/` 里各参照的脚本，对用例的输入问一遍参照，把回答按契约的形状（相似度除以 100、六位小数，读音码去重）原样写出，不改内容，答得不同的写进 `differs`；改了用例或换了参照的版本就重新导出。

- `rapidfuzz-compare-strings.json`：RapidFuzz 3.14.7（CPython 3.14.4）的 `rapidfuzz.distance` 与纯 Python 的 `fuzz_py`，字素簇由 regex 2026.12.2 的 `\X` 切分，对 `compare-strings.json` 的每个用例。
- `rapidfuzz-match-strings.json`：同一个 RapidFuzz 逐个候选打分、按契约排序取前 `limit` 个（相似度不并列时与 `process.extract` 的次序核对过），对 `match-strings.json`。
- `rapidfuzz-compare-entities.json`：同一个 RapidFuzz 在用例的两个核心部分上算的相似度（公司与地址 `token_sort_ratio`，人名按契约逐词配对的 Jaro-Winkler），对 `compare-entities.json`。
- `rapidfuzz-dedup-records.json`：同一个 RapidFuzz 的打分器照契约加权、成对、并簇，Soundex 分块的键由 Apache Commons Codec 1.23.0 算，对 `dedup-records.json`。
- `rapidfuzz-random-pairs.json`：同一个 RapidFuzz 在每种度量 100 对随机的串（重复的只留一对）上的回答，与本 Gear 比。
- `commons-codec-encode-phonetic.json`：Apache Commons Codec 1.23.0（OpenJDK 25.0.4.1）在契约预处理后的值上的读音码，对 `encode-phonetic.json`；双 Metaphone 末尾 J 的备选码带空格、没有可读字母的值它照样给码，这几条写在 `differs`。
- `commons-codec-random-names.json`：同一个 Commons Codec 在每种算法 200 个随机名字（重复的只留一个）上的读音码，与本 Gear 比。
- `schwartz-hearst-match-abbreviations.json`：Schwartz 与 Hearst（2003）的 `ExtractAbbrev.java` 的 Java 转写 `SH.java`（OpenJDK 25.0.4.1，加上契约对汉字、假名与谚文的扩展），对 `match-abbreviations.json`。

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 候选与选择

对比程序在 [`bench/`](bench/)（单独的模块，候选库不进这个 Gear 的依赖），照 devkit 的约定：`bench/compare/parts.go` 列出各部分与候选，`bench/cases` 读用例；`bench/adapt/<候选>` 的 `Prepare` 在计时之外读用例，`Run` 计时，把库的输出写成契约的结果；常驻内存由 `bench/footprint/<候选>` 量。用法见 devkit 的 README，原始输出在 `bench/results/`。

每个部分都选了自己写的，各候选不选的理由在 `candidates.yaml` 的 `why` 与 `out`。只有 Levenshtein 距离与 Damerau–Levenshtein 与 OSA 距离有不止一个候选用例全过（agnivade/levenshtein、go-edlib、adrg/strutil），计时比较（`bench/results/2026-12-06-949b51c/`）：Levenshtein 自己写的每个值约 203 ns，agnivade/levenshtein 约 230 ns（慢约 12%，两轮的波动在 1% 以内），go-edlib 约 0.89 µs，adrg/strutil 约 1.6 µs；Damerau–Levenshtein 与 OSA 自己写的约 1.7 µs，go-edlib 约 3.0–3.2 µs（慢约 75%）。都选自己写的；别的部分只有自己写的用例全过或别的候选有硬性缺陷，适配已定，不测（launchpad `docs/platform/gears.md` 2.3 节）。

- Kölner Phonetik：tilotech/go-phonetics 把连字符两边的词连成一个再编码（Marc-Antoine），用例里有这一条，它不过。
- 一对多的匹配：rapidfuzz-rs 0.5.0 经 cgo 与 WASM 试过（缺 WRatio、token_* 与 partial_ratio，代码与读数在标签 `tried/rust`）。RapidFuzz 的 `process.extract` 曾比原来的自己写的快 4–5 倍，原因是它为同一个查询预先建好位向量（cached scorer）；自己写的照同样的做法用 Go 改写后每个查询约 88 µs，对它的约 66 µs（1000 个候选），差别对项目没有实际影响，交付它要单独部署 Python 服务（`out: deploy`）。RapidFuzz 出新的算法、或调用方的候选数常到上万时复测。
- 实体对齐：没有一个候选比较两个名字并去掉组织形式、称谓与地址用词（libpostal 只管地址，Python 的几个只切分或只去组织形式），都缺核心功能，没有测。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。数据包 `libpostal` 是 MIT（libpostal，Copyright (c) 2015 openvenues），`legalforms` 是 CC0（GLEIF 与中国的法规）。读音码的编码器照 Apache Commons Codec 1.23.0（Apache-2.0）移植，`ops/dmrules.txt` 是它的规则文件；它的署名在 [`NOTICE`](NOTICE)，再分发时随带。
