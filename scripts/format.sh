#!/usr/bin/env bash
#
# 配置与文档类格式化入口：YAML / JSON / SQL / Shell / Markdown / Dockerfile。
#
# 不含 Go / 前端：gofmt、pnpm format 属于必需工具链，缺失应直接失败，
# 由 Makefile 的 format-backend / format-frontend 负责；全量格式化用 `make format`。
#
# 为什么要独立成脚本，而不是写在 Makefile 里：
#   Make 的每个 recipe 行都是独立的 shell，`|| { ...; exit 0; }` 里的 exit 0
#   只结束当前那一行的 shell，make 仍会继续执行后续 recipe 行。于是「工具未安装」
#   的提示打完之后照样往下调用工具，报 "not found" 并让 make 以非 0 退出。
#   放进单个 shell 脚本后，if/else 的分支天然正确：缺失即跳过，不再误报失败。
#
# 用法：
#   scripts/format.sh              # 上述 7 类（不含 Go / 前端）
#   scripts/format.sh yaml         # 仅 YAML
#   scripts/format.sh json         # 仅严格 JSON
#   scripts/format.sh json5        # 仅 JSON5（含注释、无引号 key、尾逗号）
#   scripts/format.sh sql          # 仅 SQL
#   scripts/format.sh shell        # 仅 Shell 脚本
#   scripts/format.sh markdown     # 仅 Markdown
#   scripts/format.sh docker       # 仅 Dockerfile
#   scripts/format.sh tools        # 把上面用到的工具写进 go.mod（go get -tool）
#   scripts/format.sh install      # 用 go install 把上面用到的工具装到 GOPATH/bin
#
# 移植到其它项目：
#   复制本脚本与 scripts/lib.sh，再在项目根写一个 .formatrc（参数 / 目标 / 排除等
#   项目相关信息）。工具命令与安装提示等通用值留在脚本里；没有 .formatrc 时脚本
#   直接退出，不做任何格式化。
#
# 环境变量：
#   FORMAT_STRICT=1   工具缺失时以非 0 退出（CI 想强制要求时用）
#
# 工具解析（三段式，见 lib.sh 的 tool_cmd）：
#   1. Go 项目（存在 go.mod）且工具已在 tool 指令里声明 → 用 `go tool <名称>`；
#   2. 否则用 PATH 里的同名命令；
#   3. 两者都没有 → 打印安装提示并跳过（FORMAT_STRICT=1 时失败）。

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# shellcheck source=scripts/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

###############################################################################
# 默认配置区（兜底值，与具体项目无关）
#
# 各项目实际使用的值写在仓库根的 .formatrc，脚本稍后 source 它：
# 那里与这里一一对应，出现过的项覆盖这里，没出现的项沿用这里的值。
# 所以 .formatrc 既可以只写关心的几项，也可以把整段照抄改值。
#
# - *_CMD / *_INSTALL：工具命令名、缺失时的安装提示（提示只打印，不会执行）
# - *_CONF / *_ARGS / *_GLOB：工具配置文件、参数、文件名匹配（供 find -name 使用）
# - *_TARGETS / *_DIRS / *_EXCLUDES：目标与排除
#   （*_EXCLUDES 是 [[ ]] 的 glob，写文件排除单个文件、写 "./dir/*" 排除整片，
#   不是具体路径，不做存在性检查）
#
# 数组统一用 ${arr[@]+"${arr[@]}"} 展开：macOS 自带 bash 3.2 在 set -u 下
# 展开空数组会报 unbound variable，这样写才能兼容且允许把数组留空。
###############################################################################

LOG_PREFIX="[Format] "

# 工具命令 / 安装提示
YAMLFMT_CMD="yamlfmt"
YAMLFMT_INSTALL="go install github.com/google/yamlfmt/cmd/yamlfmt@latest"
JSONFMT_CMD="gojq"
JSONFMT_INSTALL="go install github.com/itchyny/gojq/cmd/gojq@latest"
JSON5FMT_CMD="jsonfmt"
JSON5FMT_INSTALL="go install github.com/mitranim/jsonfmt/jsonfmt@latest"
SQLFMT_CMD="sql-formatter"
SQLFMT_INSTALL="go install github.com/wasilibs/go-sql-formatter/v15/cmd/sql-formatter@latest"
MARKDOWNFMT_CMD="markdownfmt"
MARKDOWNFMT_INSTALL="go install github.com/Kunde21/markdownfmt/v3/cmd/markdownfmt@latest"
SHFMT_CMD="shfmt"
SHFMT_INSTALL="go install mvdan.cc/sh/v3/cmd/shfmt@latest"
DOCKERFMT_CMD="dockerfmt"
DOCKERFMT_INSTALL="go install github.com/reteps/dockerfmt@latest"

