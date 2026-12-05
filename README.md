# fuzzymatch

字符串与记录的模糊匹配。每个操作收一批（最多 1000 对，或一组查询对一组候选），按顺序给出每一项的结果；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/`。
- Go：`github.com/ZhijieGears/fuzzymatch`；`fuzzymatch.New()` 实现生成的 `gen.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-fuzzymatch serve --socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

功能目录分给这个 Gear 的功能：

- 模糊字符串匹配：编辑距离、读音（转写后比）、简称
- 实体对齐：公司名、地址、人名的不同写法
- 多字段记录去重（阈值）

操作：

- `compareStrings`：按一种度量比较每一对字符串，给出相似度（0 到 1，六位小数），编辑距离一类还给出距离。度量有 Levenshtein、不限制的 Damerau–Levenshtein、OSA、Hamming、LCS、Indel、Jaro、Jaro-Winkler，以及 RapidFuzz 3.14 的九种比率（`ratio`、`partial_ratio`、`token_sort_ratio`、`token_set_ratio`、`token_ratio`、三种 `partial_token_` 与 `wratio`），结果与 RapidFuzz 3.14.7 一致（两处例外见契约）。符号默认是 Unicode 码位，`unit: grapheme` 时是扩展字素簇（UAX #29，Unicode 18.0），带组合符号的字母、旗帜与表情序列算一个符号。`preprocess: default` 先照 RapidFuzz 的 `default_process` 处理（小写，非字母与数字变成空格）。
- `matchStrings`：每个查询在一组候选（最多 10000 个）里找最相似的，按相似度从高到低给出候选的下标，相同时按候选的次序；`limit` 与 `cutoff` 限定个数与最低相似度。

- `encodePhonetic`：名字的读音码，码相同就算读音相近：Soundex、Refined Soundex、Metaphone、Double Metaphone、NYSIIS、Match Rating、Kölner Phonetik、Caverphone 2 与 Daitch–Mokotoff，照 Apache Commons Codec 1.23.0 的默认设置。除了 Daitch–Mokotoff，值先转成大写、去掉变音符号，A–Z 以外的字母不读。拉丁字母以外的名字先转写（lexical 的 `toPinyin`、`romanize`）再编码：读音的比较就是“转写后比”。

- `matchAbbreviations`：简称是不是全称的缩写（IBM 与 International Business Machines，北大 与 北京大学），照 Schwartz 与 Hearst（2003）的算法；汉字、假名与谚文音节都算词首。对上时给出简称对应的那一段全称。

字符串按给出的样子比较：Unicode 规范形式、全半角、大小写、繁简与转写（拼音、罗马字）都不在这里做，调用方先用 lexical 的 `normalizeText`、`convertChinese`、`toPinyin`、`romanize`。

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 性能目标

## 候选与选择

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。读音码的编码器照 Apache Commons Codec 1.23.0（Apache-2.0）移植，`ops/dmrules.txt` 是它的规则文件；Commons Codec 的 NOTICE：Apache Commons Codec, Copyright 2002-2026 The Apache Software Foundation. This product includes software developed at The Apache Software Foundation (https://www.apache.org/).
