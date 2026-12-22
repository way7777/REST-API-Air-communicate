"""Демонстрация на локальной учебной базе. Удаляет только свой пробный рейс."""
import base64
import csv
import io
import json
import os
import secrets
from urllib.request import Request, urlopen
from urllib.error import HTTPError

base = "http://127.0.0.1:8080"
passwords = {"admin": os.environ["ADMIN_PASSWORD"], "pilot": os.environ["PILOT_PASSWORD"]}
tokens = {}
report = "/api/reports/flights?status=planned"


def request(method, path, user, expected, data=None, csrf=True):
    headers = {"Content-Type": "application/json"}
    if user:
        login = user if user in passwords else "admin"
        pair = login + ":" + passwords.get(user, secrets.token_hex(20))
        headers["Authorization"] = "Basic " + base64.b64encode(pair.encode()).decode()
    if csrf and method != "GET":
        headers["X-XSRF-TOKEN"] = tokens[user]
        headers["Cookie"] = "XSRF-TOKEN=" + tokens[user]
    req = Request(base + path, method=method, headers=headers,
                  data=json.dumps(data).encode() if data is not None else None)
    try:
        result = urlopen(req, timeout=30)
    except HTTPError as exc:
        result = exc
    with result:
        body = result.read()
        print(f"{user or 'guest':6} {method:6} {path}  →  {result.status}")
        if result.status != expected:
            raise RuntimeError(f"Ожидался HTTP {expected}")
        if expected >= 400:
            obj = json.loads(body)
            if set(obj) != {"message"} or result.headers.get("Content-Disposition"):
                raise RuntimeError("Нарушен формат ApiError")
            print("  " + obj["message"])
        if path == "/api/csrf":
            tokens[user] = json.loads(body)["token"]
            if "XSRF-TOKEN=" + tokens[user] not in result.headers["Set-Cookie"]:
                raise RuntimeError("Cookie не совпадает с токеном")
        if expected == 200 and path == report:
            for field in ("Content-Type", "Content-Disposition"):
                print("  " + field + " = " + result.headers[field])
        return result.headers.get("Location"), body


def rows(body):
    return list(csv.reader(io.StringIO(body.decode(), newline=""), strict=True))


request("GET", "/openapi.yaml", None, 200)
for as_user, code in [(None, 401), ("wrong", 401), ("pilot", 403)]:
    request("GET", report, as_user, code)
initial = rows(request("GET", report, "admin", 200)[1])
print("  ID в отчёте до создания:", [row[0] for row in initial[1:6]], "всего", len(initial)-1)
for account in passwords:
    print(" ", request("GET", "/api/me", account, 200)[1].decode().strip())
    request("GET", "/api/csrf", account, 200)
flight = dict(flightNumber="DEMO-" + secrets.token_hex(4).upper(), departureAirport="SVO",
              arrivalAirport="LED", departureTime="2027-01-03T08:00:00+03:00",
              arrivalTime="2027-01-03T09:30:00+03:00", aircraftType='Самолёт "А", 13',
              isInternational=False)
request("POST", "/api/flights", "admin", 403, flight, csrf=False)
request("POST", "/api/flights", "pilot", 403, flight)
request("POST", "/api/flights", "admin", 400, dict(flight, arrivalAirport="svo"))
request("GET", "/api/flights/2147483647", "admin", 404)
loc, _ = request("POST", "/api/flights", "admin", 201, flight)
if not loc or not loc.startswith("/api/flights/") or not loc.split("/")[-1].isdigit():
    raise RuntimeError("Ожидался Location")
try:
    request("GET", loc, "admin", 200)
    request("POST", "/api/flights", "admin", 409, flight)
    updated = rows(request("GET", report, "admin", 200)[1])
    added = [row for row in updated if row[0] == loc.split("/")[-1]]
    if len(added) != 1 or added[0][6] != flight["aircraftType"] or len(updated) != len(initial) + 1:
        raise RuntimeError("CSV не совпадает с созданным рейсом")
    print("  CSV после разбора:", added[0][0], added[0][1], added[0][6], added[0][7])
finally:
    request("DELETE", loc, "admin", 204)
