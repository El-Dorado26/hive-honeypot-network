"""Standalone HTTP honeypot for the HIVE event API"""

# Configuration for this standalone honeypot.
import os
import sys

def setting(name, default):
    # I allow deployment settings to be supplied through the environment.
    return os.environ.get("HIVE_" + name, default)

# ---------------- Backend ----------------

BACKEND_URL = setting("BACKEND_URL", "http://localhost:8080")
EVENTS_PATH = "/api/v1/events"

# PLACEHOLDER (backend owner): the backend has no authentication yet.
# If both of these are filled in, the header is sent with every event.
AUTH_HEADER_NAME = setting("AUTH_HEADER_NAME", "")
AUTH_HEADER_VALUE = setting("AUTH_HEADER_VALUE", "")

REQUEST_TIMEOUT = 5  # seconds to wait for the backend to answer
QUEUE_SIZE = 1000  # events waiting to be sent. If it is full, new events are dropped.
MAX_ATTEMPTS = 3  # how many times we try to send one event
RETRY_DELAY = 2  # seconds, multiplied by the attempt number

# PLACEHOLDER
# For now the event is saved in this file. Nothing reads the file back yet.
SPOOL_FILE = "failed_events.jsonl"

# With --dry-run (or HIVE_DRY_RUN=1) events are printed instead of sent.
DRY_RUN = setting("DRY_RUN", "") == "1" or "--dry-run" in sys.argv

# ---------------- HTTP honeypot ----------------

HTTP_HOST = setting("HTTP_HOST", "127.0.0.1")  # PLACEHOLDER (deployment)
HTTP_PORT = int(setting("HTTP_PORT", "8081"))  # PLACEHOLDER (deployment)
HTTP_SOURCE = setting("HTTP_SOURCE", "http-honeypot")  # PLACEHOLDER (honeypot registry)
HTTP_BANNER = "Apache/2.4.52 (Ubuntu)"  # PLACEHOLDER (persona)


MAX_BODY = 4096


# Event delivery code (kept here so this file runs independently).

# Shared code that every honeypot uses to send events to the HIVE backend.
#
# How it works:
#   1. A honeypot calls send_event(). That only puts the event in a queue, so the
#      honeypot never has to wait for the network.
#   2. A background thread (the worker) takes events from the queue and posts
#      them to the backend.
#   3. If the backend cannot be reached, the worker tries a few times and then
#      saves the event to a file so it is not lost.

import atexit
import json
import logging
import queue
import signal
import sys
import threading
import time
from datetime import datetime, timezone

import requests


log = logging.getLogger("hive")

event_queue = queue.Queue(maxsize=QUEUE_SIZE)

# Longest piece of text we keep (the same as the body size the web honeypots read).
MAX_TEXT = 4096


def clean(value):
    # Make attacker-controlled data safe to send as JSON.
    # The important part is removing NUL characters (\x00): Go accepts them, but
    # PostgreSQL jsonb is expected to refuse them, and then the event would be lost.
    if isinstance(value, str):
        return value.replace("\x00", "")[:MAX_TEXT]
    if isinstance(value, bytes):
        return clean(value.decode("utf-8", "replace"))
    if isinstance(value, dict):
        return {clean(str(key)): clean(item) for key, item in value.items()}
    if isinstance(value, (list, tuple)):
        return [clean(item) for item in value]
    if value is None or isinstance(value, (bool, int, float)):
        return value
    return clean(str(value))


def build_event(source, event_type, event_data):
    # The backend only accepts these four keys, and source / event_type must be
    # 1 to 100 characters. Anything extra has to go inside event_data.
    if not source or len(source) > 100:
        raise ValueError("source must be 1 to 100 characters")
    if not event_type or len(event_type) > 100:
        raise ValueError("event_type must be 1 to 100 characters")
    return {
        "source": source,
        "event_type": event_type,
        # The backend needs a time zone, so we always use UTC.
        "occurred_at": datetime.now(timezone.utc).isoformat(),
        "event_data": clean(event_data),
    }


def send_event(source, event_type, event_data):
    # Called by the honeypots. Returns True if the event was queued.
    try:
        event = build_event(source, event_type, event_data)
    except ValueError as error:
        log.error("event not sent: %s", error)
        return False
    try:
        event_queue.put_nowait(event)
    except queue.Full:
        log.warning("queue is full, event dropped")
        return False
    return True


