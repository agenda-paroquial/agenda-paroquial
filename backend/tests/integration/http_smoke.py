"""Smoke tests against a disposable, seeded backend with development login."""
import base64
import concurrent.futures
import json
import os
from urllib.error import HTTPError
from urllib.request import Request, urlopen

BASE_URL = os.environ.get("AGENDA_TEST_URL", "http://127.0.0.1:8088")
API = "/api/v1"


def request(method, path, expected, payload=None, token=None, content_type="application/json"):
    headers = {"Content-Type": content_type}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    if isinstance(payload, dict):
        payload = json.dumps(payload).encode()
    req = Request(BASE_URL + path, data=payload, headers=headers, method=method)
    try:
        response = urlopen(req, timeout=10)
    except HTTPError as error:
        response = error
    with response:
        status = response.status
        data = response.read()
        is_json = response.headers.get_content_type() == "application/json"
    assert status in expected, (method, path, status, expected, data[:160])
    print(f"{status} {method} {path}")
    return status, json.loads(data) if data and is_json else data


def get(path, expected=200, token=None):
    return request("GET", API + path, {expected}, token=token)[1]


def main():
    request("GET", "/health", {200})
    for route in ("events", "pastorals", "communities", "spaces", "event-types"):
        assert isinstance(get("/public/" + route), list)
    parish = get("/public/parish")
    for route in ("dashboard/metrics", "images", "users", "audit-logs", "people/search",
                  "events", "reservations", "waitlist"):
        get("/" + route, 401)

    tokens = {}
    for role in ("common_user", "coordinator", "substitute", "admin"):
        session = request("POST", API + "/auth/dev-login", {200}, {"role": role})[1]
        token = session["token"]
        tokens[role] = token
        assert get("/auth/me", token=token)["role"] == role
        get("/dashboard/metrics", 200 if role == "admin" else 403, token=token)

    pastorals = {entry["name"]: entry["id"] for entry in get("/public/pastorals")}
    own = f'/pastorals/{pastorals["Pastoral Familiar"]}/members'
    other = f'/pastorals/{pastorals["Pastoral da Juventude"]}/members'
    for role in ("coordinator", "substitute"):
        token = tokens[role]
        assert get(own, token=token)
        get(other, 403, token)
        request("POST", API + other, {403}, {"role": "member"}, token)
        request("POST", API + own, {403}, {"role": "coordinator"}, token)
        request("DELETE", API + other + "/00000000-0000-4000-8000-000000000001", {403}, token=token)
    get(own, 403, tokens["common_user"])

    token = tokens["admin"]
    space = next(space for space in get("/public/spaces") if space["allows_reservation"])
    reservation = {
        "space_id": space["id"], "purpose": "Teste isolado",
        "start_time": "2098-01-01T10:00:00Z", "end_time": "2098-01-01T11:00:00Z",
    }

    def reserve():
        return request("POST", API + "/reservations", {201, 409}, reservation, token)[0]

    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as executor:
        results = [executor.submit(reserve) for _ in range(2)]
        assert sorted(result.result() for result in results) == [201, 409]

    png = base64.b64decode(
        "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/l2cAAAAASUVORK5CYII="
    )
    boundary = "agenda-smoke-multipart"
    body = (
        f'--{boundary}\r\nContent-Disposition: form-data; name="entity_type"\r\n\r\nparish\r\n'
        f'--{boundary}\r\nContent-Disposition: form-data; name="entity_id"\r\n\r\n{parish["id"]}\r\n'
        f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="smoke.png"\r\n'
        "Content-Type: image/png\r\n\r\n"
    ).encode() + png + f"\r\n--{boundary}--\r\n".encode()
    mime = f"multipart/form-data; boundary={boundary}"
    request("POST", API + "/images/upload", {403}, body, tokens["common_user"], mime)
    image = request("POST", API + "/images/upload", {201}, body, token, mime)[1]
    file_route = f'/images/{image["id"]}/file'
    get(file_route, 401)
    get(file_route, 403, tokens["common_user"])
    assert get(file_route, token=token) == png
    request("DELETE", API + f'/images/{image["id"]}', {200}, token=token)
    get(file_route, 404, token)

    for token in tokens.values():
        request("POST", API + "/auth/logout", {204}, token=token)


if __name__ == "__main__":
    main()
