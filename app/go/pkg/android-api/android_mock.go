//go:build !android

package androidapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// API — мок для хоста (Linux/Termux): фейковые данные, без Java.
type API struct{}

func New() *API                     { return &API{} }
func NewWith(io.Reader, io.Writer) *API { return &API{} }
func (a *API) Start(ctx context.Context) {}

func (a *API) Call(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	switch method {
	case "batteryStatus":
		return json.RawMessage(`{"percentage":77,"charging":false}`), nil
	case "wifiInfo":
		return json.RawMessage(`{"ssid":"mock","rssi":-50}`), nil
	case "deviceInfo":
		return json.RawMessage(`{"model":"mock","sdk":34}`), nil
	case "systemInfo":
		return json.RawMessage(`{"android":"14","brand":"mock"}`), nil
	case "featuresList":
		return json.RawMessage(`["wifi","battery"]`), nil
	case "contactsList", "smsList", "callLogList", "appList", "sensorsList":
		return json.RawMessage(`[]`), nil
	case "toast", "vibrate", "torch", "clipboardSet", "notify", "share", "smsSend":
		return nil, nil
	case "theme":
		return json.RawMessage(`{"theme":"dark"}`), nil
	case "screenLock":
		return json.RawMessage(`{"locked":false}`), nil
	case "lowMemory":
		return json.RawMessage(`{"low":false}`), nil
	case "biometrics":
		return json.RawMessage(`{"available":false,"types":[]}`), nil
	case "secureStorage":
		return json.RawMessage(`{"value":null}`), nil
	case "openURL":
		return json.RawMessage(`{"opened":true}`), nil
	default:
		return nil, fmt.Errorf("android-api: mock: unknown method: %s", method)
	}
}

// Methods — 65 методов (тот же список, что в android_api.go).
func Methods() []string {
	return methodsList
}

var methodsList = []string{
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
}
