use rapidfuzz::distance::{indel, jaro_winkler};

pub const RATIO: u32 = 0;
pub const JARO_WINKLER: u32 = 1;
pub const UNSUPPORTED: i32 = -1;
pub const INVALID_UTF8: i32 = -2;

#[repr(C)]
#[derive(Clone, Copy, Default)]
pub struct Match {
    pub index: u32,
    pub pad: u32,
    pub similarity: f64,
}

// rapidfuzz.utils.default_process (RapidFuzz 3.14.7): characters that are not letters or digits become spaces,
// the rest lower case, spaces trimmed at both ends.
fn default_process(s: &str) -> Vec<char> {
    let mut out: Vec<char> = Vec::with_capacity(s.len());
    for c in s.chars() {
        if c.is_alphanumeric() {
            out.extend(c.to_lowercase());
        } else {
            out.push(' ');
        }
    }
    let start = out.iter().position(|c| !c.is_whitespace()).unwrap_or(out.len());
    let end = out.iter().rposition(|c| !c.is_whitespace()).map_or(start, |i| i + 1);
    out[start..end].to_vec()
}

fn chars(s: &str, preprocess: bool) -> Vec<char> {
    if preprocess { default_process(s) } else { s.chars().collect() }
}

pub fn match_one(query: &str, choices: &[&str], metric: u32, preprocess: bool, limit: usize, cutoff: f64, out: &mut [Match]) -> i32 {
    let q = chars(query, preprocess);
    let mut found: Vec<Match> = Vec::new();
    match metric {
        // fuzz::ratio is indel's normalized similarity; fuzz::RatioBatchComparator of rapidfuzz 0.5.0 divides by
        // the longer length instead (ratio("new york", "new york mets") 0.762, the batch comparator 0.615).
        RATIO => {
            let scorer = indel::BatchComparator::new(q.iter().copied());
            for (i, c) in choices.iter().enumerate() {
                let s = scorer.normalized_similarity(chars(c, preprocess));
                if s >= cutoff {
                    found.push(Match { index: i as u32, pad: 0, similarity: s });
                }
            }
        }
        JARO_WINKLER => {
            let scorer = jaro_winkler::BatchComparator::new(q.iter().copied());
            for (i, c) in choices.iter().enumerate() {
                let s = scorer.normalized_similarity(chars(c, preprocess));
                if s >= cutoff {
                    found.push(Match { index: i as u32, pad: 0, similarity: s });
                }
            }
        }
        _ => return UNSUPPORTED,
    }
    found.sort_by(|a, b| b.similarity.total_cmp(&a.similarity));
    let n = found.len().min(limit).min(out.len());
    out[..n].copy_from_slice(&found[..n]);
    n as i32
}

#[unsafe(no_mangle)]
pub unsafe extern "C" fn match_batch(
    query: *const u8,
    query_len: u32,
    input: *const u8,
    offsets: *const u32,
    n: u32,
    metric: u32,
    preprocess: u32,
    limit: u32,
    cutoff: f64,
    out: *mut Match,
) -> i32 {
    let query = unsafe { core::slice::from_raw_parts(query, query_len as usize) };
    let offsets = unsafe { core::slice::from_raw_parts(offsets, n as usize + 1) };
    let input = unsafe { core::slice::from_raw_parts(input, offsets[n as usize] as usize) };
    let out = unsafe { core::slice::from_raw_parts_mut(out, limit as usize) };
    let Ok(query) = core::str::from_utf8(query) else { return INVALID_UTF8 };
    let mut choices = Vec::with_capacity(n as usize);
    for i in 0..n as usize {
        let Ok(c) = core::str::from_utf8(&input[offsets[i] as usize..offsets[i + 1] as usize]) else {
            return INVALID_UTF8;
        };
        choices.push(c);
    }
    match_one(query, &choices, metric, preprocess == 1, limit as usize, cutoff, out)
}

#[cfg(target_arch = "wasm32")]
#[unsafe(no_mangle)]
pub extern "C" fn alloc(size: u32) -> *mut u8 {
    let mut v = Vec::<u8>::with_capacity(size as usize);
    let p = v.as_mut_ptr();
    core::mem::forget(v);
    p
}
