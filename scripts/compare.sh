#!/usr/bin/env bash
# statusline.sh と Go 実装の出力が一致するかを突き合わせる。
#
#   ./scripts/compare.sh
#
# 時刻に依存する項目（リセットまでの残り、枯渇ペース）があるので、
# 境界に乗らない値を選んでいる。jq が必要（シェル版の依存）。
set -uo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
sh_impl=$root/shell/statusline.sh
bin=$(mktemp -d)/claude-status-line
go build -o "$bin" "$root" || exit 1
bash_bin=/bin/bash
[ -x "$bash_bin" ] || bash_bin=$(command -v bash)

now=$(date +%s)
pass=0
fail=0

# run_case <名前> <JSON> [環境変数=値 ...]
run_case() {
  local name=$1 json=$2
  shift 2
  local a b
  a=$(printf '%s' "$json" | env "$@" "$bash_bin" "$sh_impl")
  b=$(printf '%s' "$json" | env "$@" "$bin")
  if [ "$a" = "$b" ]; then
    pass=$((pass + 1))
    printf 'ok   %s\n' "$name"
  else
    fail=$((fail + 1))
    printf 'FAIL %s\n' "$name"
    diff <(printf '%s\n' "$a" | cat -v) <(printf '%s\n' "$b" | cat -v) | sed 's/^/     | /'
  fi
}

# 代表的な 1 セッション分の入力。引数で一部を差し替える。
payload() {
  local ctx_pct=${1:-37} dur=${2:-5040000} rl5=${3:-42} rl7=${4:-8} \
        rl5_at=${5:-$((now + 11400))} rl7_at=${6:-$((now + 440000))} \
        proj=${7:-claude-status-line} cwd=${8:-$root}
  cat <<JSON
{
  "model": {"display_name": "Opus 5 (1M context)"},
  "context_window": {"context_window_size": 1000000, "used_percentage": $ctx_pct, "total_input_tokens": 148200},
  "cost": {"total_duration_ms": $dur, "total_lines_added": 142, "total_lines_removed": 18},
  "effort": {"level": "xhigh"},
  "thinking": {"enabled": true},
  "workspace": {"repo": {"name": "$proj"}, "project_dir": "$cwd"},
  "cwd": "$cwd",
  "rate_limits": {
    "five_hour": {"used_percentage": $rl5, "resets_at": $rl5_at},
    "seven_day": {"used_percentage": $rl7, "resets_at": $rl7_at}
  }
}
JSON
}

wide=(COLUMNS=120 COLORTERM=truecolor)

run_case '平常時'                 "$(payload)"                       "${wide[@]}"
run_case 'コンテキスト逼迫 (92%)'  "$(payload 92)"                    "${wide[@]}"
run_case 'コンテキスト 0%'         "$(payload 0)"                     "${wide[@]}"
run_case 'コンテキスト 0.4%'       "$(payload 0.4)"                   "${wide[@]}"
run_case 'コンテキスト 100%'       "$(payload 100)"                   "${wide[@]}"
run_case '小数の四捨五入 (49.5%)'  "$(payload 49.5)"                  "${wide[@]}"
run_case '枠の逼迫 (88%)'          "$(payload 37 5040000 88 44)"      "${wide[@]}"
run_case '枯渇ペース警告'          "$(payload 37 5040000 88 44 $((now + 12600)) $((now + 120000)))" "${wide[@]}"
run_case '7d 枠が先に尽きる'       "$(payload 37 5040000 10 50 $((now + 11400)) $((now + 390000)))" "${wide[@]}"
run_case '両方の枠が先に尽きる'    "$(payload 37 5040000 95 90 $((now + 11400)) $((now + 390000)))" "${wide[@]}"
run_case '枠を使い切った'          "$(payload 37 5040000 100 100 $((now + 11400)) $((now + 390000)))" "${wide[@]}"
run_case '7d 警告 + 狭い端末 (60)' "$(payload 37 5040000 10 50 $((now + 11400)) $((now + 390000)))" COLUMNS=60 COLORTERM=truecolor
run_case 'リセット直後'            "$(payload 37 5040000 2 4 $((now + 17900)) $((now + 603000)))" "${wide[@]}"
run_case 'リセット済み'            "$(payload 37 5040000 90 90 $((now - 10)) $((now - 10)))"       "${wide[@]}"
run_case '経過 1 秒未満'           "$(payload 37 800)"                "${wide[@]}"
run_case '経過 42 秒'              "$(payload 37 42000)"              "${wide[@]}"
run_case '経過 13 分'              "$(payload 37 810000)"             "${wide[@]}"
run_case '経過 1 時間ちょうど'     "$(payload 37 3600000)"            "${wide[@]}"
run_case '経過 2.0 時間'           "$(payload 37 7200000)"            "${wide[@]}"
run_case '経過 13.9 時間'          "$(payload 37 50000000)"           "${wide[@]}"
run_case '長いプロジェクト名'      "$(payload 37 5040000 42 8 $((now + 11400)) $((now + 440000)) very-long-project-name-here)" "${wide[@]}"
run_case 'リポジトリ外'            "$(payload 37 5040000 42 8 $((now + 11400)) $((now + 440000)) elsewhere /tmp)" "${wide[@]}"
run_case '狭い端末 (70)'           "$(payload)"                       COLUMNS=70 COLORTERM=truecolor
run_case '狭い端末 (60)'           "$(payload)"                       COLUMNS=60 COLORTERM=truecolor
run_case '狭い端末 (50)'           "$(payload)"                       COLUMNS=50 COLORTERM=truecolor
run_case '8 色端末'                "$(payload)"                       COLUMNS=120
run_case 'NO_COLOR'                "$(payload)"                       COLUMNS=120 NO_COLOR=1

