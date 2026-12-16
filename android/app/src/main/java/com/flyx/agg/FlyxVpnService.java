package com.flyx.agg;

import android.content.Intent;
import android.net.VpnService;
import android.os.ParcelFileDescriptor;
import core.Core;

public class FlyxVpnService extends VpnService {
    public static volatile boolean connected = false;
    public static volatile String lastError = "";
    private static FlyxVpnService instance;
    private ParcelFileDescriptor tun;
    private boolean coreStarted = false;

    @Override public void onCreate() { super.onCreate(); instance = this; }

    public static void stopNow() {
        FlyxVpnService svc = instance;
        if (svc != null) svc.shutdown();
    }

    private void shutdown() {
        connected = false;
        if (coreStarted) {
            coreStarted = false;
            try { Core.stop(); } catch (Exception ignored) {}
        }
        try { if (tun != null) tun.close(); } catch (Exception ignored) {}
        tun = null;
        stopSelf();
    }

    @Override public int onStartCommand(Intent intent, int flags, int id) {
        lastError = "";
        if (connected) shutdown();
        String config = intent != null ? intent.getStringExtra("config") : null;
        String node = intent != null ? intent.getStringExtra("node") : "";
        if (config == null || config.isEmpty() || node == null || node.isEmpty()) return START_NOT_STICKY;
        try {
            Builder b = new Builder()
                .setSession("FlyxAgg")
                .addAddress("10.0.0.2", 32)
                .addDnsServer("223.5.5.5")
                .addRoute("0.0.0.0", 0)
                .setMtu(9000);
            try { b.addDisallowedApplication(getPackageName()); } catch (Exception e) {}
            tun = b.establish();
            if (tun == null) return START_NOT_STICKY;
            Core.start(config, node, tun.detachFd(), getFilesDir().getAbsolutePath() + "/mihomo");
            coreStarted = true;
            connected = true;
        } catch (Throwable e) {
            connected = false;
            lastError = e.toString();
            android.util.Log.e("FlyxAgg", "vpn start failed", e);
            try { Core.stop(); } catch (Throwable ignored) {}
            try { if (tun != null) tun.close(); } catch (Throwable ignored) {}
            stopSelf();
        }
        return START_STICKY;
    }

    @Override public void onDestroy() {
        connected = false;
        if (coreStarted) { coreStarted = false; try { Core.stop(); } catch (Exception ignored) {} }
        try { if (tun != null) tun.close(); } catch (Exception ignored) {}
        if (instance == this) instance = null;
        super.onDestroy();
    }
}
