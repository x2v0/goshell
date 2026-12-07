package com.x2v0.goshell;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.ContentResolver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.ServiceInfo;
import android.database.Cursor;
import android.net.LocalServerSocket;
import android.net.LocalSocket;
import android.net.Uri;
import android.os.Build;
import android.os.IBinder;
import android.provider.DocumentsContract;
import android.util.Log;

import java.io.BufferedInputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;

public class ServerService extends Service {
    private static final String TAG = "goshell-server";
    private static final String CHANNEL_ID = "goshell-server";
    private static final int NOTIFICATION_ID = 1;
    public static final int PORT = 8333;
    private static final String SOCKET_NAME = "@goshell-saf";
    public static final String PREFS = "goshell";
    public static final String KEY_TREE = "saf_tree";
    public static final String KEY_TOKEN = "api_token";

    private Process process;
    private LocalServerSocket safServer;
    private Thread safThread;
    private volatile String currentTree;
    private volatile String currentToken;
    private Thread logThread;
    public static volatile String lastLog = "";

    private void logv(String msg) {
        Log.i(TAG, msg);
        lastLog += msg + "\n";
        if (lastLog.length() > 16384) {
            lastLog = lastLog.substring(lastLog.length() - 16384);
        }
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        startForegroundCompat();
        String newTree = null;
        if (intent != null) {
            newTree = intent.getStringExtra(KEY_TREE);
        }
        SharedPreferences sp = getSharedPreferences(PREFS, Context.MODE_PRIVATE);
        if (newTree == null) {
            newTree = sp.getString(KEY_TREE, null);
        }
        if (newTree != null) {
            sp.edit().putString(KEY_TREE, newTree).apply();
        }
        
        // Token generation
        currentToken = sp.getString(KEY_TOKEN, null);
        if (currentToken == null) {
            currentToken = java.util.UUID.randomUUID().toString();
            sp.edit().putString(KEY_TOKEN, currentToken).apply();
        }

        boolean treeChanged = (newTree == null && currentTree != null)
                || (newTree != null && !newTree.equals(currentTree));
        if (process == null || treeChanged) {
            stopServer();
            currentTree = newTree;
            startServer();
        }
        return START_STICKY;
    }

