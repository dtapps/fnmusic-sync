#!/usr/bin/env bash
#
# scripts/format.sh 使用的 shell 工具函数。
# 单独放一个文件，把计时逻辑与格式化实现分开。

# 日志前缀，由使用方设置（如 "[Format]"），run_step 用它拼装输出。
LOG_PREFIX="${LOG_PREFIX:-}"

# now_ms：返回当前 Unix 毫秒时间戳。
# 跨平台降级链（按可用性依次尝试）：
#   1. EPOCHREALTIME —— bash 5+ 内建，精度最高，无外部依赖
#   2. date +%s%3N  —— GNU coreutils（Linux 容器里可用）
#   3. perl         —— macOS 自带（Time::HiRes 精度到微秒）
#   4. date +%s     —— 兜底，仅秒级精度
now_ms() {
  local t clean frac d

  if [ -n "${EPOCHREALTIME:-}" ]; then
    t="$EPOCHREALTIME"
    clean="${t%%[!0-9]*}"   # 小数点前的秒
    frac="${t#"$clean"}"    # 小数部分
    frac="${frac//[^0-9]/}" # 去掉可能的小数点/逗号
    frac="${frac}000"       # 补足到至少 3 位
    printf '%s%s' "$clean" "${frac:0:3}"
    return 0
  fi

  d="$(date +%s%3N 2>/dev/null || true)"
  case "$d" in
    '' | *[!0-9]*)
      ;;
    *)
      printf '%s' "$d"
      return 0
      ;;
  esac

  if command -v perl >/dev/null 2>&1; then
    d="$(perl -MTime::HiRes=time -e 'printf "%d", time * 1000' 2>/dev/null || true)"
    case "$d" in
      '' | *[!0-9]*)
        ;;
      *)
        printf '%s' "$d"
        return 0
        ;;
    esac
  fi

  printf '%s' $(($(date +%s) * 1000))
}

# fmt_duration <毫秒>：把毫秒数格式化成人类友好的耗时。
fmt_duration() {
  local ms="$1"
  if [ "$ms" -ge 1000 ]; then
    printf '%d.%02ds' $((ms / 1000)) $(((ms % 1000) / 10))
  else
    printf '%dms' "$ms"
  fi
}

# tool_cmd <名称>：解析工具该怎么调用，结果写入全局数组 TOOL_CMD。
#
# 优先级（三段式，逐段回退）：
#   1. 当前目录是 Go 项目（存在 go.mod），且该工具已在 go.mod 的 tool 指令里声明
#      → TOOL_CMD=(go tool <名称>)，版本跟着 go.mod 走，不依赖 PATH；
#   2. PATH 中有同名命令 → TOOL_CMD=(<名称>)，即原来「装没装」的判断；
#   3. 两者都不行 → 返回 1，由调用方决定是跳过还是报错。
#
# 探测用 `go tool -n`：它只打印将要执行的命令路径、不真的运行工具
# （直接 `go tool <名称>` 会立刻开始格式化）。首次探测可能触发一次构建，
# 之后命中 go build cache，耗时在几十毫秒量级。
#
# 结果必须是数组：`go tool yamlfmt` 是两段命令，存成字符串再展开会被拆错。
#
# TOOL_CMD 是写给调用方（scripts/format.sh）读的，单看本文件会误报「未使用」。
# shellcheck disable=SC2034
tool_cmd() {
  local name="$1"
  TOOL_CMD=()
  if [ -f go.mod ] && command -v go >/dev/null 2>&1; then
    if go tool -n "$name" >/dev/null 2>&1; then
      TOOL_CMD=(go tool "$name")
      return 0
    fi
  fi
  if command -v "$name" >/dev/null 2>&1; then
    TOOL_CMD=("$name")
    return 0
  fi
  return 1
}

