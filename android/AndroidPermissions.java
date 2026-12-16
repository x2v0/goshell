package dev.mtapi;

import android.app.Activity;
import android.content.pm.PackageManager;
import android.os.Build;
import java.util.ArrayList;
import java.util.List;

/** Runtime permissions (18+ dangerous) — из mtapi MainActivity.requestAllPermissions. */
public final class AndroidPermissions {
    private AndroidPermissions() {}

    public static void requestAll(Activity activity) {
        if (Build.VERSION.SDK_INT < 23) return;
        List<String> toRequest = new ArrayList<>();
        String[] all = {
            "android.permission.CAMERA",
            "android.permission.RECORD_AUDIO",
            "android.permission.READ_CONTACTS",
            "android.permission.WRITE_CONTACTS",
            "android.permission.READ_CALL_LOG",
            "android.permission.WRITE_CALL_LOG",
            "android.permission.READ_SMS",
            "android.permission.SEND_SMS",
            "android.permission.RECEIVE_SMS",
            "android.permission.READ_CALENDAR",
            "android.permission.WRITE_CALENDAR",
            "android.permission.ACCESS_FINE_LOCATION",
            "android.permission.ACCESS_COARSE_LOCATION",
            "android.permission.READ_PHONE_STATE",
            "android.permission.READ_PHONE_NUMBERS",
            "android.permission.CALL_PHONE",
            "android.permission.BODY_SENSORS",
            "android.permission.READ_EXTERNAL_STORAGE",
        };
        for (String p : all) {
            if (activity.checkSelfPermission(p) != PackageManager.PERMISSION_GRANTED) {
                toRequest.add(p);
            }
        }
        if (Build.VERSION.SDK_INT >= 33 &&
            activity.checkSelfPermission("android.permission.POST_NOTIFICATIONS") != PackageManager.PERMISSION_GRANTED) {
            toRequest.add("android.permission.POST_NOTIFICATIONS");
        }
        if (Build.VERSION.SDK_INT >= 31) {
            if (activity.checkSelfPermission("android.permission.BLUETOOTH_CONNECT") != PackageManager.PERMISSION_GRANTED)
                toRequest.add("android.permission.BLUETOOTH_CONNECT");
            if (activity.checkSelfPermission("android.permission.BLUETOOTH_SCAN") != PackageManager.PERMISSION_GRANTED)
                toRequest.add("android.permission.BLUETOOTH_SCAN");
        }
        if (Build.VERSION.SDK_INT < 29 &&
            activity.checkSelfPermission("android.permission.WRITE_EXTERNAL_STORAGE") != PackageManager.PERMISSION_GRANTED) {
            toRequest.add("android.permission.WRITE_EXTERNAL_STORAGE");
        }
        if (!toRequest.isEmpty()) {
            try {
                activity.requestPermissions(toRequest.toArray(new String[0]), 1001);
            } catch (Throwable t) {
                android.util.Log.e("goshell", "requestPermissions failed: " + t);
            }
        }
    }
}
