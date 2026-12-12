#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
FRONTEND_DIR="$ROOT_DIR/frontend"

DEFAULT_BACKEND_PORT=8000
BACKEND_PORT="$DEFAULT_BACKEND_PORT"
FRONTEND_PORT=5173
ORIGINAL_PATH="$PATH"

load_dotenv_file() {
    local env_file="$1"
    local line
    local double_quoted='^"(([^"\\]|\\.)*)"[[:space:]]*(#.*)?$'
    local single_quoted="^'(([^'\\\\]|\\\\.)*)'[[:space:]]*(#.*)?$"
    local quoted i char escaped_apostrophe="\\\\'" apostrophe="'"

    if [[ ! -f "$env_file" ]]; then
        return 0
    fi

    while IFS= read -r line || [[ -n "$line" ]]; do
        local key
        local value

        line="${line%$'\r'}"
        line="${line#"${line%%[![:space:]]*}"}"

        [[ -z "$line" || "${line:0:1}" == "#" ]] && continue

        if [[ "$line" == export[[:space:]]* ]]; then
            line="${line#export}"
            line="${line#"${line%%[![:space:]]*}"}"
        fi

        [[ "$line" == *=* ]] || continue

        key="${line%%=*}"
        value="${line#*=}"

        key="${key%"${key##*[![:space:]]}"}"
        value="${value#"${value%%[![:space:]]*}"}"

        [[ -z "$key" ]] && continue
        [[ "$key" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || continue

        case "$key" in
            PATH|BASH_ENV|ENV|SHELLOPTS|BASHOPTS|CDPATH)
                continue
                ;;
        esac

        if [[ -n "${!key+x}" ]]; then
            continue
        fi

        if [[ "$value" =~ $double_quoted ]]; then
            # Consume an escape once: a literal backslash before n is not a newline.
            quoted="${BASH_REMATCH[1]}"
            value=""
            for ((i = 0; i < ${#quoted}; i++)); do
                char="${quoted:i:1}"
                if [[ "$char" == \\ ]]; then
                    i=$((i + 1))
                    char="${quoted:i:1}"
                    case "$char" in
                        n) char=$'\n' ;;
                        r) char=$'\r' ;;
                        t) char=$'\t' ;;
                        '"'|\\) ;;
                        *) char="\\$char" ;;
                    esac
                fi
                value+="$char"
            done
        elif [[ "$value" =~ $single_quoted ]]; then
            value="${BASH_REMATCH[1]}"
            value="${value//$escaped_apostrophe/$apostrophe}"
        else
            value="${value%%[[:space:]]#*}"
            value="${value%"${value##*[![:space:]]}"}"
        fi

        export "$key=$value"
    done < "$env_file"
}

MODE="${1:-full}"
case "$MODE" in
    full|headless) ;;
    *)
        echo "Usage: ./start.sh [full|headless]" >&2
        exit 1
        ;;
esac

load_dotenv_file "$ROOT_DIR/.env"
export PATH="$ORIGINAL_PATH"
# Only the two captured preflight calls may print the bootstrap database URL.
unset PRISM_PRINT_EFFECTIVE_STARTUP_SETTINGS

