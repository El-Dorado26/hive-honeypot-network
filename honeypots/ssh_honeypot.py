"""Standalone SSH honeypot for the HIVE event API."""

# Settings used by this honeypot.
#
# Anything marked PLACEHOLDER is subject to change.
#
# Most values can be changed with an environment variable called HIVE_<NAME>.
# In PowerShell:   $env:HIVE_BACKEND_URL = "http://localhost:8080"

import os
import sys


def setting(name, default):
    # I use an environment variable when one is set; otherwise I keep the default.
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

# ---------------- SSH honeypot ----------------

# PLACEHOLDER (deployment): address and port to listen on.
# 127.0.0.1 means only this computer can connect, which is safe for testing.
SSH_HOST = setting("SSH_HOST", "127.0.0.1")
SSH_PORT = int(setting("SSH_PORT", "2222"))

# PLACEHOLDER (honeypot registry, US-03): "ssh-honeypot" is the example from the
# backend docs. Use the registered honeypot ID when registration exists.
SSH_SOURCE = setting("SSH_SOURCE", "ssh-honeypot")

# PLACEHOLDER (persona): what the server says it is.
SSH_BANNER = "SSH-2.0-OpenSSH_8.9p1 Ubuntu-3ubuntu0.6"

SSH_HOST_KEY_FILE = "ssh_host_key"  # created the first time it runs
SSH_MAX_ATTEMPTS = 6  # disconnect a client after this many login attempts
SSH_MAX_CONNECTIONS = 100  # extra connections are closed straight away
SSH_TIMEOUT = 30  # seconds before a connection is closed

# HTTP settings are not used by this standalone SSH script.

HTTP_HOST = setting("HTTP_HOST", "127.0.0.1")  # PLACEHOLDER (deployment)
HTTP_PORT = int(setting("HTTP_PORT", "8081"))  # PLACEHOLDER (deployment)
HTTP_SOURCE = setting("HTTP_SOURCE", "http-honeypot")  # PLACEHOLDER (honeypot registry)
HTTP_BANNER = "Apache/2.4.52 (Ubuntu)"  # PLACEHOLDER (persona)

# API settings are not used by this standalone SSH script.

API_HOST = setting("API_HOST", "127.0.0.1")  # PLACEHOLDER (deployment)
API_PORT = int(setting("API_PORT", "8082"))  # PLACEHOLDER (deployment)
API_SOURCE = setting("API_SOURCE", "api-honeypot")  # PLACEHOLDER (honeypot registry)
API_BANNER = "nginx/1.18.0 (Ubuntu)"  # PLACEHOLDER (persona)

# How many bytes of a request body the web honeypots keep.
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


# Honeypot implementation.

# SSH honeypot.
#
# It pretends to be an SSH server, records every connection and every login
# attempt, and always answers "wrong password". Nobody ever gets in, and there
# is no shell, so nothing the attacker sends is ever run.
#
# Events it sends:
#   connection_opened   someone connected
#   login_attempt       one for every password or public key they try
#   connection_closed   they left (with how long they stayed)
#
# Run it with:   python ssh_honeypot.py

import hashlib
import logging
import os
import socket
import threading
import time
import uuid

import paramiko


# Scanners cause a lot of harmless paramiko error messages, so hide them.
logging.getLogger("paramiko").setLevel(logging.CRITICAL)

# Only this many connections at the same time.
connection_slots = threading.BoundedSemaphore(SSH_MAX_CONNECTIONS)


def to_text(value):
    # paramiko gives us bytes when the password is not valid UTF-8.
    if isinstance(value, bytes):
        return value.decode("utf-8", "replace")
    return value


class HoneypotServer(paramiko.ServerInterface):
    # paramiko calls the methods of this class while a client tries to log in.
    # We never return AUTH_SUCCESSFUL, so no client can open a session.

    def __init__(self, session_id, ip, port):
        self.session_id = session_id
        self.ip = ip
        self.port = port
        self.attempts = 0

    def send(self, event_type, extra):
        data = {
            "protocol": "ssh",
            "session_id": self.session_id,  # the same for every event of one connection
            "source_ip": self.ip,
            "source_port": self.port,
        }
        data.update(extra)
        send_event(SSH_SOURCE, event_type, data)

    def get_allowed_auths(self, username):
        return "password,publickey"

    def check_auth_password(self, username, password):
        self.attempts += 1
        # After the limit we stop logging, because the connection is about to be closed.
        if self.attempts <= SSH_MAX_ATTEMPTS:
            self.send("login_attempt", {
                "auth_method": "password",
                "username": to_text(username),
                "result": "failed",
                "attempt_number": self.attempts,
            })
        return paramiko.AUTH_FAILED

    def check_auth_publickey(self, username, key):
        self.attempts += 1
        if self.attempts <= SSH_MAX_ATTEMPTS:
            self.send("login_attempt", {
                "auth_method": "publickey",
                "username": to_text(username),
                "key_type": key.get_name(),
                "key_fingerprint": hashlib.sha256(key.asbytes()).hexdigest(),
                "result": "failed",
                "attempt_number": self.attempts,
            })
        return paramiko.AUTH_FAILED


def handle_connection(client_socket, address, host_key):
    # Runs in its own thread, one for every client that connects.
    ip, port = address[0], address[1]
    started = time.time()
    server = HoneypotServer(uuid.uuid4().hex, ip, port)
    transport = paramiko.Transport(client_socket)
    transport.local_version = SSH_BANNER
    transport.add_server_key(host_key)

    server.send("connection_opened", {})
    try:
        # Does the SSH handshake. It fails if the client just disconnects (a scan).
        transport.start_server(server=server)
        # Wait until the client leaves, tries too often, or stays too long.
        while (transport.is_active()
               and server.attempts < SSH_MAX_ATTEMPTS
               and time.time() - started < SSH_TIMEOUT):
            time.sleep(0.1)
    except (paramiko.SSHException, EOFError, OSError):
        pass
    finally:
        client_version = transport.remote_version or None
        transport.close()
        server.send("connection_closed", {
            "duration_seconds": round(time.time() - started, 2),
            "auth_attempts": server.attempts,
            "client_version": client_version,
        })
        connection_slots.release()


def load_host_key():
    # I create a host key on the first run so the SSH server can identify itself.
    if not os.path.exists(SSH_HOST_KEY_FILE):
        paramiko.RSAKey.generate(2048).write_private_key_file(SSH_HOST_KEY_FILE)
    return paramiko.RSAKey(filename=SSH_HOST_KEY_FILE)


def make_listener(host, port):
    listener = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    listener.bind((host, port))
    listener.listen(100)
    return listener


def accept_connections(listener, host_key):
    # Wait for clients and start a thread for each one.
    while True:
        try:
            client_socket, address = listener.accept()
        except OSError:
            return  # the listener was closed, so stop
        if not connection_slots.acquire(blocking=False):
            client_socket.close()  # too many connections right now
            continue
        threading.Thread(
            target=handle_connection,
            args=(client_socket, address, host_key),
            daemon=True,
        ).start()


def main():
    start()
    host_key = load_host_key()
    listener = make_listener(SSH_HOST, SSH_PORT)
    print("SSH honeypot listening on %s:%s (Ctrl+C to stop)" % (SSH_HOST, SSH_PORT))
    try:
        accept_connections(listener, host_key)
    except KeyboardInterrupt:
        print("stopping")


if __name__ == "__main__":
    main()
