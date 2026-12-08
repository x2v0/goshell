package com.x2v0.goshell;

import android.content.SharedPreferences;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.view.Gravity;
import android.widget.TextView;

public class MainActivity extends BaseMainActivity {
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        TextView tv = new TextView(this);
        tv.setTextSize(14f);
        tv.setGravity(Gravity.CENTER);
        tv.setPadding(32, 32, 32, 32);
        tv.setTextIsSelectable(true); // Позволяет выделить и скопировать токен
        tv.setText("goshell server running headless...\n\nLoading token...");

        setContentView(tv);

        ServerLauncher.start(this);

        // Ждем 1 секунду, чтобы сервис успел сгенерировать токен
        new Handler(Looper.getMainLooper()).postDelayed(() -> {
            SharedPreferences sp = getSharedPreferences(ServerService.PREFS, MODE_PRIVATE);
            String token = sp.getString(ServerService.KEY_TOKEN, "not generated");
            String tree = sp.getString(ServerService.KEY_TREE, "none (Read-Only default)");

            String text = "goshell server running headless...\n\n" +
                    "API Token:\n" + token + "\n\n" +
                    "SAF Tree:\n" + tree + "\n\n" +
                    "Curl example:\n" +
                    "curl -H \"Authorization: Bearer " + token + "\" http://127.0.0.1:8333/api/options";
            tv.setText(text);
        }, 1000);
    }
}
