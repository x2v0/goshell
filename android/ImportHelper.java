package com.x2v0.goshell;

import android.app.Activity;
import android.content.ClipData;
import android.content.Context;
import android.content.Intent;
import android.database.Cursor;
import android.net.Uri;
import android.provider.OpenableColumns;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;

// ImportHelper copies user-selected content:// URIs into the app's
// private files dir (getExternalFilesDir("content")). Zero external
// permissions: ACTION_OPEN_DOCUMENT and ACTION_SEND grant transient
// read access via the system picker / share sheet.
public final class ImportHelper {

    public static final int REQ_IMPORT = 43;

    private ImportHelper() {}

    public static void pick(Activity act) {
        Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        i.addCategory(Intent.CATEGORY_OPENABLE);
        i.setType("text/*");
        i.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
        act.startActivityForResult(i, REQ_IMPORT);
    }

    public static File contentDir(Context ctx) {
        File d = new File(ctx.getExternalFilesDir(null), "content");
        if (!d.exists()) d.mkdirs();
        return d;
    }

    public static String displayName(Context ctx, Uri uri) {
        String name = null;
        try (Cursor c = ctx.getContentResolver().query(uri, null, null, null, null)) {
            if (c != null && c.moveToFirst()) {
                int idx = c.getColumnIndex(OpenableColumns.DISPLAY_NAME);
                if (idx >= 0) name = c.getString(idx);
            }
        } catch (Exception ignored) {
        }
        if (name == null || name.isEmpty()) {
            String seg = uri.getLastPathSegment();
            name = (seg != null) ? seg : "imported.md";
        }
        return name;
    }

    public static File uniqueTarget(File dir, String name) {
        File f = new File(dir, name);
        if (!f.exists()) return f;
        int dot = name.lastIndexOf('.');
        String base = (dot > 0) ? name.substring(0, dot) : name;
        String ext = (dot > 0) ? name.substring(dot) : "";
        int n = 1;
        while (true) {
            File cand = new File(dir, base + " (" + n + ")" + ext);
            if (!cand.exists()) return cand;
            n++;
        }
    }

    public static int importUri(Context ctx, Uri uri) {
        if (uri == null) return 0;
        File contentDir = contentDir(ctx);
        String name = displayName(ctx, uri);
        File out = uniqueTarget(contentDir, name);
        try (InputStream in = ctx.getContentResolver().openInputStream(uri);
             FileOutputStream os = new FileOutputStream(out)) {
            if (in == null) return 0;
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) > 0) os.write(buf, 0, n);
            return 1;
        } catch (Exception e) {
            android.util.Log.w("{{APP}}", "import failed: " + uri, e);
            return 0;
        }
    }

    public static int handleActivityResult(Activity act, int requestCode, int resultCode, Intent data) {
        if (requestCode != REQ_IMPORT) return -1;
        if (resultCode != Activity.RESULT_OK || data == null) return 0;
        int count = 0;
        ClipData clip = data.getClipData();
        if (clip != null) {
            for (int i = 0; i < clip.getItemCount(); i++) {
                count += importUri(act, clip.getItemAt(i).getUri());
            }
        } else if (data.getData() != null) {
            count += importUri(act, data.getData());
        }
        return count;
    }

    public static int handleSendIntent(Context ctx, Intent intent) {
        if (intent == null || !Intent.ACTION_SEND.equals(intent.getAction())) return 0;
        Uri u = intent.getParcelableExtra(Intent.EXTRA_STREAM);
        if (u == null) return 0;
        return importUri(ctx, u);
    }
}