# Compose receives literal credentials. Encode UTF-8 bytes only in the URI.
# Command substitution isolates the byte locale; restoring a function-local
# LC_ALL in these subshells can crash Bash 5.3 on macOS.
url_component() {
    LC_ALL=C
    local value="$1" char i byte
    for ((i = 0; i < ${#value}; i++)); do
        char="${value:i:1}"
        case "$char" in
            [a-zA-Z0-9.~_-]) printf '%s' "$char" ;;
            *)
                # Bash 3.2 sign-extends bytes above 0x7f.
                printf -v byte '%d' "'$char"
                printf '%%%02X' "$((byte & 255))"
                ;;
        esac
    done
}

configure_local_database() {
    DATABASE_PORT="${PRISM_DATABASE_PORT:-15432}"
    if [[ ! "$DATABASE_PORT" =~ ^[0-9]{1,5}$ ]] || (( 10#$DATABASE_PORT < 1 || 10#$DATABASE_PORT > 65535 )); then
        echo "Error: PRISM_DATABASE_PORT must be a port number from 1 to 65535" >&2
        exit 1
    fi

    DATABASE_PORT=$((10#$DATABASE_PORT))
    export POSTGRES_USER="${POSTGRES_USER:-prism}"
    export POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-prism}"
    export POSTGRES_DB="${POSTGRES_DB:-prism}"
    export PRISM_DATABASE_PORT="$DATABASE_PORT"
    DATABASE_URL="postgres://$(url_component "$POSTGRES_USER"):$(url_component "$POSTGRES_PASSWORD")@localhost:${DATABASE_PORT}/"
    if [[ "$POSTGRES_DB" == /* ]]; then
        # pgx strips leading slashes from the decoded URI path.
        DATABASE_URL+="?sslmode=disable&dbname=$(url_component "$POSTGRES_DB")"
    else
        DATABASE_URL+="$(url_component "$POSTGRES_DB")?sslmode=disable"
    fi
    export DATABASE_URL
}

configure_local_database

default_database_compose_project() {
    local branch normalized

    branch="$(git -C "$ROOT_DIR" rev-parse --abbrev-ref HEAD 2>/dev/null || true)"
    normalized="$(printf '%s' "$branch" | tr '[:upper:]' '[:lower:]' | sed 's/[^a-z0-9-]/-/g; s/^-*//; s/-*$//')"
    if [[ -z "$normalized" || "$normalized" == "head" ]]; then
        printf '%s\n' "prism"
        return
    fi
    printf 'prism-%s\n' "$normalized"
}

if [[ -z "${PRISM_DATABASE_COMPOSE_PROJECT:-}" ]]; then
    PRISM_DATABASE_COMPOSE_PROJECT="$(default_database_compose_project)"
fi

resolve_config_path() {
    local path="${PRISM_CONFIG_PATH:-$ROOT_DIR/config.json}"

    case "$path" in
        /*) printf '%s\n' "$path" ;;
        \~/*) printf '%s/%s\n' "$HOME" "${path:2}" ;;
        *) printf '%s/%s\n' "$ROOT_DIR" "$path" ;;
    esac
}

require_cmd() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "Error: missing required command: $1" >&2
        exit 1
    fi
}

postgres_compose() {
    (cd "$ROOT_DIR" && docker compose --project-name "$PRISM_DATABASE_COMPOSE_PROJECT" -f "$ROOT_DIR/docker-compose.yml" "$@")
}

port_pids() {
    local port="$1"

    if command -v lsof >/dev/null 2>&1; then
        lsof -tiTCP:"$port" -sTCP:LISTEN 2>/dev/null || true
        return
    fi

    if command -v fuser >/dev/null 2>&1; then
        local pid
        for pid in $(fuser -n tcp "$port" 2>/dev/null); do
            printf '%s\n' "$pid"
        done
        return
    fi

    echo "Error: need lsof or fuser to inspect port $port" >&2
    exit 1
}

pid_command() {
    ps -o command= -p "$1" 2>/dev/null || true
}

# /proc is Linux-only. Without a fallback these read empty on macOS, every
# ownership check below fails, and the launcher refuses to reclaim even the
# leftovers it started itself. lsof reports the same two facts: the executable
# is the first txt descriptor, the working directory is the cwd descriptor.
pid_exe() {
    local value

    value="$(readlink "/proc/$1/exe" 2>/dev/null || true)"
    if [[ -z "$value" ]] && command -v lsof >/dev/null 2>&1; then
        value="$(lsof -a -d txt -p "$1" -Fn 2>/dev/null | sed -n 's/^n//p' | head -n 1 || true)"
    fi

    printf '%s\n' "$value"
}

pid_cwd() {
    local value

    value="$(readlink "/proc/$1/cwd" 2>/dev/null || true)"
    if [[ -z "$value" ]] && command -v lsof >/dev/null 2>&1; then
        value="$(lsof -a -d cwd -p "$1" -Fn 2>/dev/null | sed -n 's/^n//p' | head -n 1 || true)"
    fi

    printf '%s\n' "$value"
}

kill_pid() {
    local pid="$1"

    kill "$pid" 2>/dev/null || true
    sleep 1
    kill -0 "$pid" 2>/dev/null || return 0
    kill -9 "$pid" 2>/dev/null || true
}

# The frontend is a real process tree (env -> pnpm -> node/vite -> esbuild
# workers), so a single PID kill orphans the rest. Sweep descendants first,
# deepest-first, then the root.
kill_tree() {
    local pid="$1"
    local child

    for child in $(pgrep -P "$pid" 2>/dev/null || true); do
        kill_tree "$child"
    done
    kill_pid "$pid"
}

is_prism_backend_pid() {
    local pid="$1"
    local exe
    local cwd
    local exe_name

    exe="$(pid_exe "$pid")"
    cwd="$(pid_cwd "$pid")"
    exe_name="${exe##*/}"

    [[ "$cwd" == "$BACKEND_DIR" ]] || return 1
    [[ "$exe" == "$BACKEND_BINARY" || "$exe" == "$BACKEND_BINARY (deleted)" || "$exe_name" == "prism-backend" || "$exe_name" == "prism-backend (deleted)" ]]
}

is_prism_frontend_pid() {
    local pid="$1"
    local cwd
    local command

    cwd="$(pid_cwd "$pid")"
    command="$(pid_command "$pid")"

    [[ "$cwd" == "$FRONTEND_DIR" ]] || return 1
    [[ "$command" == *vite* ]]
}

reclaim_backend_port() {
    local pid

    for pid in $(port_pids "$BACKEND_PORT"); do
        if is_prism_backend_pid "$pid"; then
            kill_pid "$pid"
            continue
        fi

        echo "Error: port $BACKEND_PORT is already in use by a non-Prism process (pid $pid: $(pid_command "$pid"))." >&2
        exit 1
    done
}

reclaim_frontend_port() {
    local pid

    for pid in $(port_pids "$FRONTEND_PORT"); do
        if is_prism_frontend_pid "$pid"; then
            kill_pid "$pid"
            continue
        fi

        echo "Error: port $FRONTEND_PORT is already in use by a non-Prism process (pid $pid: $(pid_command "$pid"))." >&2
        exit 1
    done
}

ensure_database_port_available() {
    local pid

    for pid in $(port_pids "$DATABASE_PORT"); do
        echo "Error: port $DATABASE_PORT is already in use by a non-Prism process (pid $pid: $(pid_command "$pid"))." >&2
        exit 1
    done
}

cleanup() {
    local exit_code=$?

    trap - EXIT INT TERM

    # Stop the parent-death watchdog first: while this launcher is alive it
    # must never observe an EOF and fire early. Once it is gone its EOF at
    # process exit finds an empty stack and is a no-op.
    [[ -n "${WATCHDOG_PID:-}" ]] && kill "$WATCHDOG_PID" 2>/dev/null || true
    [[ -n "${WATCHDOG_STATE:-}" ]] && rm -f "$WATCHDOG_STATE"

    # The || true guards keep a failing kill_tree from tripping set -e: a
    # process that died on TERM must not abort the rest of the teardown.
    [[ -n "${BACKEND_PID:-}" ]] && kill_tree "$BACKEND_PID" || true
    [[ -n "${FRONTEND_PID:-}" ]] && kill_tree "$FRONTEND_PID" || true
    wait 2>/dev/null || true

    postgres_compose down --remove-orphans >/dev/null 2>&1 || true

    exit "$exit_code"
}

wait_for_postgres() {
    local attempts=60
    local container_id=""
    local health_status=""

    while (( attempts > 0 )); do
        container_id="$(postgres_compose ps -q postgres 2>/dev/null || true)"
        if [[ -n "$container_id" ]]; then
            health_status="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$container_id" 2>/dev/null || true)"
            if [[ "$health_status" == "healthy" ]]; then
                return
            fi
            if [[ "$health_status" == "running" ]] && postgres_compose exec -T postgres pg_isready -U "$POSTGRES_USER" -d "$POSTGRES_DB" >/dev/null 2>&1; then
                return
            fi
        fi

        sleep 1
        attempts=$((attempts - 1))
    done

    echo "Error: PostgreSQL did not become ready on localhost:${DATABASE_PORT} (last health status: ${health_status:-unknown})" >&2
    exit 1
}

check_database_port_conflict() {
    if [[ "$DATABASE_PORT" == "$BACKEND_PORT" || ( "$MODE" == "full" && "$DATABASE_PORT" == "$FRONTEND_PORT" ) ]]; then
        echo "Error: PRISM_DATABASE_PORT=$DATABASE_PORT conflicts with another launcher service." >&2
        exit 1
    fi
}

ensure_bootstrap_config() {
    if [[ -f "$PRISM_CONFIG_PATH" ]]; then
        return
    fi

    check_database_port_conflict
    (cd "$BACKEND_DIR" && PRISM_PRINT_EFFECTIVE_STARTUP_SETTINGS=1 "$BACKEND_BINARY" >/dev/null)
}

load_effective_startup_settings() {
    local line

    EFFECTIVE_CONFIG_PATH=""
    EFFECTIVE_SERVER_HOST=""
    EFFECTIVE_SERVER_PORT=""
    EFFECTIVE_DATABASE_URL=""

    while IFS= read -r line; do
        case "$line" in
            PRISM_CONFIG_PATH=*) EFFECTIVE_CONFIG_PATH="${line#PRISM_CONFIG_PATH=}" ;;
            SERVER_HOST=*) EFFECTIVE_SERVER_HOST="${line#SERVER_HOST=}" ;;
            SERVER_PORT=*) EFFECTIVE_SERVER_PORT="${line#SERVER_PORT=}" ;;
            DATABASE_URL=*) EFFECTIVE_DATABASE_URL="${line#DATABASE_URL=}" ;;
        esac
    done < <(cd "$BACKEND_DIR" && PRISM_PRINT_EFFECTIVE_STARTUP_SETTINGS=1 "$BACKEND_BINARY")
}