run_case '空の JSON'   '{}'                                            "${wide[@]}"
run_case '最小構成'    '{"model":{"display_name":"Sonnet 5"},"cwd":"/tmp"}' "${wide[@]}"
run_case '初回応答の前 (null)' '{"model":{"display_name":"Opus 5.5"},"context_window":{"context_window_size":1000000,"total_input_tokens":0,"used_percentage":null,"current_usage":null},"cwd":"/tmp"}' "${wide[@]}"
run_case '5h 枠なし'   '{"model":{"display_name":"Opus 5.5"},"cwd":"/tmp","rate_limits":{"seven_day":{"used_percentage":22,"resets_at":'$((now + 440000))'}}}' "${wide[@]}"
run_case '7d 枠なし'   '{"model":{"display_name":"Opus 5.5"},"cwd":"/tmp","rate_limits":{"five_hour":{"used_percentage":0,"resets_at":'$((now + 11400))'}}}' "${wide[@]}"
# cache_case <名前> <warm> <caching_observed> <recache_tokens_if_cold> <実トークン数>
cache_case() {
  run_case "$1" '{"model":{"display_name":"Opus 5.5"},"cwd":"/tmp","context_window":{"context_window_size":1000000,"used_percentage":37,"total_input_tokens":'$5'},"prompt_cache":{"warm":'$2',"caching_observed":'$3',"recache_tokens_if_cold":'$4'}}' "${wide[@]}"
}
cache_case 'キャッシュ有効'       true  true  148200  148200
cache_case 'キャッシュ失効'       false true  148200  148200
cache_case 'キャッシュ未使用'     false false 148200  148200
cache_case '圧縮直後 (null)'      false true  null    148200
cache_case 'トークン 1000 未満'   true  true  999     999
cache_case 'トークン 1M 以上'     true  true  1234567 1234567
run_case 'fast mode'   '{"model":{"display_name":"Opus 5"},"fast_mode":true,"effort":{"level":"low"},"cwd":"/tmp"}' "${wide[@]}"
run_case 'thinking のみ' '{"model":{"display_name":"Opus 5"},"thinking":{"enabled":true},"cwd":"/tmp"}' "${wide[@]}"
run_case '差分なし'    '{"model":{"display_name":"Opus 5"},"cost":{"total_lines_added":0,"total_lines_removed":0},"cwd":"/tmp"}' "${wide[@]}"
run_case '半端なコンテキスト長' '{"model":{"display_name":"Opus 5"},"context_window":{"context_window_size":123456,"used_percentage":10},"cwd":"/tmp"}' "${wide[@]}"

# ---- THEME=seed
solo() { printf '{"model":{"display_name":"Opus 5.5"},"cwd":"/tmp","fast_mode":%s,"effort":{"level":"xhigh"},"context_window":{"context_window_size":1000000,"used_percentage":%s,"total_input_tokens":148200},"prompt_cache":{"warm":%s,"caching_observed":true,"recache_tokens_if_cold":9},"rate_limits":{"seven_day":{"used_percentage":%s,"resets_at":%s}}}' "$@"; }
seed=("${wide[@]}" THEME=seed)
run_case 'SEED 起動'                '{"model":{"display_name":"Opus 5.5"},"cwd":"/tmp"}' "${seed[@]}"
run_case 'SEED 起動 (70)'           '{"model":{"display_name":"Opus 5.5"},"cwd":"/tmp"}' COLUMNS=70 COLORTERM=truecolor THEME=seed
run_case 'SEED 枠が 2 つ'           "$(payload)"                                   "${seed[@]}"
for used in 0 1 22 50 72 93 100; do
  run_case "SEED 残量計 (使用 $used%)" "$(solo false "$used" true "$used" $((now + 390000)))" "${seed[@]}"
  run_case "標準 枠が 1 つ ($used%)"   "$(solo false "$used" true "$used" $((now + 390000)))" "${wide[@]}"
done
run_case 'SEED 発動 (fast mode)'    "$(solo true 37 true 22 $((now + 115000)))"    "${seed[@]}"
run_case 'SEED フェイズシフトダウン' "$(solo false 37 false 22 $((now + 115000)))"  "${seed[@]}"
run_case 'SEED リセット済み'        "$(solo false 37 true 22 $((now - 10)))"       "${seed[@]}"
run_case 'SEED リセット時刻が範囲外' "$(solo false 37 true 22 $((now + 700000)))"   "${seed[@]}"
for c in 79 71 60 50; do
  run_case "SEED 狭い端末 ($c)"     "$(solo true 37 true 50 $((now + 390000)))"    COLUMNS=$c COLORTERM=truecolor THEME=seed
done
long=$(mktemp -d)
git -C "$long" init -q -b feature/a-rather-long-branch
for c in 120 100 80; do
  run_case "長いブランチ名 ($c)"     "$(solo false 37 true 50 $((now + 390000)) | sed "s|/tmp|$long|")" COLUMNS=$c COLORTERM=truecolor THEME=seed
done
run_case 'SEED 8 色端末'            "$(solo true 72 true 50 $((now + 390000)))"    COLUMNS=120 THEME=seed
run_case 'SEED 8 色 + 失効'         "$(solo true 72 false 50 $((now + 390000)))"   COLUMNS=120 THEME=seed
run_case 'SEED NO_COLOR'            "$(solo true 72 true 50 $((now + 390000)))"    COLUMNS=120 THEME=seed NO_COLOR=1
run_case '知らないテーマは標準扱い' "$(solo true 72 true 50 $((now + 390000)))"    "${wide[@]}" THEME=zeta

printf '\n%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