# 格式化工具的包路径（scripts/format.sh 的 tools / install 用），
# 与上面的安装提示一一对应：
# - tools：写进 go.mod 之后由 tool 指令管理版本，调用方式为 `go tool <名称>`；
# - install：直接 `go install <pkg>@latest` 装到 GOPATH/bin，不写 go.mod。
TOOL_PACKAGES=(
  github.com/google/yamlfmt/cmd/yamlfmt
  github.com/itchyny/gojq/cmd/gojq
  github.com/mitranim/jsonfmt/jsonfmt
  github.com/wasilibs/go-sql-formatter/v15/cmd/sql-formatter
  github.com/Kunde21/markdownfmt/v3/cmd/markdownfmt
  mvdan.cc/sh/v3/cmd/shfmt
  github.com/reteps/dockerfmt
)

# YAML：配置文件（留空或文件不存在则用工具默认配置）、额外参数
YAMLFMT_CONF=".yamlfmt"
YAMLFMT_ARGS=()

# JSON：严格 JSON，参数（gojq 过滤器）、文件名匹配
# 目标写目录会递归扫描 JSON_GLOB（*.json），写文件则按显式路径直接格式化、
# 不看后缀（适合 fpkg 这类无后缀 JSON）；两种来源都会先过 JSON_EXCLUDES。
# 带注释 / 无引号 key / 尾逗号的 JSON5 不在这里，走下面的 JSON5 步骤。
JSONFMT_ARGS=(.)
JSON_GLOB="*.json"

# JSON5：用 jsonfmt（Go 工具）处理 gojq 无法解析的 JSON5。
# - 它保留注释、无引号 key、尾逗号；-t 表示多行时保留尾逗号；
# - 只收显式文件路径，不做目录扫描。
JSON5FMT_ARGS=(-t)

# SQL：参数（-l 指定方言）、文件名匹配
SQLFMT_ARGS=(--fix -l sqlite)
SQL_GLOB="*.sql"

# Markdown：参数、文件名匹配、默认排除（整仓按 MARKDOWN_GLOB 扫描）
# 默认排除版本库目录；.formatrc 若覆盖 MARKDOWN_EXCLUDES，记得把这一项带上。
MARKDOWNFMT_ARGS=(-w)
MARKDOWN_GLOB="*.md"
MARKDOWN_EXCLUDES=(
  './.git/*'
)

# Shell：shfmt 参数、文件名匹配
# shfmt 收到目录时会自己递归“检测 shell 文件”（不是按后缀），可能扫到
# node_modules/.bin 等外部脚本；这里统一自己收集文件再交给 shfmt：
# - 目录：递归扫描 SHELL_GLOB（*.sh），受 SHELL_EXCLUDES 约束；
# - 文件：按显式路径直接格式化，不看后缀（fpkg/cmd 下都是无后缀脚本）；
# - SHELL_EXCLUDES 同时作用于目录扫描和显式文件。
SHFMT_ARGS=(-w -i 2 -ci -bn -s -ln bash)
SHELL_GLOB="*.sh"

# Dockerfile：文件名匹配、dockerfmt 参数
DOCKER_GLOB="Dockerfile*"
DOCKERFMT_ARGS=(-w)

# 目标 / 排除：项目相关，默认全空，由下面的 .formatrc 覆盖。
# *_EXCLUDES 是排除模式（[[ ]] 的 glob，对收集到的文件路径匹配）：
# 写文件可排除单个文件（"./README.md"），写目录内容可排除整片
# （"./node_modules/*"）。不是具体路径，不做存在性检查，7 个步骤都支持。
YAML_TARGETS=()
YAML_EXCLUDES=()
JSON_TARGETS=()
JSON_EXCLUDES=()
JSON5_TARGETS=()
JSON5_EXCLUDES=()
SQL_TARGETS=()
SQL_EXCLUDES=()
SHELL_TARGETS=()
SHELL_EXCLUDES=()
DOCKER_DIRS=()
DOCKER_EXCLUDES=()