    private void startForegroundCompat() {
        Notification.Builder b;
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel ch = new NotificationChannel(
                CHANNEL_ID,
                "goshell server",
                NotificationManager.IMPORTANCE_LOW);
            NotificationManager nm = getSystemService(NotificationManager.class);
            nm.createNotificationChannel(ch);
            b = new Notification.Builder(this, CHANNEL_ID);
        } else {
            b = new Notification.Builder(this);
        }
        b.setContentTitle("goshell")
         .setContentText("Local server running on port " + PORT)
         .setSmallIcon(android.R.drawable.stat_sys_download_done)
         .setOngoing(true);
        Notification n = b.build();
        if (Build.VERSION.SDK_INT >= 29) {
            startForeground(NOTIFICATION_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC);
        } else {
            startForeground(NOTIFICATION_ID, n);
        }
    }

    private void startServer() {
        try {
            File soFile = new File(getApplicationInfo().nativeLibraryDir, "libgoshell-server.so");
            if (!soFile.exists()) {
                logv("missing .so: " + soFile.getAbsolutePath());
                return;
            }
            soFile.setExecutable(true);

            ProcessBuilder pb;
            if (currentTree != null) {
                startSafServer();
                String encoded = URLEncoder.encode(currentTree, "UTF-8");
                pb = new ProcessBuilder(
                    soFile.getAbsolutePath(),
                    "-storage-url", "safblob://app/" + encoded,
                    "-port", String.valueOf(PORT),
                    "-log-level", "info",
                    "-token", currentToken
                );
                logv("starting with SAF tree=" + currentTree);
            } else {
                File contentDir = new File(getExternalFilesDir(null), "content");
                if (!contentDir.exists()) {
                    contentDir.mkdirs();
                    extractAssets("content", contentDir);
                }
                pb = new ProcessBuilder(
                    soFile.getAbsolutePath(),
                    "-root", contentDir.getAbsolutePath(),
                    "-port", String.valueOf(PORT),
                    "-log-level", "info",
                    "-token", currentToken
                );
                logv("starting with content dir=" + contentDir);
            }
            pb.redirectErrorStream(true);
            process = pb.start();
            logv("server started pid=" + process.pid());
            final Process p = process;
            logThread = new Thread(() -> {
                StringBuilder sb = new StringBuilder();
                try (java.io.BufferedReader r = new java.io.BufferedReader(
                        new java.io.InputStreamReader(p.getInputStream()))) {
                    String line;
                    while ((line = r.readLine()) != null) {
                        sb.append(line).append('\n');
                        if (sb.length() > 16384) sb.delete(0, sb.length() - 16384);
                        lastLog = sb.toString();
                    }
                } catch (Exception e) {
                    logv("log reader ended: " + e);
                }
            }, "srv-log");
            logThread.setDaemon(true);
            logThread.start();
        } catch (Exception e) {
            logv("failed to start server: " + e);
        }
    }

    private void stopServer() {
        if (logThread != null) {
            logThread.interrupt();
            logThread = null;
        }
        if (process != null) {
            process.destroy();
            try {
                if (!process.waitFor(2, java.util.concurrent.TimeUnit.SECONDS)) {
                    process.destroyForcibly();
                    process.waitFor(2, java.util.concurrent.TimeUnit.SECONDS);
                }
            } catch (InterruptedException ie) {
                Thread.currentThread().interrupt();
            }
            process = null;
        }
        if (safThread != null) {
            safThread.interrupt();
            safThread = null;
        }
        if (safServer != null) {
            try { safServer.close(); } catch (IOException ignored) {}
            safServer = null;
        }
        lastLog = "";
    }

    private void extractAssets(String assetDir, File destDir) {
        try {
            String[] items = getAssets().list(assetDir);
            if (items == null) return;
            for (String item : items) {
                String assetPath = assetDir + "/" + item;
                String[] sub = getAssets().list(assetPath);
                File out = new File(destDir, item);
                if (sub != null && sub.length > 0) {
                    out.mkdirs();
                    extractAssets(assetPath, out);
                } else {
                    try (InputStream in = getAssets().open(assetPath);
                         OutputStream os = new FileOutputStream(out)) {
                        byte[] buf = new byte[8192];
                        int n;
                        while ((n = in.read(buf)) > 0) os.write(buf, 0, n);
                    }
                }
            }
        } catch (Exception e) {
            logv("extractAssets failed: " + e);
        }
    }

    // ---------- SAF bridge (Read-Only) ----------

    private void startSafServer() throws IOException {
        if (safServer != null) return;
        int attempts = 0;
        while (true) {
            try {
                safServer = new LocalServerSocket(SOCKET_NAME);
                break;
            } catch (java.io.IOException e) {
                attempts++;
                if (attempts >= 3) throw e;
                logv("SAF socket bind failed (attempt " + attempts + "), retry in 300ms: " + e.getMessage());
                try {
                    Thread.sleep(300);
                } catch (InterruptedException ie) {
                    Thread.currentThread().interrupt();
                    throw new java.io.IOException("interrupted while waiting for SAF socket", ie);
                }
            }
        }
        safThread = new Thread(() -> {
            while (!Thread.currentThread().isInterrupted()) {
                try {
                    LocalSocket s = safServer.accept();
                    new Thread(() -> safHandle(s), "saf-conn").start();
                } catch (IOException e) {
                    if (Thread.currentThread().isInterrupted()) return;
                    logv("saf accept failed: " + e);
                    return;
                }
            }
        }, "saf-accept");
        safThread.start();
        logv("SAF server listening on " + SOCKET_NAME);
    }

    private void safHandle(LocalSocket s) {
        try (LocalSocket sock = s;
             BufferedInputStream in = new BufferedInputStream(sock.getInputStream());
             OutputStream out = sock.getOutputStream()) {
            String line = readLine(in);
            if (line == null) return;
            String[] parts = line.split(" ");
            if (parts.length < 2) {
                writeErr(out, "bad request");
                return;
            }
            String op = parts[0];
            String rel = parts.length >= 2 ? parts[1] : "";
            Uri tree = Uri.parse(currentTree);
            switch (op) {
                case "LIST":
                    handleList(out, tree, rel);
                    break;
                case "ATTR":
                    handleAttr(out, tree, rel);
                    break;
                case "READ":
                    if (parts.length < 4) {
                        writeErr(out, "bad READ args");
                        return;
                    }
                    long off = Long.parseLong(parts[2]);
                    long len = Long.parseLong(parts[3]);
                    handleRead(out, tree, rel, off, len);
                    break;
                default:
                    writeErr(out, "unknown op " + op);
            }
        } catch (Exception e) {
            logv("saf handle failed: " + e);
        }
    }

    private static String readLine(InputStream in) throws IOException {
        StringBuilder sb = new StringBuilder();
        int c;
        while ((c = in.read()) != -1) {
            if (c == '\n') return sb.toString();
            sb.append((char) c);
        }
        return sb.length() == 0 ? null : sb.toString();
    }

    private static void writeErr(OutputStream out, String msg) throws IOException {
        out.write(("ERR " + msg + "\n").getBytes(StandardCharsets.UTF_8));
        out.flush();
    }

    private Uri docUriForRel(Uri tree, String rel) throws IOException {
        if (rel == null || rel.isEmpty()) {
            return DocumentsContract.buildDocumentUriUsingTree(
                tree, DocumentsContract.getTreeDocumentId(tree));
        }
        String[] segs = rel.split("/");
        Uri cur = DocumentsContract.buildDocumentUriUsingTree(
            tree, DocumentsContract.getTreeDocumentId(tree));
        for (String seg : segs) {
            if (seg.isEmpty()) continue;
            String childId = findChildId(cur, seg);
            if (childId == null) throw new IOException("not found: " + seg);
            cur = DocumentsContract.buildDocumentUriUsingTree(tree, childId);
        }
        return cur;
    }

    private String findChildId(Uri parentDocUri, String name) {
        String parentId = DocumentsContract.getDocumentId(parentDocUri);
        Uri children = DocumentsContract.buildChildDocumentsUriUsingTree(
            Uri.parse(currentTree), parentId);
        ContentResolver cr = getContentResolver();
        String[] proj = {
            DocumentsContract.Document.COLUMN_DOCUMENT_ID,
            DocumentsContract.Document.COLUMN_DISPLAY_NAME,
        };
        try (Cursor c = cr.query(children, proj, null, null, null)) {
            if (c == null) return null;
            while (c.moveToNext()) {
                String dn = c.getString(1);
                if (name.equals(dn)) return c.getString(0);
            }
        }
        return null;
    }

    private void handleList(OutputStream out, Uri tree, String rel) throws IOException {
        Uri dirUri = docUriForRel(tree, rel);
        String dirId = DocumentsContract.getDocumentId(dirUri);
        Uri children = DocumentsContract.buildChildDocumentsUriUsingTree(tree, dirId);
        String[] proj = {
            DocumentsContract.Document.COLUMN_DISPLAY_NAME,
            DocumentsContract.Document.COLUMN_SIZE,
            DocumentsContract.Document.COLUMN_LAST_MODIFIED,
            DocumentsContract.Document.COLUMN_MIME_TYPE,
        };
        StringBuilder sb = new StringBuilder();
        int n = 0;
        ContentResolver cr = getContentResolver();
        try (Cursor c = cr.query(children, proj, null, null, null)) {
            if (c == null) {
                writeErr(out, "not found: " + rel);
                return;
            }
            while (c.moveToNext()) {
                String name = c.getString(0);
                long size = c.isNull(1) ? 0 : c.getLong(1);
                long mt = c.isNull(2) ? 0 : c.getLong(2) / 1000L;
                String mime = c.getString(3);
                boolean isDir = DocumentsContract.Document.MIME_TYPE_DIR.equals(mime);
                sb.append(name).append('\t')
                  .append(size).append('\t')
                  .append(mt).append('\t')
                  .append(isDir ? '1' : '0').append('\n');
                n++;
            }
        }
        out.write(("OK " + n + "\n").getBytes(StandardCharsets.UTF_8));
        out.write(sb.toString().getBytes(StandardCharsets.UTF_8));
        out.flush();
    }

    private void handleAttr(OutputStream out, Uri tree, String rel) throws IOException {
        Uri docUri = docUriForRel(tree, rel);
        ContentResolver cr = getContentResolver();
        String[] proj = {
            DocumentsContract.Document.COLUMN_SIZE,
            DocumentsContract.Document.COLUMN_LAST_MODIFIED,
            DocumentsContract.Document.COLUMN_MIME_TYPE,
        };
        try (Cursor c = cr.query(docUri, proj, null, null, null)) {
            if (c == null || !c.moveToFirst()) {
                writeErr(out, "not found: " + rel);
                return;
            }
            long size = c.isNull(0) ? 0 : c.getLong(0);
            long mt = c.isNull(1) ? 0 : c.getLong(1) / 1000L;
            String mime = c.getString(2);
            boolean isDir = DocumentsContract.Document.MIME_TYPE_DIR.equals(mime);
            out.write(("OK " + size + " " + mt + " " + (isDir ? '1' : '0') + "\n")
                .getBytes(StandardCharsets.UTF_8));
            out.flush();
        }
    }

    private void handleRead(OutputStream out, Uri tree, String rel, long off, long len)
            throws IOException {
        Uri docUri = docUriForRel(tree, rel);
        ContentResolver cr = getContentResolver();
        byte[] buf = new byte[(int) Math.min(len, 256 * 1024)];
        int total = 0;
        try (InputStream in = cr.openInputStream(docUri)) {
            if (in == null) {
                writeErr(out, "not found: " + rel);
                return;
            }
            long skipped = 0;
            while (skipped < off) {
                long s = in.skip(off - skipped);
                if (s <= 0) break;
                skipped += s;
            }
            int want = (int) Math.min(len, buf.length);
            while (total < want) {
                int n = in.read(buf, total, want - total);
                if (n <= 0) break;
                total += n;
            }
        }
        out.write(("OK " + total + "\n").getBytes(StandardCharsets.UTF_8));
        if (total > 0) out.write(buf, 0, total);
        out.flush();
    }

    @Override
    public void onDestroy() {
        stopServer();
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) { return null; }
}
