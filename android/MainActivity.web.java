package com.x2v0.goshell;

import android.os.Bundle;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

public class MainActivity extends BaseMainActivity {
    private WebView webView;
    private static final String URL = "http://127.0.0.1:" + ServerService.PORT + "/";

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        webView = new WebView(this);
        WebSettings s = webView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        webView.setWebViewClient(new WebViewClient());
        setContentView(webView);

        ServerLauncher.start(this);
        ServerLauncher.waitForServer(webView, URL, 15000);
    }
}