def deliver(event):
    # Send one event. Retry if the backend is down, give up if it says the event is wrong.
    body = json.dumps(event)
    headers = {"Content-Type": "application/json"}
    if AUTH_HEADER_NAME and AUTH_HEADER_VALUE:
        headers[AUTH_HEADER_NAME] = AUTH_HEADER_VALUE

    for attempt in range(1, MAX_ATTEMPTS + 1):
        try:
            response = requests.post(
                BACKEND_URL + EVENTS_PATH,
                data=body,
                headers=headers,
                timeout=REQUEST_TIMEOUT,
            )
        except requests.RequestException as error:
            log.warning("backend not reachable: %s", error.__class__.__name__)
        else:
            if 200 <= response.status_code < 300:
                return True
            if response.status_code in (400, 413, 415):
                # The event itself is wrong, so trying again would not help.
                log.error("backend rejected the event (%s): %s", response.status_code, response.text[:200])
                return False
            log.warning("backend answered with status %s", response.status_code)

        if attempt < MAX_ATTEMPTS:
            time.sleep(RETRY_DELAY * attempt)

    save_failed_event(body)
    return False


def save_failed_event(body):
    # Keep the event in a file so it is not lost. This file contains attacker
    # input (including passwords), so it must never be committed to git.
    try:
        with open(SPOOL_FILE, "a", encoding="utf-8") as file:
            file.write(body + "\n")
    except OSError as error:
        log.error("event lost, could not write %s: %s", SPOOL_FILE, error)


def worker():
    # Runs in a background thread for the whole life of the program.
    while True:
        event = event_queue.get()
        try:
            if DRY_RUN:
                print(json.dumps(event), flush=True)
            else:
                deliver(event)
        except Exception:
            log.exception("could not deliver event")
        finally:
            event_queue.task_done()


def flush(timeout=5):
    # Give the worker a few seconds to send what is still in the queue.
    deadline = time.time() + timeout
    while event_queue.unfinished_tasks and time.time() < deadline:
        time.sleep(0.1)


def start():
    # Every honeypot calls this once when it starts.
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
    threading.Thread(target=worker, daemon=True).start()
    atexit.register(flush)
    # "docker stop" sends SIGTERM. Turn it into a normal exit so flush() runs.
    signal.signal(signal.SIGTERM, lambda signum, frame: sys.exit(0))


# Request parsing and response helpers.

# Small helpers used by both the HTTP honeypot and the API honeypot.

import base64
import json
from urllib.parse import parse_qs


USERNAME_KEYS = ["username", "user", "login", "email"]
PASSWORD_KEYS = ["password", "pass", "pwd"]


def read_body(handler):
    # Reject invalid or oversized lengths and close the connection so unread
    # request data cannot be interpreted as another HTTP request.
    raw_length = handler.headers.get("Content-Length", "0")
    try:
        declared = int(raw_length)
    except ValueError:
        raise ValueError("Invalid Content-Length")

    if declared < 0:
        raise ValueError("Invalid Content-Length")

    if declared > MAX_BODY:
        raise ValueError("Request body too large")

    try:
        body = handler.rfile.read(declared)
    except OSError:
        raise ValueError("Could not read request body")

    if len(body) != declared:
        raise ValueError("Incomplete request body")

    return body, declared


def request_details(handler, protocol, body, declared_length):
    # Everything we want to record about one request.
    path, _, query = handler.path.partition("?")
    raw_headers = {name.lower(): value for name, value in list(handler.headers.items())[:50]}
    safe_headers = {
        name: value
        for name, value in raw_headers.items()
        if name in ("content-type", "accept", "user-agent", "host")
    }
    return {
        "protocol": protocol,
        "source_ip": handler.client_address[0],
        "source_port": handler.client_address[1],
        "method": handler.command,
        "path": path,
        "query_present": bool(query),
        "user_agent": safe_headers.get("user-agent", ""),
        "headers": safe_headers,
        "body_length": declared_length,
    }


def first_match(fields, keys):
    for key in keys:
        if key in fields:
            return fields[key]
    return None


def credentials_from_body(content_type, body):
    # Look for a username / password in a login form or a JSON body.
    content_type = content_type.split(";")[0].strip().lower()
    text = body.decode("utf-8", "replace")
    fields = {}

    if content_type == "application/x-www-form-urlencoded":
        method = "form"
        for key, values in parse_qs(text, keep_blank_values=True).items():
            fields[key.lower()] = values[0]
    elif content_type == "application/json":
        method = "json"
        try:
            data = json.loads(text)
        except (ValueError, RecursionError):  # broken or absurdly nested JSON
            return None
        if not isinstance(data, dict):
            return None
        for key, value in data.items():
            fields[str(key).lower()] = str(value)
    else:
        return None

    username = first_match(fields, USERNAME_KEYS)
    password = first_match(fields, PASSWORD_KEYS)
    if username is None and password is None:
        return None
    return {"auth_method": method, "username": username or ""}


