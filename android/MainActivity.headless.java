package com.x2v0.goshell;

import android.os.Bundle;
import android.widget.TextView;
import android.view.Gravity;

public class MainActivity extends BaseMainActivity {
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        TextView tv = new TextView(this);
        tv.setText("goshell server running headless...");
        tv.setTextSize(18f);
        tv.setGravity(Gravity.CENTER);
        setContentView(tv);

        ServerLauncher.start(this);
    }
}
