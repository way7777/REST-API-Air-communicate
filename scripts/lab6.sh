#!/bin/sh
# Запуск из корня проекта. Не читаем и не меняем .env из ЛР5.
set -eu
cd "$(dirname "$0")/.."
umask 077
if [ ! -f .env.lab6 ]; then sh scripts/init-env.sh; fi
# Принимаем только значения из созданного init-env.sh файла, без исполнения shell-кода.
value() { sed -n "s/^$1=//p" .env.lab6; }
export ADMIN_PASSWORD="$(value ADMIN_PASSWORD)" PILOT_PASSWORD="$(value PILOT_PASSWORD)" DB_PASSWORD="$(value DB_PASSWORD)" PILOT_ID="$(value PILOT_ID)"
compose() { docker compose --env-file .env.lab6 -p aviamess-lab6 -f compose.yaml "$@"; }
case "${1:-up}" in
  all)
    sh scripts/lab6.sh up
    sh scripts/lab6.sh test
    sh scripts/lab6.sh demo
    sh scripts/lab6.sh load
    ;;
  up)
    compose config --quiet
    compose up --build -d
    compose ps -a
    curl -fsS --retry 8 --retry-connrefused --retry-delay 2 http://127.0.0.1:8080/openapi.yaml -o /dev/null
    echo 'Swagger UI http://127.0.0.1:8080/swagger/'
    ;;
  demo) python3 scripts/demo.py ;;
  test)
    compose exec -T db psql -U aviamess_app -d aviamess -Atc "SELECT 1 FROM pg_database WHERE datname='aviamess_test'" | grep -qx 1 ||
      compose exec -T db createdb -U aviamess_app aviamess_test
    export TEST_DB_URL="postgres://aviamess_app:$DB_PASSWORD@127.0.0.1:5433/aviamess_test?sslmode=disable"
    mkdir -p results
    if [ "${LOCAL_GO:-0}" = 1 ]; then
      run_go() { go "$@"; }
    else
      compose --profile test build tester
      run_go() { compose --profile test run --rm --no-deps -T tester go "$@"; }
    fi
    run_go test ./... -count=1 -v > results/test.txt 2>&1 || { cat results/test.txt; exit 1; }
    grep -E '^ok[[:space:]]|^--- PASS: Test(AccessAndCSV|ConcurrentAssignments|EditAndOwnership|PostgresRepositories)|Два запроса|CSV = PostgreSQL' results/test.txt
    run_go test -race ./... -count=1 > results/race.txt 2>&1 || { cat results/race.txt; exit 1; }
    cat results/race.txt
    run_go vet ./...
    echo "go vet завершён без замечаний"
    ;;
  load)
    mkdir -p results
    compose exec -T db psql -U aviamess_app -d aviamess -v ON_ERROR_STOP=1 < load/seed.sql
    compose exec -T db psql -U aviamess_app -d aviamess -At -v ON_ERROR_STOP=1 < load/compare.sql > results/ids.txt
    curl -fsS -u "admin:$ADMIN_PASSWORD" -D results/headers.txt 'http://127.0.0.1:8080/api/reports/flights?status=planned' -o results/flights.csv
    EXPECTED_SHA256=$(python3 scripts/check_csv.py results/flights.csv results/ids.txt)
    export EXPECTED_SHA256
    for v in 1 4; do
      compose --profile load run --rm --no-deps -T -e VUS="$v" k6 > "results/k6-$v.txt" 2>&1 || { cat "results/k6-$v.txt"; exit 1; }
      cat "results/k6-$v.txt"
    done
    ;;
  stop) compose stop ;;
  logs) compose logs --tail=80 app liquibase ;;
  *) echo 'all | up | demo | test | load | stop | logs' >&2; exit 2 ;;
esac
