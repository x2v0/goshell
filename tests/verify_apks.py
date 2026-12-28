#!/usr/bin/env python3
"""Verify 7 goshell APKs via `wta inspect --json`.

Checks:
  - versionCode == 5, versionName == '0.3.0' (all 7)
  - apkSha256 non-empty (all 7)
  - base.apk: 0 jniLibs
  - goRO/goROF/goRW/webRO/webRW/sick: exactly 1 jniLib, 6 UNIQUE sha256
    (proves wta embedded different server binaries per build tag)

Hipp-style: exit 1 on any mismatch. Used by `make verify` and CI/agent-proof.
"""
import json
import os
import subprocess
import sys

WTA = os.environ.get("WTA", "wta")
APKS = [
    "build/base.apk",
    "build/goRO.apk",
    "build/goROF.apk",
    "build/goRW.apk",
    "build/webRO.apk",
    "build/webRW.apk",
    "build/sick.apk",
]
VERSION_CODE = 5
VERSION_NAME = "0.3.0"
WITH_LIB = {"build/goRO.apk", "build/goROF.apk", "build/goRW.apk", "build/webRO.apk", "build/webRW.apk", "build/sick.apk"}


def inspect(apk):
    r = subprocess.run([WTA, "inspect", apk, "--json"],
                       capture_output=True, text=True)
    if r.returncode != 0:
        raise SystemExit(f"VERIFY FAIL: {apk}: wta inspect: {r.stderr.strip()}")
    return json.loads(r.stdout)


def main():
    errors = []
    lib_hashes = {}

    for apk in APKS:
        if not os.path.exists(apk):
            errors.append(f"{apk}: not found (run 'make all' first)")
            continue
        d = inspect(apk)

        if d["versionCode"] != VERSION_CODE:
            errors.append(f"{apk}: versionCode={d['versionCode']} != {VERSION_CODE}")
        if d["versionName"] != VERSION_NAME:
            errors.append(f"{apk}: versionName={d['versionName']!r} != {VERSION_NAME!r}")
        if not d.get("apkSha256"):
            errors.append(f"{apk}: apkSha256 empty")

        libs = d.get("jniLibs") or []
        if apk in WITH_LIB:
            if len(libs) != 1:
                errors.append(f"{apk}: expected 1 jniLib, got {len(libs)}")
            else:
                lib_hashes.setdefault(libs[0]["sha256"], []).append(apk)
        else:
            if libs:
                errors.append(f"{apk}: expected 0 jniLibs, got {len(libs)}")

    if len(lib_hashes) != len(WITH_LIB):
        errors.append(
            f"expected {len(WITH_LIB)} unique jniLibs sha256, got {len(lib_hashes)}"
        )
        for h, apks in lib_hashes.items():
            if len(apks) > 1:
                errors.append(f"  SHARED sha256 {h[:16]}...: {apks}")

    if errors:
        print("VERIFY FAIL:")
        for e in errors:
            print("  -", e)
        sys.exit(1)

    print(f"VERIFY OK: {len(APKS)} APK, versions {VERSION_NAME}/{VERSION_CODE}, "
          f"{len(lib_hashes)} unique jniLibs")
    for h, apks in sorted(lib_hashes.items()):
        print(f"  {h[:16]}...  {apks[0]}")


if __name__ == "__main__":
    main()