###############################################################################
# 项目配置：仓库根的 .formatrc（bash 赋值语法，必需）
#
# - 与上面的默认配置区一一对应；写了的项覆盖默认值，没写的沿用默认值。
# - 数组是整体覆盖，不是追加。
# - 路径与模式都相对仓库根目录，不存在的目标会自动跳过。
# - FORMAT_CONFIG=/path/to/other-rc 可指定别的配置文件（CI 里共享一份配置时用）。
# - 找不到配置文件就直接退出，不做任何格式化（-h/--help 例外，只打印用法）。
###############################################################################

FORMAT_CONFIG="${FORMAT_CONFIG:-$ROOT_DIR/.formatrc}"

# 帮助信息不依赖配置，配置文件缺失时也能看。
case "${1:-}" in
  -h | --help)
    printf '用法: %s [yaml|json|json5|sql|shell|markdown|docker|tools|all]\n' "$0"
    printf '配置: %s（可用 FORMAT_CONFIG 指定）\n' "$FORMAT_CONFIG"
    printf 'tools: 把格式化工具写进 go.mod（go get -tool），不需要配置文件\n'
    exit 0
    ;;
esac

# tools 模式只改 go.mod，不读 .formatrc，所以不要求配置文件存在。
NEED_CONFIG=1
if [ "${1:-}" = "tools" ]; then
  NEED_CONFIG=0
fi

if [ "$NEED_CONFIG" = "1" ] && [ ! -f "$FORMAT_CONFIG" ]; then
  printf '❌ 未找到配置文件: %s\n' "$FORMAT_CONFIG" >&2
  printf '   本脚本必须先有项目配置才能运行：照仓库里 .formatrc 的样子建一份，\n' >&2
  printf '   或用 FORMAT_CONFIG=<路径> 指定已有配置。\n' >&2
  exit 2
fi

# 配置文件只做变量赋值、不应产生输出；变量都已在上方定义，set -u 下也安全。
# 配置写错时 bash 会打印出错位置并直接中止脚本（不用额外做语法预检：
# macOS 自带的 bash 3.2 对「括号未闭合」这类 EOF 错误，`bash -n` 会误返回 0）。
if [ "$NEED_CONFIG" = "1" ]; then
  # shellcheck source=/dev/null
  source "$FORMAT_CONFIG"
fi

###############################################################################

STRICT="${FORMAT_STRICT:-0}"

log() {
  printf '%s%s\n' "$LOG_PREFIX" "$*"
}

# skip <工具名> <安装方法> <描述>
# 工具缺失时的处理：默认打印提示后跳过（退出码 0）；FORMAT_STRICT=1 时直接失败。
#
# 注意：本脚本不会自动安装任何工具，第二个参数只是「安装方法」的文字说明，
# 仅供打印，不会被执行。
skip() {
  local tool="$1" install="$2" desc="$3"
  if [ "$STRICT" = "1" ]; then
    printf '%s❌ %s 未安装（FORMAT_STRICT=1，无法跳过）\n' "$LOG_PREFIX" "$tool" >&2
    printf '   本脚本不会自动安装工具，请自行安装后再重试。\n' >&2
    printf '   安装方式: %s\n' "$install" >&2
    return 1
  fi
  printf '%s⚠️  %s 未安装，跳过 %s 格式化。\n' "$LOG_PREFIX" "$tool" "$desc"
  printf '   本脚本不会自动安装工具，如需格式化请自行安装。\n'
  printf '   安装方式: %s\n' "$install"
  case "$install" in
    go\ install\ *)
      printf '   或声明进 go.mod 后由 go tool 运行: go get -tool %s\n' "${install#go install }"
      ;;
  esac
  return 0
}