ensure_local_launcher_contract() {
    load_effective_startup_settings

    if [[ "$EFFECTIVE_CONFIG_PATH" != "$PRISM_CONFIG_PATH" ]]; then
        echo "Error: start.sh requires PRISM_CONFIG_PATH=$PRISM_CONFIG_PATH" >&2
        echo "Current bootstrap config resolves PRISM_CONFIG_PATH=$EFFECTIVE_CONFIG_PATH" >&2
        exit 1
    fi

    if [[ "$EFFECTIVE_SERVER_HOST" != "0.0.0.0" && "$EFFECTIVE_SERVER_HOST" != "127.0.0.1" && "$EFFECTIVE_SERVER_HOST" != "localhost" && "$EFFECTIVE_SERVER_HOST" != "::" && "$EFFECTIVE_SERVER_HOST" != "[::]" ]]; then
        echo "Error: start.sh requires a local backend host, got $EFFECTIVE_SERVER_HOST" >&2
        exit 1
    fi

    if [[ -z "$EFFECTIVE_SERVER_PORT" ]]; then
        echo "Error: start.sh could not resolve backend port from $PRISM_CONFIG_PATH" >&2
        exit 1
    fi

    if [[ ! "$EFFECTIVE_SERVER_PORT" =~ ^[0-9]+$ ]]; then
        echo "Error: start.sh requires a numeric backend port, got $EFFECTIVE_SERVER_PORT" >&2
        exit 1
    fi

    BACKEND_PORT="$EFFECTIVE_SERVER_PORT"
    check_database_port_conflict

    if [[ "$EFFECTIVE_DATABASE_URL" != "$DATABASE_URL" ]]; then
        echo "Error: database.url in $PRISM_CONFIG_PATH does not match local PostgreSQL on localhost:$DATABASE_PORT." >&2
        echo "Check PRISM_DATABASE_PORT, POSTGRES_USER, POSTGRES_PASSWORD and POSTGRES_DB against the existing bootstrap." >&2
        exit 1
    fi
}

