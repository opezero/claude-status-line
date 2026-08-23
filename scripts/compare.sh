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
  "context_window": {"context_window_size": 1000000, "used_percentage": $ctx_pct},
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
run_case '200k 超過'   '{"model":{"display_name":"Opus 5 (1M context)"},"context_window":{"context_window_size":1000000,"used_percentage":24,"exceeds_200k_tokens":true},"cwd":"/tmp"}' "${wide[@]}"
run_case '200k 超過 (トップレベル)' '{"model":{"display_name":"Opus 5"},"context_window":{"used_percentage":24,"exceeds_200k_tokens":false},"exceeds_200k_tokens":true,"cwd":"/tmp"}' "${wide[@]}"
run_case 'fast mode'   '{"model":{"display_name":"Opus 5"},"fast_mode":true,"effort":{"level":"low"},"cwd":"/tmp"}' "${wide[@]}"
run_case 'thinking のみ' '{"model":{"display_name":"Opus 5"},"thinking":{"enabled":true},"cwd":"/tmp"}' "${wide[@]}"
run_case '差分なし'    '{"model":{"display_name":"Opus 5"},"cost":{"total_lines_added":0,"total_lines_removed":0},"cwd":"/tmp"}' "${wide[@]}"
run_case '半端なコンテキスト長' '{"model":{"display_name":"Opus 5"},"context_window":{"context_window_size":123456,"used_percentage":10},"cwd":"/tmp"}' "${wide[@]}"

printf '\n%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
