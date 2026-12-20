#!/bin/bash
# Claude Code Enhanced Status Line
#   1行目: セッションの状態（モデル / コンテキスト / 経過時間 / effort）
#   2行目: 作業の場所と枠の残量（プロジェクト / Git / 差分 / レートリミット）
#
# 設計方針
#   - 色は「危険度」だけを表す。階層は明度（bold › 通常 › dim）で表現する
#   - バーは全て同じ文字体系。端数は 1/8 マス単位で描画する
#   - 平常時は静かに、閾値を超えたときだけ強調する
#   - 外部の状態ファイルは持たない（入力 JSON だけで完結する）
#   - 入力に無いレートリミット枠は 0% とみなさず、表示しない

input=$(cat)
[ -z "$input" ] && exit 0
command -v jq >/dev/null 2>&1 || exit 0

# ====== 設定 ======================================================
CTX_BAR_CELLS=12       # コンテキストバーのマス数
RL_BAR_CELLS=5         # レートリミットバーのマス数
CTX_WARN=90            # この % 以上でコンテキストを強調
RL_WARN=85             # この % 以上でレートリミットを強調
PROJ_MAXLEN=24         # プロジェクト名の最大表示長
USE_ICONS=1            # 0 にするとアイコンを出さない

# アイコン（Nerd Fonts）。豆腐になる場合はここを差し替えるか USE_ICONS=0 に
I_MODEL=""    # U+F544  robot
I_PROJ=""      # U+F07B  folder
I_GIT=""        # U+E0A0  powerline branch
I_TIME=""      # U+F017  clock
# ==================================================================

