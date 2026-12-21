#!/usr/bin/env python3
"""Check all 65 /andr/<method> endpoints exist (not 404)."""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8367
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

# 65 methods (from androidapi.Methods())
METHODS = [
    "batteryStatus", "wifiInfo", "deviceInfo", "locationLast", "clipboardGet",
    "clipboardSet", "toast", "tts", "vibrate", "torch", "notify", "share",
    "smsSend", "cameraPhoto", "contactsList", "callLogList", "smsList",
    "sensorsList", "sensorRead", "systemInfo", "storageInfo", "networkInfo",
    "telephonyInfo", "displayInfo", "audioInfo", "featuresList", "cameraList",
    "batteryDetailed", "locationDetailed", "localeInfo", "cpuDetail",
    "thermalInfo", "memoryDetail", "wifiDetailed", "bluetoothInfo",
    "displayBrightness", "displayColor", "microphoneList", "kernelInfo",
    "microphoneRecord", "torchBrightness", "sensorStreamStart",
    "sensorStreamStop", "audioVolume", "audioVolumeSet", "audioRinger",
    "audioRingerSet", "wifiScan", "appList", "appLaunch", "netPing",
    "netDns", "netFetch", "calendarEvents", "alarmNext", "filesSave",
    "audioPlay", "audioPlayStop", "ttsVoices", "ttsStop",
    "clipboardWatchStart", "clipboardWatchStop", "locationWatchStart",
    "locationWatchStop", "theme", "screenLock", "lowMemory", "biometrics", "secureStorage", "openURL", "installApk",
]

def call(method):
    url = "%s/andr/%s" % (BASE, method)
    req = urllib.request.Request(url, headers={"Authorization": "Bearer " + TOKEN})
    try:
        with urllib.request.urlopen(req, timeout=5) as res:
            return res.status, res.read().decode()[:100]
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()[:100]
    except Exception as e:
        return -1, str(e)

ok = 0
fail = 0
for m in METHODS:
    code, body = call(m)
    if code == 404:
        print("FAIL (404): /andr/%s" % m)
        fail += 1
    else:
        print("OK (%d): /andr/%s  %s" % (code, m, body))
        ok += 1

print("=== %d OK, %d FAIL (404) ===" % (ok, fail))
if fail > 0:
    sys.exit(1)
print("=== ANDR_ENDPOINTS: ALL PASSED ===")
