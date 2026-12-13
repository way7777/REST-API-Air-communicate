"""Сверка ответа приложения с результатом SQL для planned."""
import csv
import hashlib
import pathlib
import sys

file, ids = map(pathlib.Path, sys.argv[1:])
raw = file.read_bytes()
with file.open(encoding="utf-8", newline="") as src:
    table = list(csv.reader(src, strict=True))
expected = ids.read_text().splitlines()
if (not expected or not table or table[0] !=
    "id,flightNumber,departureAirport,arrivalAirport,departureTime,arrivalTime,aircraftType,status".split(",")
    or not raw.endswith(b"\r\n")
    or any(len(row) != 8 or row[-1] != "planned" for row in table[1:])
    or [row[0] for row in table[1:]] != expected):
    raise SystemExit("CSV и SQL расходятся или нет данных для нагрузки")
print(f"CSV = SQL: {len(expected)} строк, первые ID {expected[:5]}, последний ID {expected[-1]}", file=sys.stderr)
print(hashlib.sha256(raw).hexdigest())
