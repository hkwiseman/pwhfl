#!/usr/bin/env python3
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
"""Checks a running Kratos is set up the way we expect.

    python3 kratos/smoke_test.py [--no-breach-check | --require-breach-check] http://<kratos-host>:4433 [http://<mailpit-host>:8025]

CI runs it against the Compose stack (see .github/workflows/ci.yml). It uses
only the standard library. It creates throwaway accounts, so only point it at
a local or CI Kratos, never production.

What it checks:
  1. Kratos is ready.
  2. Sign-up asks for email and password on one form, and sign-in asks for
     email and password. Google is not offered unless turned on.
  3. A password from known breaches ("password123") is refused. This calls
     the Have I Been Pwned range API: it is skipped (with a note) when that
     API can't be reached, and --no-breach-check skips it outright. With
     --require-breach-check, not reaching the API is a failure instead.
  4. A new account gets a session, signing in with its password gives a
     new session for the same account, and its settings offer an
     authenticator app and backup codes (optional 2FA).
  5. Password reset and email verification use emailed codes.
  6. With a mail catcher URL: the verification email arrives.
"""

import json
import secrets
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

# Talk to the containers directly, even if the machine has an HTTP proxy.
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def call(method, url, body=None, token=None):
    headers = {"Accept": "application/json", "Content-Type": "application/json"}
    if token:
        headers["X-Session-Token"] = token
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, method=method, data=data, headers=headers)
    try:
        with OPENER.open(req, timeout=30) as resp:
            return resp.status, json.load(resp)
    except urllib.error.HTTPError as err:
        return err.code, json.load(err)


def hibp_reachable():
    """True if the Have I Been Pwned range API answers from this machine.

    Uses the machine's normal proxy settings, like Kratos's own lookups
    would. The range "00000" is a fixed prefix, not anyone's password.
    """
    try:
        with urllib.request.urlopen("https://api.pwnedpasswords.com/range/00000", timeout=10) as resp:
            return resp.status == 200
    except OSError:
        return False


def nodes(flow):
    """Returns {(group, field name)} for a flow's form fields."""
    return {(n["group"], n["attributes"].get("name")) for n in flow["ui"]["nodes"]}


def messages(flow):
    texts = [m["text"] for m in flow["ui"].get("messages", [])]
    for n in flow["ui"]["nodes"]:
        texts += [m["text"] for m in n.get("messages", [])]
    return texts


failures = []


def check(ok, what):
    print(("ok   " if ok else "FAIL ") + what)
    if not ok:
        failures.append(what)


def main(kratos, mailpit=None, breach_check=True, require_breach_check=False):
    for _ in range(30):
        try:
            if call("GET", kratos + "/health/ready")[0] == 200:
                break
        except OSError:
            pass
        time.sleep(1)
    status, _ = call("GET", kratos + "/health/ready")
    check(status == 200, "Kratos is ready")

    _, reg = call("GET", kratos + "/self-service/registration/api")
    fields = nodes(reg)
    check(("default", "traits.email") in fields, "sign-up asks for email")
    check(("password", "password") in fields, "sign-up asks for a password on the same form")
    check(not any(g == "oidc" for g, _ in fields), "Google sign-in is off by default")

    _, login = call("GET", kratos + "/self-service/login/api")
    fields = nodes(login)
    check(("default", "identifier") in fields and ("password", "password") in fields,
          "sign-in asks for email and password")

    email = f"smoke-{secrets.token_hex(6)}@example.com"
    url = kratos + "/self-service/registration?flow=" + reg["id"]
    if breach_check and require_breach_check and not hibp_reachable():
        check(False, "Have I Been Pwned is reachable, so the breached-password check can run")
        breach_check = False
    if breach_check and not hibp_reachable():
        # Kratos lets sign-up through when the service is down (by design,
        # ignore_network_errors), so the check below would fail for a reason
        # that isn't ours. Say so loudly instead of failing.
        print("skip a breached password is refused (Have I Been Pwned is unreachable from here)")
        breach_check = False
    if breach_check:
        status, resp = call("POST", url, {"method": "password", "password": "password123",
                                          "traits": {"email": email}})
        check(status == 400 and any("data breach" in m for m in messages(resp)),
              "a breached password is refused")
        if status == 200:
            # It made an account anyway; use a fresh address for the next step.
            email = f"smoke-{secrets.token_hex(6)}@example.com"

    password = "Smoke-" + secrets.token_urlsafe(18)
    status, resp = call("POST", url, {"method": "password", "password": password,
                                      "traits": {"email": email}})
    check(status == 200 and resp.get("session_token"), "sign-up with a strong password works")
    token = resp.get("session_token")

    if token:
        # Sign in again with the same email and password: a separate check
        # that password sign-in works and gives a session for this account.
        _, login = call("GET", kratos + "/self-service/login/api")
        status, resp = call("POST", kratos + "/self-service/login?flow=" + login["id"],
                            {"method": "password", "identifier": email, "password": password})
        login_token = resp.get("session_token") if status == 200 else None
        check(bool(login_token) and login_token != token, "sign-in with the new password gives a new session")
        if login_token:
            status, who = call("GET", kratos + "/sessions/whoami", token=login_token)
            check(status == 200 and who.get("identity", {}).get("traits", {}).get("email") == email,
                  "the new session belongs to the account")

        _, settings = call("GET", kratos + "/self-service/settings/api", token=token)
        groups = {g for g, _ in nodes(settings)}
        check("totp" in groups, "settings offer an authenticator app (2FA)")
        check("lookup_secret" in groups, "settings offer backup codes")

    _, rec = call("GET", kratos + "/self-service/recovery/api")
    check(("code", "email") in nodes(rec), "password reset uses an emailed code")
    _, ver = call("GET", kratos + "/self-service/verification/api")
    check(("code", "email") in nodes(ver), "email verification uses an emailed code")

    if mailpit:
        found = False
        for _ in range(20):
            _, box = call("GET", mailpit + "/api/v1/search?query=" + urllib.parse.quote("to:" + email))
            if box.get("messages_count", 0) > 0:
                found = "verify" in box["messages"][0]["Subject"].lower()
                break
            time.sleep(1)
        check(found, "the verification email arrives")

    if failures:
        print(f"\n{len(failures)} check(s) failed")
        sys.exit(1)
    print("\nAll Kratos checks passed")


if __name__ == "__main__":
    args = sys.argv[1:]
    flags = {"--no-breach-check", "--require-breach-check"}
    breach = "--no-breach-check" not in args
    require = "--require-breach-check" in args
    urls = [a.rstrip("/") for a in args if a not in flags]
    if len(urls) not in (1, 2) or (require and not breach):
        sys.exit(__doc__)
    main(*urls, breach_check=breach, require_breach_check=require)
