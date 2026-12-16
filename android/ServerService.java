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
        if (lastLog.length() > 16384) lastLog = lastLog.substring(lastLog.length() - 16384);
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        startForegroundCompat();
        SharedPreferences sp = getSharedPreferences(PREFS, Context.MODE_PRIVATE);
        
        if (intent != null && intent.hasExtra(KEY_TREE)) {
            String newTree = intent.getStringExtra(KEY_TREE);
            sp.edit().putString(KEY_TREE, newTree).apply();
            currentTree = newTree;
            logv("SAF tree updated in memory: " + currentTree);
        } else if (currentTree == null) {
            currentTree = sp.getString(KEY_TREE, null);
        }

        currentToken = sp.getString(KEY_TOKEN, null);
        if (currentToken == null) {
            currentToken = java.util.UUID.randomUUID().toString();
            sp.edit().putString(KEY_TOKEN, currentToken).apply();
        }

        if (process == null) {
            startServer();
        }
        return START_STICKY;
    }

    private void startForegroundCompat() {
        Notification.Builder b;
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel ch = new NotificationChannel(CHANNEL_ID, "goshell server", NotificationManager.IMPORTANCE_LOW);
            getSystemService(NotificationManager.class).createNotificationChannel(ch);
            b = new Notification.Builder(this, CHANNEL_ID);
        } else {
            b = new Notification.Builder(this);
        }
        b.setContentTitle("goshell").setContentText("Server running").setSmallIcon(android.R.drawable.stat_sys_download_done).setOngoing(true);
        if (Build.VERSION.SDK_INT >= 29) {
            startForeground(NOTIFICATION_ID, b.build(), ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC);
        } else {
            startForeground(NOTIFICATION_ID, b.build());
        }
    }

    private void startServer() {
        try {
            File soFile = new File(getApplicationInfo().nativeLibraryDir, "libgoshell-server.so");
            if (!soFile.exists()) { logv("missing .so: " + soFile.getAbsolutePath()); return; }
            soFile.setExecutable(true);

            // ВСЕГДА используем safblob! Java будет решать, откуда брать файлы.
            File extDir = getExternalFilesDir(null);
            if (extDir == null) extDir = getFilesDir();
            File contentDir = new File(extDir, "content");
            contentDir.mkdirs();

            ProcessBuilder pb = new ProcessBuilder(
                soFile.getAbsolutePath(),
                "-root", contentDir.getAbsolutePath(),
                "-storage-url", "safblob://app/default",
                "-port", String.valueOf(PORT),
                "-log-level", "info",
                "-token", currentToken
            );
            pb.redirectErrorStream(true);
            process = pb.start();
            logv("server started");
            final Process p = process;
            logThread = new Thread(() -> {
                StringBuilder sb = new StringBuilder();
                try (java.io.BufferedReader r = new java.io.BufferedReader(new java.io.InputStreamReader(p.getInputStream()))) {
                    String line;
                    while ((line = r.readLine()) != null) {
                        sb.append(line).append('\n');
                        if (sb.length() > 16384) sb.delete(0, sb.length() - 16384);
                        lastLog = sb.toString();
                    }
                } catch (Exception e) { logv("log reader ended: " + e); }
            }, "srv-log");
            logThread.setDaemon(true);
            logThread.start();

            startSafServer();
        } catch (Exception e) {
            logv("failed to start server: " + e);
        }
    }

    private void startSafServer() throws IOException {
        if (safServer != null) return;
        safServer = new LocalServerSocket(SOCKET_NAME);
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
            try {
            String op = readToken(in, (char) ' ');
            if (op == null) return;
            String relLenStr = readToken(in, (char) ' ');
            if (relLenStr == null) { writeErr(out, "bad request", "no relLen"); return; }
            int relLen;
            try { relLen = Integer.parseInt(relLenStr.trim()); }
            catch (NumberFormatException e) { writeErr(out, "bad request", "relLen"); return; }
            if (relLen < 0 || relLen > 4096) { writeErr(out, "bad request", "relLen range"); return; }
            byte[] relBytes = readNBytes(in, relLen);
            if (relBytes == null) { writeErr(out, "bad request", "short rel"); return; }
            String rel = new String(relBytes, StandardCharsets.UTF_8);

            long off = 0, len = 0;
            if (op.equals("READ") || op.equals("WRITE")) {
                int sep = in.read();   // пробел-разделитель после rel
                if (sep != ' ') { writeErr(out, "bad request", "sep after rel"); return; }
                String offStr = readToken(in, (char) ' ');
                String lenStr = readToken(in, (char) '\n');
                if (offStr == null || lenStr == null) { writeErr(out, "bad request", "no off/len"); return; }
                try { off = Long.parseLong(offStr.trim()); len = Long.parseLong(lenStr.trim()); }
                catch (NumberFormatException e) { writeErr(out, "bad request", "off/len"); return; }
            } else {
                String tail = readToken(in, (char) '\n');
                // tail должен быть пустым (после rel сразу \n)
            }

            if (currentTree == null) {
                handleLocal(out, in, op, rel, off, len);
            } else {
                handleSaf(out, in, op, rel, off, len);
            }
            } catch (IpcException e) {
                writeErr(out, e.code, e.getMessage());
            } catch (Exception e) {
                writeErr(out, "internal", e.toString());
                logv("saf handle failed: " + e);
            }
        } catch (IOException e) {
            logv("saf handle IO failed: " + e);
        }
    }

    private void handleLocal(OutputStream out, InputStream in, String op, String rel, long off, long len) throws IOException {
        File base = new File(getExternalFilesDir(null), "content");
        if (rel.isEmpty() || rel.equals("/")) rel = ""; else if (rel.startsWith("/")) rel = rel.substring(1);
        File f = new File(base, rel);

        switch (op) {
            case "LIST":
                if (!f.exists()) { writeErr(out, "not found", rel); return; }
                File[] files = f.listFiles();
                if (files == null) files = new File[0];
                out.write(("OK " + files.length + "\n").getBytes(StandardCharsets.UTF_8));
                StringBuilder sb = new StringBuilder();
                for (File file : files) {
                    sb.append(file.getName()).append('\t')
                      .append(file.length()).append('\t')
                      .append(file.lastModified() / 1000).append('\t')
                      .append(file.isDirectory() ? '1' : '0').append('\n');
                }
                out.write(sb.toString().getBytes(StandardCharsets.UTF_8));
                out.flush();
                break;
            case "READ":
                if (!f.exists() || f.isDirectory()) { writeErr(out, "not found", rel); return; }
                long fileLen = f.length();
                long start = Math.min(off, fileLen);
                long end = Math.min(start + len, fileLen);
                int n = (int) (end - start);
                byte[] buf = new byte[n];
                try (InputStream is = new java.io.FileInputStream(f)) {
                    is.skip(start);
                    int read = 0;
                    while (read < n) {
                        int r = is.read(buf, read, n - read);
                        if (r <= 0) break;
                        read += r;
                    }
                }
                out.write(("OK " + n + "\n").getBytes(StandardCharsets.UTF_8));
                out.write(buf);
                out.flush();
                break;
            case "WRITE":
                byte[] wbuf = new byte[(int) len];
                int total = 0;
                while (total < len) {
                    int r = in.read(wbuf, total, (int) len - total);
                    if (r <= 0) break;
                    total += r;
                }
                if (total < len) { writeErr(out, "incomplete", "short body"); return; }
                f.getParentFile().mkdirs();
                try (FileOutputStream fos = new FileOutputStream(f)) {
                    fos.write(wbuf);
                }
                out.write("OK 0\n".getBytes(StandardCharsets.UTF_8));
                out.flush();
                break;
            case "ATTR":
                if (!f.exists()) { writeErr(out, "not found", rel); return; }
                out.write(("OK " + f.length() + " " + (f.lastModified() / 1000) + " " + (f.isDirectory() ? '1' : '0') + "\n").getBytes(StandardCharsets.UTF_8));
                out.flush();
                break;
            default:
                writeErr(out, "unsupported", op);
        }
    }

    static class IpcException extends Exception {
        final String code;
        IpcException(String code, String msg) { super(msg); this.code = code; }
    }

    private void handleSaf(OutputStream out, InputStream in, String op, String rel, long off, long len) throws IOException, IpcException {
        Uri tree = Uri.parse(currentTree);
        switch (op) {
            case "LIST": handleList(out, tree, rel); break;
            case "ATTR": handleAttr(out, tree, rel); break;
            case "READ":
                handleRead(out, tree, rel, off, len); break;
            case "WRITE":
                handleWrite(out, tree, rel, len, in); break;
            default: writeErr(out, "unsupported", op);
        }
    }

    private static String readToken(InputStream in, char delim) throws IOException {
        StringBuilder sb = new StringBuilder();
        int c;
        while ((c = in.read()) != -1) {
            if (c == delim) return sb.toString();
            sb.append((char) c);
        }
        return sb.length() == 0 ? null : sb.toString();
    }

    private static byte[] readNBytes(InputStream in, int n) throws IOException {
        byte[] buf = new byte[n];
        int off = 0;
        while (off < n) {
            int r = in.read(buf, off, n - off);
            if (r <= 0) return null;
            off += r;
        }
        return buf;
    }

    private static void writeErr(OutputStream out, String code, String msg) throws IOException {
        String line = msg == null || msg.isEmpty() ? ("ERR " + code) : ("ERR " + code + " " + msg);
        out.write((line + "\n").getBytes(StandardCharsets.UTF_8));
        out.flush();
    }

    private Uri docUriForRel(Uri tree, String rel) throws IOException, IpcException {
        if (rel == null || rel.isEmpty()) return DocumentsContract.buildDocumentUriUsingTree(tree, DocumentsContract.getTreeDocumentId(tree));
        String[] segs = rel.split("/");
        Uri cur = DocumentsContract.buildDocumentUriUsingTree(tree, DocumentsContract.getTreeDocumentId(tree));
        for (String seg : segs) {
            if (seg.isEmpty()) continue;
            String childId = findChildId(cur, seg);
            if (childId == null) throw new IpcException("not found", seg);
            cur = DocumentsContract.buildDocumentUriUsingTree(tree, childId);
        }
        return cur;
    }

    private String findChildId(Uri parentDocUri, String name) {
        String parentId = DocumentsContract.getDocumentId(parentDocUri);
        Uri children = DocumentsContract.buildChildDocumentsUriUsingTree(Uri.parse(currentTree), parentId);
        String[] proj = { DocumentsContract.Document.COLUMN_DOCUMENT_ID, DocumentsContract.Document.COLUMN_DISPLAY_NAME };
        try (Cursor c = getContentResolver().query(children, proj, null, null, null)) {
            if (c == null) return null;
            while (c.moveToNext()) {
                if (name.equals(c.getString(1))) return c.getString(0);
            }
        }
        return null;
    }

    private void handleList(OutputStream out, Uri tree, String rel) throws IOException, IpcException {
        Uri dirUri = docUriForRel(tree, rel);
        String dirId = DocumentsContract.getDocumentId(dirUri);
        Uri children = DocumentsContract.buildChildDocumentsUriUsingTree(tree, dirId);
        String[] proj = { DocumentsContract.Document.COLUMN_DISPLAY_NAME, DocumentsContract.Document.COLUMN_SIZE, DocumentsContract.Document.COLUMN_LAST_MODIFIED, DocumentsContract.Document.COLUMN_MIME_TYPE };
        StringBuilder sb = new StringBuilder(); int n = 0;
        try (Cursor c = getContentResolver().query(children, proj, null, null, null)) {
            if (c == null) { writeErr(out, "not found", rel); return; }
            while (c.moveToNext()) {
                boolean isDir = DocumentsContract.Document.MIME_TYPE_DIR.equals(c.getString(3));
                sb.append(c.getString(0)).append('\t').append(c.isNull(1) ? 0 : c.getLong(1)).append('\t').append(c.isNull(2) ? 0 : c.getLong(2) / 1000L).append('\t').append(isDir ? '1' : '0').append('\n');
                n++;
            }
        }
        out.write(("OK " + n + "\n").getBytes(StandardCharsets.UTF_8));
        out.write(sb.toString().getBytes(StandardCharsets.UTF_8));
        out.flush();
    }

    private void handleAttr(OutputStream out, Uri tree, String rel) throws IOException, IpcException {
        Uri docUri = docUriForRel(tree, rel);
        String[] proj = { DocumentsContract.Document.COLUMN_SIZE, DocumentsContract.Document.COLUMN_LAST_MODIFIED, DocumentsContract.Document.COLUMN_MIME_TYPE };
        try (Cursor c = getContentResolver().query(docUri, proj, null, null, null)) {
            if (c == null || !c.moveToFirst()) { writeErr(out, "not found", rel); return; }
            boolean isDir = DocumentsContract.Document.MIME_TYPE_DIR.equals(c.getString(2));
            out.write(("OK " + (c.isNull(0) ? 0 : c.getLong(0)) + " " + (c.isNull(1) ? 0 : c.getLong(1) / 1000L) + " " + (isDir ? '1' : '0') + "\n").getBytes(StandardCharsets.UTF_8));
            out.flush();
        }
    }

    private void handleRead(OutputStream out, Uri tree, String rel, long off, long len) throws IOException, IpcException {
        Uri docUri = docUriForRel(tree, rel);
        byte[] buf = new byte[(int) Math.min(len, 256 * 1024)]; int total = 0;
        try (InputStream in = getContentResolver().openInputStream(docUri)) {
            if (in == null) { writeErr(out, "not found", rel); return; }
            long skipped = 0;
            while (skipped < off) { long s = in.skip(off - skipped); if (s <= 0) break; skipped += s; }
            int want = (int) Math.min(len, buf.length);
            while (total < want) { int n = in.read(buf, total, want - total); if (n <= 0) break; total += n; }
        }
        out.write(("OK " + total + "\n").getBytes(StandardCharsets.UTF_8));
        if (total > 0) out.write(buf, 0, total);
        out.flush();
    }

    private static byte[] readExact(InputStream body, long len) throws IOException {
        int n = (int) len;
        byte[] all = new byte[n];
        int total = 0;
        while (total < n) {
            int r = body.read(all, total, n - total);
            if (r <= 0) break;
            total += r;
        }
        if (total < n) return null;   // incomplete
        return all;
    }

    private void handleWrite(OutputStream out, Uri tree, String rel, long len, InputStream body) throws IOException, IpcException {
        byte[] all = readExact(body, len);
        if (all == null) { writeErr(out, "incomplete", "short body"); return; }
        Uri docUri = docUriForRel(tree, rel);
        try (OutputStream os = getContentResolver().openOutputStream(docUri, "wt")) {
            if (os == null) { writeErr(out, "cannot open for write", rel); return; }
            os.write(all);
        }
        out.write("OK 0\n".getBytes(StandardCharsets.UTF_8));
        out.flush();
    }

    @Override
    public void onDestroy() {
        if (process != null) process.destroy();
        if (safServer != null) try { safServer.close(); } catch (IOException ignored) {}
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) { return null; }
}