# targets_exist <标签> <路径...>：过滤掉不存在的目标，存在的写入 FILTERED。
# 配置为空或全部目标不存在时返回 1，调用方据此跳过，不调用工具。
FILTERED=()
targets_exist() {
  local label="$1" p count=0
  shift
  FILTERED=()
  for p in "$@"; do
    if [ -e "$p" ]; then
      FILTERED+=("$p")
      count=$((count + 1))
    else
      log "跳过不存在的 $label 目标: $p"
    fi
  done
  if [ "$count" -eq 0 ]; then
    log "没有可格式化的 $label 目标，跳过。"
    return 1
  fi
  return 0
}

# is_excluded <路径> [排除模式...]：路径是否命中 *_EXCLUDES 里的模式。
#
# 匹配用 [[ ]] 的 glob（不是 case），所以既能排除单个文件（"./README.md"），
# 也能排除整个目录下的内容（"./node_modules/*"）。模式形如 "./x/y" 或 "x/y" 都能用：
# find 输出带 "./" 前缀，而 *_TARGETS 里的路径通常不带，判断时两种形式都比一遍。
# 没有配置排除项时恒返回 1（不排除），调用方无需额外判断。
is_excluded() {
  local path="$1" pat norm
  shift
  case "$path" in
    ./*) norm="$path" ;;
    *) norm="./$path" ;;
  esac
  for pat in "$@"; do
    # 右侧必须保持未加引号才按 glob 匹配（加了引号就变成字面量比较）。
    # shellcheck disable=SC2053
    if [[ $path == $pat || $norm == $pat ]]; then
      return 0
    fi
  done
  return 1
}

fmt_yaml() {
  targets_exist "YAML" ${YAML_TARGETS[@]+"${YAML_TARGETS[@]}"} || return 0
  if ! tool_cmd "$YAMLFMT_CMD"; then
    skip "$YAMLFMT_CMD" "$YAMLFMT_INSTALL" "YAML" || return 1
    return 0
  fi

  local -a yaml_args=()
  if [ -n "$YAMLFMT_CONF" ]; then
    if [ -f "$YAMLFMT_CONF" ]; then
      yaml_args=(-conf "$YAMLFMT_CONF")
    else
      log "未找到 ${YAMLFMT_CONF}，按 ${YAMLFMT_CMD} 默认配置格式化。"
    fi
  fi

  local dir f
  # 自己收集 YAML 文件再交给 yamlfmt：yamlfmt 自带的 -exclude 只按目录名匹配，
  # 与其它步骤统一用 *_EXCLUDES 排除的口径对不上。
  # 目录递归收集，单文件目标直接取用，两者都会先过一遍排除规则。
  local -a yaml_files=()
  for dir in ${FILTERED[@]+"${FILTERED[@]}"}; do
    if [ -d "$dir" ]; then
      while IFS= read -r -d '' f; do
        if is_excluded "$f" ${YAML_EXCLUDES[@]+"${YAML_EXCLUDES[@]}"}; then
          continue
        fi
        yaml_files+=("$f")
      done < <(find "$dir" -type f \( -name '*.yml' -o -name '*.yaml' \) -print0)
    elif [ -f "$dir" ]; then
      if is_excluded "$dir" ${YAML_EXCLUDES[@]+"${YAML_EXCLUDES[@]}"}; then
        log "跳过被排除的 YAML 目标: $dir"
      else
        yaml_files+=("$dir")
      fi
    fi
  done

  if [ "${#yaml_files[@]}" -eq 0 ]; then
    log "没有可格式化的 YAML 文件，跳过。"
    return 0
  fi

  log "YAML 格式化前：${TOOL_CMD[*]}，${#yaml_files[@]} 个文件"
  snapshot_begin "${yaml_files[@]}" || true
  "${TOOL_CMD[@]}" ${yaml_args[@]+"${yaml_args[@]}"} ${YAMLFMT_ARGS[@]+"${YAMLFMT_ARGS[@]}"} "${yaml_files[@]}" || {
    printf '❌ %s 格式化失败\n' "$YAMLFMT_CMD" >&2
    snapshot_discard
    return 1
  }
  snapshot_end "YAML" "${yaml_files[@]}"
}

fmt_markdown() {
  if ! tool_cmd "$MARKDOWNFMT_CMD"; then
    skip "$MARKDOWNFMT_CMD" "$MARKDOWNFMT_INSTALL" "Markdown" || return 1
    return 0
  fi

  local f
  # 先按排除规则收集成列表，再一次格式化：这样才能在跑完后报出「变更了几个」。
  local -a md_files=()
  while IFS= read -r -d '' f; do
    if is_excluded "$f" ${MARKDOWN_EXCLUDES[@]+"${MARKDOWN_EXCLUDES[@]}"}; then
      continue
    fi
    md_files+=("$f")
  done < <(find . -type f -name "$MARKDOWN_GLOB" -print0)

  if [ "${#md_files[@]}" -eq 0 ]; then
    log "没有可格式化的 Markdown 文件，跳过。"
    return 0
  fi

  log "Markdown 格式化前：${TOOL_CMD[*]}，${#md_files[@]} 个文件"
  snapshot_begin "${md_files[@]}" || true
  for f in "${md_files[@]}"; do
    "${TOOL_CMD[@]}" ${MARKDOWNFMT_ARGS[@]+"${MARKDOWNFMT_ARGS[@]}"} "$f" || {
      printf '❌ %s 格式化失败: %s\n' "$MARKDOWNFMT_CMD" "$f" >&2
      snapshot_discard
      return 1
    }
  done
  snapshot_end "Markdown" "${md_files[@]}"
}

fmt_shell() {
  targets_exist "Shell" ${SHELL_TARGETS[@]+"${SHELL_TARGETS[@]}"} || return 0
  if ! tool_cmd "$SHFMT_CMD"; then
    skip "$SHFMT_CMD" "$SHFMT_INSTALL" "Shell" || return 1
    return 0
  fi

  local f p
  # 不把目录直接交给 shfmt：它自带的 detect 会按可执行位/shebang 递归识别，
  # 容易扫进 node_modules/.bin；这里按 SHELL_GLOB + SHELL_EXCLUDES 自己收集。
  local -a shell_files=()
  for p in ${FILTERED[@]+"${FILTERED[@]}"}; do
    if [ -d "$p" ]; then
      while IFS= read -r -d '' f; do
        if is_excluded "$f" ${SHELL_EXCLUDES[@]+"${SHELL_EXCLUDES[@]}"}; then
          continue
        fi
        shell_files+=("$f")
      done < <(find "$p" -type f -name "$SHELL_GLOB" -print0)
    elif [ -f "$p" ]; then
      if is_excluded "$p" ${SHELL_EXCLUDES[@]+"${SHELL_EXCLUDES[@]}"}; then
        log "跳过被排除的 Shell 目标: $p"
      else
        shell_files+=("$p")
      fi
    else
      log "跳过非目录/非文件的 Shell 目标: $p"
    fi
  done

  if [ "${#shell_files[@]}" -eq 0 ]; then
    log "没有可格式化的 Shell 文件，跳过。"
    return 0
  fi

  log "Shell 格式化前：${TOOL_CMD[*]}，${#shell_files[@]} 个文件"
  snapshot_begin "${shell_files[@]}" || true
  "${TOOL_CMD[@]}" ${SHFMT_ARGS[@]+"${SHFMT_ARGS[@]}"} ${shell_files[@]+"${shell_files[@]}"} || {
    printf '❌ %s 格式化失败\n' "$SHFMT_CMD" >&2
    snapshot_discard
    return 1
  }
  snapshot_end "Shell" "${shell_files[@]}"
}

fmt_docker() {
  targets_exist "Dockerfile" ${DOCKER_DIRS[@]+"${DOCKER_DIRS[@]}"} || return 0
  if ! tool_cmd "$DOCKERFMT_CMD"; then
    skip "$DOCKERFMT_CMD" "$DOCKERFMT_INSTALL" "Dockerfile" || return 1
    return 0
  fi

  local dir f
  # 先收集成列表再一次性交给 dockerfmt：这样调用前就能按 DOCKER_EXCLUDES 过滤。
  local -a docker_files=()
  for dir in ${FILTERED[@]+"${FILTERED[@]}"}; do
    if [ -d "$dir" ]; then
      while IFS= read -r -d '' f; do
        if is_excluded "$f" ${DOCKER_EXCLUDES[@]+"${DOCKER_EXCLUDES[@]}"}; then
          continue
        fi
        docker_files+=("$f")
      done < <(find "$dir" -type f -name "$DOCKER_GLOB" -print0)
    elif [ -f "$dir" ]; then
      if is_excluded "$dir" ${DOCKER_EXCLUDES[@]+"${DOCKER_EXCLUDES[@]}"}; then
        log "跳过被排除的 Dockerfile 目标: $dir"
      else
        docker_files+=("$dir")
      fi
    else
      log "跳过非目录/非文件的 Dockerfile 目标: $dir"
    fi
  done

  if [ "${#docker_files[@]}" -eq 0 ]; then
    log "没有可格式化的 Dockerfile，跳过。"
    return 0
  fi

  log "Dockerfile 格式化前：${TOOL_CMD[*]}，${#docker_files[@]} 个文件"
  snapshot_begin "${docker_files[@]}" || true
  "${TOOL_CMD[@]}" ${DOCKERFMT_ARGS[@]+"${DOCKERFMT_ARGS[@]}"} "${docker_files[@]}" || {
    printf '❌ %s 格式化失败\n' "$DOCKERFMT_CMD" >&2
    snapshot_discard
    return 1
  }
  snapshot_end "Dockerfile" "${docker_files[@]}"
}

fmt_json() {
  targets_exist "JSON" ${JSON_TARGETS[@]+"${JSON_TARGETS[@]}"} || return 0
  if ! tool_cmd "$JSONFMT_CMD"; then
    skip "$JSONFMT_CMD" "$JSONFMT_INSTALL" "JSON" || return 1
    return 0
  fi

  local f p tmp
  # 目录只扫 JSON_GLOB；显式文件直接加入，不看后缀（fpkg 的配置就是无后缀 JSON）。
  # 两种来源都会先过 JSON_EXCLUDES，所以排除项对显式文件同样生效。
  local -a json_files=()
  for p in ${FILTERED[@]+"${FILTERED[@]}"}; do
    if [ -d "$p" ]; then
      while IFS= read -r -d '' f; do
        if is_excluded "$f" ${JSON_EXCLUDES[@]+"${JSON_EXCLUDES[@]}"}; then
          continue
        fi
        json_files+=("$f")
      done < <(find "$p" -type f -name "$JSON_GLOB" -print0)
    elif [ -f "$p" ]; then
      if is_excluded "$p" ${JSON_EXCLUDES[@]+"${JSON_EXCLUDES[@]}"}; then
        log "跳过被排除的 JSON 目标: $p"
      else
        json_files+=("$p")
      fi
    else
      log "跳过非目录/非文件的 JSON 目标: $p"
    fi
  done

  # gojq 不认 JSON5 / JSONC，先剔出去：既不把解析不了的文件交给 gojq，
  # 也让「格式化前 N 个文件」只统计真正参与格式化的文件。
  local -a json_todo=()
  for f in ${json_files[@]+"${json_files[@]}"}; do
    case "$f" in
      *.json5 | *.jsonc)
        log "跳过 JSON5/JSONC 文件（gojq 不支持，请用 JSON5 步骤）: $f"
        ;;
      *)
        json_todo+=("$f")
        ;;
    esac
  done

  if [ "${#json_todo[@]}" -eq 0 ]; then
    log "没有可格式化的 JSON 文件，跳过。"
    return 0
  fi

  log "JSON 格式化前：${TOOL_CMD[*]}，${#json_todo[@]} 个文件"
  snapshot_begin "${json_todo[@]}" || true
  for f in "${json_todo[@]}"; do
    tmp="$(mktemp "${f}.XXXXXX")" || {
      snapshot_discard
      return 1
    }
    if ! "${TOOL_CMD[@]}" ${JSONFMT_ARGS[@]+"${JSONFMT_ARGS[@]}"} "$f" >"$tmp"; then
      printf '❌ %s 格式化失败: %s\n' "$JSONFMT_CMD" "$f" >&2
      rm -f "$tmp"
      snapshot_discard
      return 1
    fi
    # mktemp 生成的文件是 600，写回而非 mv，避免改变原文件权限。
    if ! cat "$tmp" >"$f"; then
      printf '❌ 写回失败: %s（临时文件保留在 %s）\n' "$f" "$tmp" >&2
      snapshot_discard
      return 1
    fi
    rm -f "$tmp"
  done
  snapshot_end "JSON" "${json_todo[@]}"
}

fmt_json5() {
  targets_exist "JSON5" ${JSON5_TARGETS[@]+"${JSON5_TARGETS[@]}"} || return 0
  if ! tool_cmd "$JSON5FMT_CMD"; then
    skip "$JSON5FMT_CMD" "$JSON5FMT_INSTALL" "JSON5" || return 1
    return 0
  fi

  local f tmp
  # 先过滤出真正要格式化的文件（非文件、被排除的都不算），再统一处理，
  # 这样「格式化前 N 个文件」不会把跳过的目标算进去。
  local -a json5_files=()
  for f in ${FILTERED[@]+"${FILTERED[@]}"}; do
    if [ ! -f "$f" ]; then
      log "跳过非文件的 JSON5 目标: $f"
      continue
    fi
    if is_excluded "$f" ${JSON5_EXCLUDES[@]+"${JSON5_EXCLUDES[@]}"}; then
      log "跳过被排除的 JSON5 目标: $f"
      continue
    fi
    json5_files+=("$f")
  done

  if [ "${#json5_files[@]}" -eq 0 ]; then
    log "没有可格式化的 JSON5 文件，跳过。"
    return 0
  fi

  log "JSON5 格式化前：${TOOL_CMD[*]}，${#json5_files[@]} 个文件"
  snapshot_begin "${json5_files[@]}" || true
  for f in "${json5_files[@]}"; do
    # jsonfmt 从 stdin 读、往 stdout 写；沿用 JSON 步骤的临时文件写回方式保权限。
    tmp="$(mktemp "${f}.XXXXXX")" || {
      snapshot_discard
      return 1
    }
    if ! "${TOOL_CMD[@]}" ${JSON5FMT_ARGS[@]+"${JSON5FMT_ARGS[@]}"} <"$f" >"$tmp"; then
      printf '❌ %s 格式化失败: %s\n' "$JSON5FMT_CMD" "$f" >&2
      rm -f "$tmp"
      snapshot_discard
      return 1
    fi
    if ! cat "$tmp" >"$f"; then
      printf '❌ 写回失败: %s（临时文件保留在 %s）\n' "$f" "$tmp" >&2
      snapshot_discard
      return 1
    fi
    rm -f "$tmp"
  done
  snapshot_end "JSON5" "${json5_files[@]}"
}

fmt_sql() {
  targets_exist "SQL" ${SQL_TARGETS[@]+"${SQL_TARGETS[@]}"} || return 0
  if ! tool_cmd "${SQLFMT_CMD}"; then
    skip "${SQLFMT_CMD}" "${SQLFMT_INSTALL}" "SQL" || return 1
    return 0
  fi

  local dir f
  # 目录递归收集，显式文件直接取用，两者都会先过 SQL_EXCLUDES。
  local -a sql_files=()
  for dir in ${FILTERED[@]+"${FILTERED[@]}"}; do
    if [ -d "$dir" ]; then
      while IFS= read -r -d '' f; do
        if is_excluded "$f" ${SQL_EXCLUDES[@]+"${SQL_EXCLUDES[@]}"}; then
          continue
        fi
        sql_files+=("$f")
      done < <(find "$dir" -type f -name "${SQL_GLOB}" -print0)
    elif [ -f "$dir" ]; then
      if is_excluded "$dir" ${SQL_EXCLUDES[@]+"${SQL_EXCLUDES[@]}"}; then
        log "跳过被排除的 SQL 目标: $dir"
      else
        sql_files+=("$dir")
      fi
    else
      log "跳过非目录/非文件的 SQL 目标: $dir"
    fi
  done

  if [ "${#sql_files[@]}" -eq 0 ]; then
    log "没有可格式化的 SQL 文件，跳过。"
    return 0
  fi

  log "SQL 格式化前：${TOOL_CMD[*]}，${#sql_files[@]} 个文件"
  snapshot_begin "${sql_files[@]}" || true
  for f in "${sql_files[@]}"; do
    "${TOOL_CMD[@]}" ${SQLFMT_ARGS[@]+"${SQLFMT_ARGS[@]}"} "$f" || {
      printf '❌ %s 格式化失败: %s\n' "${SQLFMT_CMD}" "$f" >&2
      snapshot_discard
      return 1
    }
  done
  snapshot_end "SQL" "${sql_files[@]}"
}

# install_tools：把格式化工具写进 go.mod 的 tool 指令（go get -tool）。
#
# 只改 go.mod / go.sum，不做格式化，也不需要 .formatrc。
# 写完之后 tool_cmd 的第一段就优先命中 `go tool <名称>`，版本随 go.mod 走。
install_tools() {
  if [ ! -f go.mod ]; then
    printf '❌ tools 模式需要在 Go 项目根目录运行（未找到 go.mod）\n' >&2
    return 1
  fi
  if ! command -v go >/dev/null 2>&1; then
    printf '❌ 未找到 go 命令，无法写入 go.mod\n' >&2
    return 1
  fi

  local pkg ok=0 failed=0
  for pkg in ${TOOL_PACKAGES[@]+"${TOOL_PACKAGES[@]}"}; do
    log "写入 go.mod: $pkg"
    # go get -tool 是 Go 1.24+ 的能力，低版本会在这一步失败并落到下面的提示。
    if go get -tool "${pkg}@latest"; then
      ok=$((ok + 1))
    else
      printf '❌ 写入失败（go get -tool 需要 Go 1.24+）: %s\n' "$pkg" >&2
      failed=$((failed + 1))
    fi
  done

  if [ "$failed" -ne 0 ]; then
    printf '❌ %d 个工具写入失败，%d 个成功；请核对 go.mod / go.sum 的改动。\n' "$failed" "$ok" >&2
    return 1
  fi
  log "已写入 $ok 个工具，之后由 go tool <名称> 调用（版本随 go.mod）"
}

# install_bins：用 go install 把格式化工具装到 GOPATH/bin，不写 go.mod。
#
# 与 install_tools 的区别：版本取最新，不随 go.mod 固定，也不产生 go.mod / go.sum
# 改动；适合不想往 go.mod 写 tool 指令的环境。
install_bins() {
  if ! command -v go >/dev/null 2>&1; then
    printf '❌ 未找到 go 命令，无法 go install\n' >&2
    return 1
  fi

  local pkg ok=0 failed=0
  for pkg in ${TOOL_PACKAGES[@]+"${TOOL_PACKAGES[@]}"}; do
    log "go install: ${pkg}@latest"
    if go install "${pkg}@latest"; then
      ok=$((ok + 1))
    else
      printf '❌ 安装失败: %s\n' "$pkg" >&2
      failed=$((failed + 1))
    fi
  done

  if [ "$failed" -ne 0 ]; then
    printf '❌ %d 个工具安装失败，%d 个成功。\n' "$failed" "$ok" >&2
    return 1
  fi
  log "已安装 $ok 个工具到 GOPATH/bin（版本为 latest）"
}

main() {
  case "${1:-all}" in
    yaml)
      run_step "YAML 格式化" fmt_yaml
      ;;
    json)
      run_step "JSON 格式化" fmt_json
      ;;
    json5)
      run_step "JSON5 格式化" fmt_json5
      ;;
    sql)
      run_step "SQL 格式化" fmt_sql
      ;;
    shell)
      run_step "Shell 格式化" fmt_shell
      ;;
    markdown)
      run_step "Markdown 格式化" fmt_markdown
      ;;
    docker)
      run_step "Dockerfile 格式化" fmt_docker
      ;;
    tools)
      run_step "工具写入 go.mod" install_tools
      ;;
    install)
      run_step "go install 安装工具" install_bins
      ;;
    all)
      run_step "YAML 格式化" fmt_yaml
      run_step "JSON 格式化" fmt_json
      run_step "JSON5 格式化" fmt_json5
      run_step "SQL 格式化" fmt_sql
      run_step "Shell 格式化" fmt_shell
      run_step "Markdown 格式化" fmt_markdown
      run_step "Dockerfile 格式化" fmt_docker
      ;;
    *)
      printf '用法: %s [yaml|json|json5|sql|shell|markdown|docker|tools|install|all]\n' "$0" >&2
      exit 2
      ;;
  esac
}

main "$@"
