package com.x2v0.goshell;

import android.os.Bundle;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.TextView;
import android.content.Intent;

public class MainActivity extends BaseMainActivity {
    private WebView webView;
    private static final String URL = "http://127.0.0.1:" + ServerService.PORT + "/";

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        FrameLayout root = new FrameLayout(this);

        webView = new WebView(this);
        WebSettings s = webView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        webView.setWebViewClient(new WebViewClient());
        webView.addJavascriptInterface(new ShellBridge(), "AndroidShell");
        
        root.addView(webView, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT));

        // Кнопка Import (как в старом goRO)
        TextView btnImport = new TextView(this);
        btnImport.setText("⬇ Import");
        btnImport.setTextColor(0xFFFFFFFF);
        btnImport.setTextSize(14f);
        btnImport.setPadding(28, 18, 28, 18);
        btnImport.setBackgroundColor(0x88000000);
        btnImport.setOnClickListener(v -> ImportHelper.pick(this));

        FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
                Gravity.BOTTOM | Gravity.END);
        lp.setMargins(24, 24, 24, 100);
        root.addView(btnImport, lp);

        setContentView(root);

        ServerLauncher.start(this);
        ServerLauncher.waitForServer(webView, URL, 15000);
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        int n = ImportHelper.handleActivityResult(this, requestCode, resultCode, data);
        if (n > 0) {
            if (webView != null) webView.post(() -> webView.reload());
        }

        // Сервер больше не перезапускается. Просто убираем спиннер в WebView.
        if (requestCode == REQ_SAF_TREE) {
            if (webView != null) {
                webView.post(() -> webView.evaluateJavascript(
                    "document.getElementById('saf-spinner').style.display='none';" +
                    "document.getElementById('btn-pick-saf').disabled=false;" +
                    "document.getElementById('btn-pick-saf').innerText='✅ SAF Folder Selected';",
                    null
                ));
            }
        }
    }

    public class ShellBridge {
        @android.webkit.JavascriptInterface
        public void chooseSafFolder() {
            runOnUiThread(() -> MainActivity.this.chooseSafFolder());
        }
        @android.webkit.JavascriptInterface
        public String getSafFolder() {
            return getSharedPreferences(ServerService.PREFS, MODE_PRIVATE)
                .getString(ServerService.KEY_TREE, "");
        }
    }

}
