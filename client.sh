#!/usr/bin/env bash
# A small interactive client for the running service: it shows the actions,
# asks for what each one needs, calls the API and prints the whole answer.
# It needs curl. The address can be changed with API_URL.
set -uo pipefail

api_url=${API_URL:-http://localhost:8080}
last_id=""

# Calls the API and prints the status, the headers and the body. The ID of a
# new review is kept, so the next actions can use it.
call() {
    local answer
    answer=$(curl -sS -i "$@") || return
    printf '%s\n\n' "$answer"
    if [[ $answer =~ \"id\":\"([0-9a-f-]{36})\" ]]; then
        last_id=${BASH_REMATCH[1]}
    fi
}

# A JSON string, with quotes, backslashes, tabs and new lines escaped.
json_string() {
    local s=${1//\\/\\\\}
    s=${s//\"/\\\"}
    s=${s//$'\t'/\\t}
    s=${s//$'\n'/\\n}
    printf '"%s"' "$s"
}

# The score goes as a number; anything else goes as text, and the API rejects it.
json_score() {
    if [[ $1 =~ ^-?[0-9]{1,9}$ ]]; then printf '%s' "$1"; else json_string "$1"; fi
}

# Asks for a value; Enter alone gives the default shown in brackets.
ask() {
    local prompt=$1 default=${2:-} value
    if [ -n "$default" ]; then prompt="$prompt [$default]"; fi
    read -r -p "$prompt: " value || exit 0
    printf '%s' "${value:-$default}"
}

search() {
    local text page
    text=$(ask "Search text")
    page=$(ask "Page" 1)
    call --get --data-urlencode "q=$text" --data-urlencode "page=$page" "$api_url/book/search"
}

create() {
    local book score text
    book=$(ask "Book ID (from a search, e.g. OL262421W)")
    score=$(ask "Score (1-10)")
    text=$(ask "Review")
    call -X POST "$api_url/review" -H "Content-Type: application/json" \
        -d "{\"id\": $(json_string "$book"), \"score\": $(json_score "$score"), \"review\": $(json_string "$text")}"
}

get() {
    local id
    id=$(ask "Review ID" "$last_id")
    call "$api_url/review/$id"
}

update() {
    local id score text
    id=$(ask "Review ID" "$last_id")
    score=$(ask "New score (1-10)")
    text=$(ask "New review")
    call -X PUT "$api_url/review/$id" -H "Content-Type: application/json" \
        -d "{\"score\": $(json_score "$score"), \"review\": $(json_string "$text")}"
}

delete() {
    local id
    id=$(ask "Review ID" "$last_id")
    call -X DELETE "$api_url/review/$id"
}

health() {
    call "$api_url/healthz"
}

command -v curl >/dev/null || { echo "This client needs curl." >&2; exit 1; }

while true; do
    cat <<EOF
Book review service at $api_url

  1) Search books
  2) Create a review
  3) Read a review
  4) Update a review
  5) Delete a review
  6) Check the service health
  q) Quit

EOF
    read -r -p "Choice: " choice || exit 0
    echo
    case $choice in
        1) search ;;
        2) create ;;
        3) get ;;
        4) update ;;
        5) delete ;;
        6) health ;;
        q | Q) exit 0 ;;
        *) echo "Unknown choice: $choice" ;;
    esac
done