select_pnpm() {
    if command -v pnpm >/dev/null 2>&1; then
        PNPM_CMD=(pnpm)
    elif command -v corepack >/dev/null 2>&1; then
        PNPM_CMD=(corepack pnpm)
    else
        echo "Error: full mode requires pnpm (version pinned in frontend/package.json) or Corepack." >&2
        exit 1
    fi
}

start_frontend() {
    [[ -d "$FRONTEND_DIR/node_modules" ]] || (cd "$FRONTEND_DIR" && "${PNPM_CMD[@]}" install --frozen-lockfile)

    (
        cd "$FRONTEND_DIR"
        exec 8>&- || true
        exec env -u VITE_API_BASE \
            PRISM_VITE_PROXY_ENABLED=1 \
            PRISM_VITE_PROXY_TARGET="http://localhost:${BACKEND_PORT}" \
            "${PNPM_CMD[@]}" exec vite --host 0.0.0.0 --port "$FRONTEND_PORT"
    ) &
    FRONTEND_PID=$!
    echo "$FRONTEND_PID" >> "$WATCHDOG_STATE"
}

require_cmd go
require_cmd docker
if [[ "$MODE" == "full" ]]; then
    select_pnpm
fi
docker compose version >/dev/null

PRISM_CONFIG_PATH="$(resolve_config_path)"
export PRISM_CONFIG_PATH

