#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../lang/rust"
cargo build --release --quiet --lib
objcopy --remove-section=.llvmbc --remove-section=.llvmcmd target/release/libfuzzymatch_rs.a
cargo build --release --quiet --lib --target wasm32-unknown-unknown
cp target/wasm32-unknown-unknown/release/fuzzymatch_rs.wasm ../../rustcall/fuzzymatch_rs.wasm
