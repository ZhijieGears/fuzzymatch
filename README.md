# fuzzymatch

字符串与记录的模糊匹配。每个操作收一批（最多 1000 对，一组查询对一组候选，或一组记录），按顺序给出每一项的结果；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/`。
- Go：`github.com/ZhijieGears/fuzzymatch`；`fuzzymatch.New(dataDir)` 读数据包目录、实现生成的 `gen.Handler`（`fuzzymatch.Open(dataDir)` 给出 `http.Handler`），launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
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

组织形式、称谓与地址用词是数据包 `entityforms`，按国家与语言拆开，同一个标签发布（launchpad 的 Gear 规范 3.3 节）：`entityforms-country-<国家>` 是这个国家的组织形式，取自 GLEIF 发布的 ISO 20275 组织形式代码表 v1.6（CC0，本地名称、转写与缩写），中国另加国家统计局与市场监管总局的《关于市场主体统计分类的划分规定》（2023）里的登记类型、《公司法》第七条的“有限公司”“股份公司”与《合伙企业登记管理办法》第七条的“普通合伙”“特殊普通合伙”“有限合伙”（法律、法规与规范性文件不受著作权保护，《著作权法》第五条）；`entityforms-lang-<语言>` 是这种语言的称谓、后缀、学位与地址用词，取自 libpostal v1.1.4 的词表（MIT，按语言的 `personal_titles`、`personal_suffixes`、`academic_degrees`、`street_types`、`directionals`、单元、楼层、邮政信箱与连写后缀）。来源原文按包放在 `data/entityforms/countries/sources/` 与 `data/entityforms/<语言>/sources/`，随包带上；`go run ./data/manifest` 从它们构建全部包并重写 `gear.yaml` 的 `data` 列表；中国的每个名称构建时都核对在存档的原文里。它们是快照：只在需要时重取来源、发新的一版，不用发 Gear 的新版本。`compareEntities` 的公司比较用请求里 `country` 那一国的组织形式，没给就用装上的全部国家；人名与地址用 `languages` 的词，没给就用装上的全部语言。请求的国家或语言没装、或者一份都没装时报 `data_missing`（503），不退回到不去组织形式的比较：结果会悄悄变差，调用方看不出来。每个装上的包是一个加载单位，Daitch–Mokotoff 的规则表也是一个；加载单位时打开包、建出词表后关掉包。默认启动时加载全部单位，并合并出不指定国家、语言时用的两份词表；配置 `lazy`（`gear.yaml` 的 `config`，现在经环境变量 `FUZZYMATCH_CONFIG` 以 JSON 给出，例如 `{"lazy":["entityforms-*"]}`）列出的单位第一次用到时才加载（launchpad 性能规范第 2 节）。几种语言的组合合并后缓存，最多 64 种，满了清空重建。测试在两种方式下各跑一遍。其余操作照常。libpostal 的 `company_types` 没有用：其中有 group、chartered 这类不是组织形式的词。代码表里有的词都算组织形式，Bank 在一些国家是组织形式，所以没给国家时 Bank of America 的核心部分是 of america（两边一样去掉，不影响比较）。

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 性能目标

## 候选与选择

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。

分支 `try/rust` 加了一对多的匹配的 Rust 候选：`bench/lang/rust` 在 rapidfuzz-rs 0.5.0 上照契约写查询、排序与默认预处理，分别经 cgo（静态库）与 WASM（wazero）调用（`bench/rustcall/`）；量之前先跑 `bench/rustcall/build.sh`（要 cargo、`wasm32-unknown-unknown` 目标与 objcopy：Go 不接受带 LLVM 位码段的静态库，构建后去掉 `.llvmbc`、`.llvmcmd`）。实体对齐与记录去重没有成熟的 Rust 库，理由写在 `candidates.yaml`。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。数据包 `entityforms-lang-<语言>` 是 MIT（libpostal，Copyright (c) 2015 openvenues），`entityforms-country-<国家>` 是 CC0（GLEIF）。读音码的编码器照 Apache Commons Codec 1.23.0（Apache-2.0）移植，`ops/dmrules.txt` 是它的规则文件；它的署名在 [`NOTICE`](NOTICE)，再分发时随带。