# run_step <标签> <函数名> [参数...]：计时执行一个函数，并打印耗时。
# 无论函数成功还是失败都会打印耗时（步骤自己把耗时并进结果行的情况除外）；
# 失败时返回函数的退出码。
#
# 耗时也可能由步骤自己并进结果行（snapshot_end 会把 STEP_REPORTED_ELAPSED 置 1），
# 那种情况这里就不再单独打计时行，避免同一个耗时出现两次；
# 跳过 / 空目标 / 失败等没有结果行的步骤仍由这里补打。
#
# 注意：函数会被放在条件上下文（if 条件）中调用，bash 此时会整体抑制函数体内的
# set -e —— 所以被调用函数必须用显式的 `|| return 1` 传播错误，不能依赖 errexit。
# 否则调用方会把「工具缺失」之类的失败静默吞掉、假装通过。
run_step() {
  local label="$1" fn="$2"
  shift 2
  local start end rc=0
  start="$(now_ms)"
  RUN_START_MS="$start"
  STEP_REPORTED_ELAPSED=0
  if "$fn" "$@"; then
    rc=0
  else
    rc=$?
  fi
  end="$(now_ms)"
  if [ "$STEP_REPORTED_ELAPSED" = "0" ]; then
    printf '%s%s 耗时 %s\n' "$LOG_PREFIX" "$label" "$(fmt_duration $((end - start)))"
  fi
  return "$rc"
}

###############################################################################
# 格式化统计：格式化前有多少个文件、格式化后实际有几个被改写
#
# 用 POSIX 的 cksum 取内容指纹（macOS / Linux 都有），只比较「校验值 + 字节数」
# 两列就能判断内容是否真的变了——不能看 mtime：JSON / JSON5 步骤是临时文件写回，
# 内容没变 mtime 也会变。
#
# 快照直接存进变量、比较时用进程替换喂给 awk：不落临时文件，省几次 fork/exec
# （在沙箱或慢盘环境里，进程启动开销比算法本身更显眼）。
# 文件列表由调用方在 begin / end 各传一次：macOS 自带 bash 3.2 没有 `local -n`，
# 传不了数组引用。
###############################################################################

SNAP_BEFORE=""
SNAP_TOTAL=0

# 与 run_step 共享：本步骤的起始毫秒，以及耗时是否已并进「格式化后」那行。
RUN_START_MS=""
STEP_REPORTED_ELAPSED=0

# snapshot_begin <文件...>：记录各文件当前的内容指纹，并记住文件总数。
# 返回 1 表示快照不可用（调用方照常格式化，只是报不出变更数），不阻断流程。
snapshot_begin() {
  SNAP_TOTAL=$#
  SNAP_BEFORE="$(cksum "$@" 2>/dev/null)" || SNAP_BEFORE=""
  [ -n "$SNAP_BEFORE" ]
}

# snapshot_discard：丢弃本次快照（格式化中途失败提前返回时调用）。
snapshot_discard() {
  SNAP_BEFORE=""
}

# snapshot_changed <文件...>：输出与快照相比内容发生变化的文件数。
# 快照不可用、或前后文件行数对不上（有文件被增删）时无输出，调用方据此只报总数。
snapshot_changed() {
  local count
  # 两次 cksum 的文件顺序一致，按行号比较前两列（校验值 + 字节数）即可。
  # shellcheck disable=SC2016
  count="$(awk 'FNR == NR { before[FNR] = $1 " " $2; total = FNR; next } { if (before[FNR] != $1 " " $2) changed++ } END { if (FNR != total) exit 1; print changed + 0 }' <(printf '%s\n' "$SNAP_BEFORE") <(cksum "$@" 2>/dev/null))" || return 1
  printf '%s' "$count"
}

# snapshot_end <步骤名> <文件...>：打印「<步骤名> 格式化后：N 个文件，M 个文件有变更，耗时 S」
# 并清空快照。变更数统计不出来时只报文件总数，不谎报 0。
# 耗时取自 run_step 记下的 RUN_START_MS，并置 STEP_REPORTED_ELAPSED=1，
# 让 run_step 不再重复打计时行（在 run_step 之外调用时没有起始时间，就不报耗时）。
snapshot_end() {
  local label="$1" changed="" total="$SNAP_TOTAL" tail=""
  shift
  if [ -n "$SNAP_BEFORE" ]; then
    changed="$(snapshot_changed "$@")" || changed=""
  fi
  snapshot_discard
  if [ -n "$RUN_START_MS" ]; then
    tail="，耗时 $(fmt_duration $(($(now_ms) - RUN_START_MS)))"
    STEP_REPORTED_ELAPSED=1
  fi
  if [ -z "$changed" ]; then
    printf '%s%s 格式化后：%s 个文件，变更统计不可用%s\n' "$LOG_PREFIX" "$label" "$total" "$tail"
    return 0
  fi
  printf '%s%s 格式化后：%s 个文件，%s 个文件有变更%s\n' "$LOG_PREFIX" "$label" "$total" "$changed" "$tail"
}