def find_credentials(headers, body):
    # Returns what the client tried to log in with, or None if it sent nothing like that.
    # `headers` is the dictionary from request_details() (lower-case names).
    scheme, _, value = headers.get("authorization", "").partition(" ")
    scheme = scheme.lower()

    if scheme == "basic":
        try:
            text = base64.b64decode(value).decode("utf-8", "replace")
        except ValueError:  # not valid base64
            text = None
        if text is not None:
            username, _, password = text.partition(":")
            return {"auth_method": "basic", "username": username}

    if scheme == "bearer" and value:
        return {"auth_method": "bearer_token"}

    if headers.get("x-api-key"):
        return {"auth_method": "api_key"}

    return credentials_from_body(headers.get("content-type", ""), body)


def send_page(handler, status, body, content_type, extra_headers=()):
    # I send a small response; BaseHTTPRequestHandler adds the standard Server and Date headers.
    handler.send_response(status)
    handler.send_header("Content-Type", content_type)
    handler.send_header("Content-Length", str(len(body)))
    for name, value in extra_headers:
        handler.send_header(name, value)
    handler.end_headers()
    if handler.command != "HEAD":  # HEAD answers have no body
        handler.wfile.write(body)


# Honeypot implementation.

# HTTP (web) honeypot.
#
# It pretends to be a web server with an admin login page. Every request is
# recorded. If a request contains a login (a form, or an Authorization header)
# it is recorded as a login_attempt, and the login always fails.
#
# Events it sends:
#   http_request    any request without a login
#   login_attempt   a request that tried to log in
#
# Run it with:   python http_honeypot.py

from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


# PLACEHOLDER (team decision): which fake pages to offer.
FORM_PATHS = ["/", "/login", "/login.php", "/wp-login.php", "/administrator"]
BASIC_AUTH_PATHS = ["/admin", "/manager/html", "/phpmyadmin"]

PAGE = """<!DOCTYPE html>
<html>
<head><title>Administration Console</title></head>
<body>
<h1>Administration Console</h1>
%s
<form method="post" action="/login">
<p>Username <input type="text" name="username"></p>
<p>Password <input type="password" name="password"></p>
<p><button type="submit">Sign in</button></p>
</form>
</body>
</html>
"""
LOGIN_PAGE = (PAGE % "").encode()
LOGIN_FAILED_PAGE = (PAGE % "<p>Invalid username or password.</p>").encode()
NOT_FOUND_PAGE = b"<html><body><h1>Not Found</h1></body></html>"
UNAUTHORIZED_PAGE = b"<html><body><h1>Unauthorized</h1></body></html>"
HTML = "text/html; charset=utf-8"


class WebHoneypotHandler(BaseHTTPRequestHandler):
    timeout = 10  # seconds before a slow client is cut off

    def version_string(self):
        # This is what goes in the Server header.
        return HTTP_BANNER

    def log_message(self, *args):
        pass  # keep the console quiet

    def handle_request(self):
        try:
            body, declared_length = read_body(self)
        except ValueError as error:
            self.close_connection = True
            status = 413 if str(error) == "Request body too large" else 400
            message = b"Request body too large" if status == 413 else b"Invalid request body"
            send_page(self, status, message, "text/plain; charset=utf-8")
            return

        details = request_details(self, "http", body, declared_length)

        # 1. Record what happened.
        raw_headers = {name.lower(): value for name, value in self.headers.items()}
        credentials = find_credentials(raw_headers, body)
        if credentials:
            details.update(credentials)
            details["result"] = "failed"
            send_event(HTTP_SOURCE, "login_attempt", details)
        else:
            send_event(HTTP_SOURCE, "http_request", details)

        # 2. Answer with a fake page. Nothing from the request is put in the page.
        path = details["path"].lower().rstrip("/") or "/"
        if path in BASIC_AUTH_PATHS and self.command in ("GET", "HEAD"):
            send_page(self, 401, UNAUTHORIZED_PAGE, HTML,
                                  [("WWW-Authenticate", 'Basic realm="Administration"')])
        elif path in FORM_PATHS and self.command in ("GET", "HEAD"):
            send_page(self, 200, LOGIN_PAGE, HTML)
        elif path in FORM_PATHS and self.command == "POST":
            send_page(self, 200, LOGIN_FAILED_PAGE, HTML)
        else:
            send_page(self, 404, NOT_FOUND_PAGE, HTML)

    # Use the same code for every kind of request.
    do_GET = handle_request
    do_POST = handle_request
    do_PUT = handle_request
    do_DELETE = handle_request
    do_PATCH = handle_request
    do_HEAD = handle_request
    do_OPTIONS = handle_request
    do_PROPFIND = handle_request


def main():
    start()
    server = ThreadingHTTPServer((HTTP_HOST, HTTP_PORT), WebHoneypotHandler)
    print("HTTP honeypot listening on %s:%s (Ctrl+C to stop)" % (HTTP_HOST, HTTP_PORT))
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("stopping")


if __name__ == "__main__":
    main()