# ---- 入力を jq 1回だけで取り出す --------------------------------
raw=$(printf '%s' "$input" | jq -r '
  [ (.model.display_name // "?")
  , (.context_window.context_window_size // 200000 | floor)
  , (.context_window.used_percentage // 0)
  , (if (.cost.total_duration_ms // 0) >= 1000
     then (((.cost.total_duration_ms // 0) / 1000)
           | if   . >= 3600 then "\((. / 360 | round) / 10)h"
             elif . >= 60   then "\(. / 60 | floor)min"
             else                "\(. | floor)s" end)
     else "" end)
  , (.context_window.total_input_tokens // 0 | floor)
  , (if .prompt_cache.caching_observed == true and .prompt_cache.warm == false
        and (.prompt_cache.recache_tokens_if_cold // 0) > 0 then 1 else 0 end)
  , (.cost.total_lines_added // 0 | floor)
  , (.cost.total_lines_removed // 0 | floor)
  , (.effort.level // "")
  , (if .thinking.enabled then 1 else 0 end)
  , (if .fast_mode then 1 else 0 end)
  , (.workspace.repo.name // ((.workspace.project_dir // .cwd // "") | split("/") | last) // "")
  , (.cwd // .workspace.current_dir // "")
  , (.rate_limits.five_hour.used_percentage // "")
  , (.rate_limits.five_hour.resets_at // 0 | floor)
  , (.rate_limits.seven_day.used_percentage // "")
  , (.rate_limits.seven_day.resets_at // 0 | floor)
  ] | map(tostring | gsub("[\n\t\u001f]"; " ")) | join("\u001f")' 2>/dev/null)
[ -z "$raw" ] && exit 0

IFS=$'\x1f' read -r model ctx_size used_pct elapsed ctx_tokens cache_cold \
  lines_add lines_del effort thinking fast proj cwd \
  rl5_pct rl5_reset rl7_pct rl7_reset <<< "$raw"

now=$(date +%s)

# ---- 色 ----------------------------------------------------------
if [ -n "$NO_COLOR" ]; then
  R=""; B=""; L1=""; L2=""; L3=""; TRACK=""; OK=""; WARN=""; BAD=""; TRUECOLOR=0
else
  R=$'\033[0m'; B=$'\033[1m'
  case "$COLORTERM" in truecolor|24bit) TRUECOLOR=1 ;; *) TRUECOLOR=0 ;; esac
  if [ "$TRUECOLOR" = "1" ]; then
    L1=$'\033[38;2;242;242;247m'      # label      (systemGray6)
    L2=$'\033[38;2;174;174;178m'      # secondary  (systemGray)
    L3=$'\033[38;2;99;99;102m'        # tertiary   (systemGray2)
    TRACK=$'\033[38;2;58;58;60m'      # track      (systemGray5)
    OK=$'\033[38;2;48;209;88m'        # systemGreen
    WARN=$'\033[38;2;255;159;10m'     # systemOrange
    BAD=$'\033[38;2;255;69;58m'       # systemRed
  else
    L1=$'\033[97m'; L2=$'\033[37m'; L3=$'\033[90m'; TRACK=$'\033[90m'
    OK=$'\033[32m'; WARN=$'\033[33m'; BAD=$'\033[31m'
  fi
fi

# 使用率 → systemGreen → Yellow → Orange → Red。色は危険度だけを意味する
grad() {
  local p=${1:-0}
  [ -n "$NO_COLOR" ] && return
  if [ "$TRUECOLOR" = "1" ]; then
    if [ "$p" -lt 50 ]; then
      printf '\033[38;2;%d;%d;%dm' $(( 48 + 207 * p / 50 )) $(( 209 + 5 * p / 50 )) $(( 88 - 78 * p / 50 ))
    elif [ "$p" -lt 80 ]; then
      printf '\033[38;2;255;%d;10m' $(( 214 - 55 * (p - 50) / 30 ))
    else
      printf '\033[38;2;255;%d;%dm' $(( 159 - 90 * (p - 80) / 20 )) $(( 10 + 48 * (p - 80) / 20 ))
    fi
  else
    if   [ "$p" -lt 50 ]; then printf '\033[32m'
    elif [ "$p" -lt 80 ]; then printf '\033[33m'
    else                       printf '\033[31m'
    fi
  fi
}

# ---- 1マス = 1/8 精度のバー --------------------------------------
bar() {
  local pct=${1:-0} cells=${2:-10} color out="" track="" i
  local eighths=$(( pct * cells * 8 / 100 ))
  local full=$(( eighths / 8 )) rem=$(( eighths % 8 ))
  if [ "$full" -ge "$cells" ]; then full=$cells; rem=0; fi
  # わずかな使用が空バーに見えないよう、0% 超なら必ず 1/8 は点灯させる
  [ "$eighths" -eq 0 ] && [ "$pct" -gt 0 ] && rem=1
  local parts=('▏' '▎' '▍' '▌' '▋' '▊' '▉')
  for ((i = 0; i < full; i++)); do out+='█'; done
  if [ "$rem" -gt 0 ] && [ "$full" -lt "$cells" ]; then
    out+="${parts[$((rem - 1))]}"; full=$((full + 1))
  fi
  for ((i = full; i < cells; i++)); do track+='─'; done
  color=$(grad "$pct")
  printf '%s%s%s%s%s' "$color" "$out" "$TRACK" "$track" "$R"
}

# ---- 数値整形（外部プロセスを起動しない） ------------------------
fmt() {
  local n=${1:-0}
  if   [ "$n" -ge 1000000 ]; then printf '%d.%dM' $((n / 1000000)) $(( (n % 1000000) / 100000 ))
  elif [ "$n" -ge 1000 ];    then printf '%d.%dk' $((n / 1000))    $(( (n % 1000) / 100 ))
  else                            printf '%d' "$n"
  fi
}

# トークン数。桁が細かく揺れると目障りなので k 単位は整数で出す（42966 → 42k）
fmt_tokens() {
  if [ "$1" -ge 1000 ] && [ "$1" -lt 1000000 ]; then printf '%dk' $(($1 / 1000)); else fmt "$1"; fi
}

# 値と単位を分けて描く（単位は一段落とす）
unit() { printf '%s%s%s%s%s' "$2" "$1" "$L3" "$3" "$R"; }

# 秒数 → "2.5d" / "1.4h" / "12min" / "30s"（色と、数値の前に付ける記号を受け取る）
fmt_span() {
  local d=$1 c=$2 pre=$3
  if   [ "$d" -ge 86400 ]; then unit "$pre$((d / 86400)).$(( (d % 86400) * 10 / 86400 ))" "$c" "d"
  elif [ "$d" -ge 3600 ];  then unit "$pre$((d / 3600)).$(( (d % 3600) * 10 / 3600 ))" "$c" "h"
  elif [ "$d" -ge 60 ];    then unit "$pre$((d / 60))" "$c" "min"
  else                          unit "$pre$d" "$c" "s"
  fi
}

# 未来の unix 時刻 → 残り時間
fmt_until() {
  local d=$(( ${1:-0} - now ))
  if [ "$d" -le 0 ]; then printf '%snow%s' "$L3" "$R"; else fmt_span "$d" "$L2"; fi
}

# ---- 端末幅（取得できなければ 80 とみなす） ----------------------
cols=${COLUMNS:-0}
[ "${cols:-0}" -lt 20 ] 2>/dev/null && cols=$(tput cols 2>/dev/null || echo 0)
[ "${cols:-0}" -lt 20 ] 2>/dev/null && cols=80

# 狭い端末では順に情報を落としていく
show_reset=1; show_diff=1; show_effort=1
if [ "$cols" -lt 72 ]; then show_reset=0; fi
if [ "$cols" -lt 62 ]; then show_effort=0; CTX_BAR_CELLS=8; RL_BAR_CELLS=4; PROJ_MAXLEN=14; fi
if [ "$cols" -lt 52 ]; then show_diff=0;  CTX_BAR_CELLS=6; RL_BAR_CELLS=3; PROJ_MAXLEN=12; USE_ICONS=0; fi

if [ "$USE_ICONS" != "1" ]; then I_MODEL=""; I_PROJ=""; I_GIT=""; I_TIME=""; fi

# ==================================================================
# 1行目: モデル / コンテキスト / 経過時間 / effort
# ==================================================================
pct_int=$(printf '%.0f' "${used_pct:-0}" 2>/dev/null) || pct_int=0
rl5_int=$(printf '%.0f' "${rl5_pct:-0}" 2>/dev/null) || rl5_int=0
rl7_int=$(printf '%.0f' "${rl7_pct:-0}" 2>/dev/null) || rl7_int=0

# コンテキスト長のラベル（1000000 → 1M）
if   [ $((ctx_size % 1000000)) -eq 0 ]; then ctx_label="$((ctx_size / 1000000))M"
elif [ $((ctx_size % 1000))    -eq 0 ]; then ctx_label="$((ctx_size / 1000))k"
else ctx_label=$(fmt "$ctx_size")
fi

# モデル名から括弧書きを落とす（"Opus 5 (1M context)" → "Opus 5"）
model_short="${model%% (*}"

ctx_emph=""
[ "$pct_int" -ge "$CTX_WARN" ] && ctx_emph="$B"

# effort / thinking / fast
mode=""
[ -n "$effort" ] && mode="$effort"
[ "$thinking" = "1" ] && mode="${mode}+think"
[ "$fast" = "1" ] && mode="${mode:+$mode }fast"

line1=""
[ -n "$I_MODEL" ] && line1+="${L2}${I_MODEL}${R} "
line1+="${B}${L1}${model_short}${R} ${L3}${ctx_label}${R}"
line1+="  $(bar "$pct_int" "$CTX_BAR_CELLS") ${ctx_emph}$(grad "$pct_int")${pct_int}${L3}%${R}"
# 使用率の分母は自動圧縮が走る位置で、コンテキスト長とは限らない。実数を添えて誤読を防ぐ。
# キャッシュが失効していると次の 1 回でこの量をまるごと書き直すので、そのときだけ警告色にする
if [ "$ctx_tokens" -gt 0 ]; then
  if [ "$cache_cold" = "1" ]; then
    line1+=" ${WARN}$(fmt_tokens "$ctx_tokens") cold${R}"
  else
    line1+=" ${L3}$(fmt_tokens "$ctx_tokens")${R}"
  fi
fi
if [ -n "$elapsed" ]; then
  line1+="  "
  [ -n "$I_TIME" ] && line1+="${L3}${I_TIME}${R} "
  # 数値と単位を分ける（"1.4h" → 1.4 は副要素、h は三次要素）
  line1+="${L2}${elapsed%%[a-z]*}${L3}${elapsed##*[0-9]}${R}"
fi
[ -n "$mode" ] && [ "$show_effort" = "1" ] && line1+="  ${L3}${mode}${R}"

printf '%s\n' "$line1"

# ==================================================================
# 2行目: プロジェクト / Git / 差分 / レートリミット
# ==================================================================
git_part=""
if [ -n "$cwd" ] && git -C "$cwd" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  branch=$(git -C "$cwd" branch --show-current 2>/dev/null)
  [ -z "$branch" ] && branch=$(git -C "$cwd" rev-parse --short HEAD 2>/dev/null)
  if [ -n "$(git -C "$cwd" --no-optional-locks status --porcelain 2>/dev/null | head -1)" ]; then
    git_part=" ${WARN}${I_GIT:+$I_GIT }${branch}*${R}"
  else
    git_part=" ${OK}${I_GIT:+$I_GIT }${branch}${R}"
  fi
fi

# これまでの平均ペースで使い続けたとき、枠が尽きるまでの秒数を返す。
#
#   resets_at からウィンドウ内で何秒経過したかが逆算できるので、
#   「リセットより先に枠が尽きるか、尽きるならいつか」を状態ファイルなしで求められる。
#   リセットまで持つとき、判定できないときは -1、すでに使い切っていれば 0 を返す。
exhaust_of() {
  local pct=$1 reset=$2 win=$3 left elapsed
  if [ "${reset:-0}" -le 0 ]; then echo -1; return; fi
  left=$(( reset - now ))
  [ "$left" -lt 0 ] && left=0
  elapsed=$(( win - left ))
  # 経過が浅いうちは推定が荒れるので判定しない（ウィンドウ外なら負になり、ここで弾かれる）
  if [ $(( elapsed * 10 )) -lt "$win" ]; then echo -1; return; fi
  # 使用率が経過率以下なら、リセットまで持つ
  if [ $(( pct * win )) -le $(( elapsed * 100 )) ]; then echo -1; return; fi
  if [ "$pct" -ge 100 ]; then echo 0; return; fi
  echo $(( (100 - pct) * elapsed / pct ))
}

rl5_left=$(exhaust_of "$rl5_int" "$rl5_reset" 18000)
rl7_left=$(exhaust_of "$rl7_int" "$rl7_reset" 604800)

# 枯渇ペースの警告が出るときは、そちらに視線を集めるため差分表示を譲る。
# 両方の枠で警告が出る最悪ケースはプロジェクト名も詰めて 80 桁に収める。
warns=0
[ "$rl5_left" -ge 0 ] && warns=$((warns + 1))
[ "$rl7_left" -ge 0 ] && warns=$((warns + 1))
[ "$warns" -ge 1 ] && show_diff=0
[ "$warns" -ge 2 ] && PROJ_MAXLEN=12

[ ${#proj} -gt "$PROJ_MAXLEN" ] && proj="${proj:0:$((PROJ_MAXLEN - 1))}…"

diff_part=""
if [ "$show_diff" = "1" ] && { [ "${lines_add:-0}" -gt 0 ] || [ "${lines_del:-0}" -gt 0 ]; }; then
  diff_part="  ${OK}+${lines_add}${L3}/${BAD}-${lines_del}${R}"
fi

# レートリミット枠（コンテキストと同じバー言語で描く）
rl_part() {
  local label=$1 pct=$2 reset=$3 left=$4 emph=""
  [ "$pct" -ge "$RL_WARN" ] && emph="$B"
  printf '%s%s%s %s %s%s%d%s%%%s' "$L3" "$label" "$R" "$(bar "$pct" "$RL_BAR_CELLS")" \
    "$emph" "$(grad "$pct")" "$pct" "$L3" "$R"
  if [ "$show_reset" = "1" ] || [ "$pct" -ge "$RL_WARN" ]; then
    [ "${reset:-0}" -gt 0 ] && printf ' %s' "$(fmt_until "$reset")"
  fi
  # 使い切ったあとはリセットまでの時間だけが意味を持つので、0 のときは出さない
  [ "$left" -gt 0 ] && printf ' %s' "$(fmt_span "$left" "$BAD" "!")"
}

line2=""
[ -n "$I_PROJ" ] && [ -n "$proj" ] && line2+="${L3}${I_PROJ}${R} "
line2+="${L1}${proj}${R}${git_part}${diff_part}"
# 枠は個別に欠けうる（初回応答の前、リセット直後、5 時間枠の無い Ultra プランなど）。
# 0% と出すと「まるごと空いている」と誤読するので、無い枠は表示しない
rl_sep="   "
if [ -n "$rl5_pct" ]; then
  line2+="${rl_sep}$(rl_part 5h "$rl5_int" "$rl5_reset" "$rl5_left")"; rl_sep="  "
fi
[ -n "$rl7_pct" ] && line2+="${rl_sep}$(rl_part 7d "$rl7_int" "$rl7_reset" "$rl7_left")"
printf '%s\n' "$line2"