BACKEND_BINARY="$BACKEND_DIR/prism-backend"

(cd "$BACKEND_DIR" && go build -o "$BACKEND_BINARY" ./cmd/prism-backend)
ensure_bootstrap_config
ensure_local_launcher_contract

# A failed preflight has not taken ownership of the Compose project.
trap cleanup EXIT INT TERM
postgres_compose down --remove-orphans >/dev/null 2>&1 || true
reclaim_backend_port
# headless never starts Vite, so the frontend port is none of its business.
if [[ "$MODE" == "full" ]]; then
    reclaim_frontend_port
fi
ensure_database_port_available

postgres_compose up -d postgres
wait_for_postgres

# Parent-death watchdog: this launcher holds fd 8's write end for the whole
# stack. If the launcher dies for any reason (even SIGKILL), the kernel
# closes it, the watchdog's cat hits EOF, and the watchdog tears the stack
# down by PID (from the state file) plus the compose project — so the dev
# stack can never outlive its launcher as an untracked escape. Killing by
# PID rather than process group keeps a backgrounded launcher (which shares
# its parent's group) from signalling the parent shell. Each child closes
# the inherited write end (exec 8>&-) so the EOF still arrives.
WATCHDOG_STATE="/tmp/prism-start-sh-pids.$$"
: > "$WATCHDOG_STATE"
exec 8> >( cat >/dev/null; while read -r pid; do [[ -n "$pid" ]] && kill_tree "$pid"; done < "$WATCHDOG_STATE"; postgres_compose down --remove-orphans >/dev/null 2>&1 || true )
WATCHDOG_PID=$!

(
    cd "$BACKEND_DIR"
    exec 8>&- || true
    exec "$BACKEND_BINARY"
) &
BACKEND_PID=$!
echo "$BACKEND_PID" > "$WATCHDOG_STATE"

if [[ "$MODE" == "full" ]]; then
    start_frontend
fi

echo "Backend:  http://localhost:${BACKEND_PORT}"
echo "Config:   $PRISM_CONFIG_PATH"
if [[ "$MODE" == "full" ]]; then
    echo "Frontend: http://localhost:${FRONTEND_PORT}"
fi

wait
