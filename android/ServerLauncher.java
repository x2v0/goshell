package com.x2v0.goshell;

import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.webkit.WebView;
import java.io.IOException;
import java.net.Socket;

public class ServerLauncher {
    public static void start(Context ctx) {
        Intent svc = new Intent(ctx, ServerService.class);
        if (Build.VERSION.SDK_INT >= 26) {
            ctx.startForegroundService(svc);
        } else {
            ctx.startService(svc);
        }
    }

    public static void waitForServer(final WebView webView, final String url, final long timeoutMs) {
        new Thread(() -> {
            long start = System.currentTimeMillis();
            boolean ok = false;
            while (System.currentTimeMillis() - start < timeoutMs) {
                try (Socket s = new Socket("127.0.0.1", ServerService.PORT)) {
                    ok = true;
                    break;
                } catch (IOException ignored) {
                    try { Thread.sleep(200); } catch (InterruptedException e) { return; }
                }
            }
            final boolean finalOk = ok;
            webView.post(() -> {
                if (finalOk) webView.loadUrl(url);
                else webView.loadData("<h1>Server did not start</h1>", "text/html", "utf-8");
            });
        }).start();
    }
}
