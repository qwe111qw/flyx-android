package com.flyx.agg;

import android.content.Intent;
import android.net.VpnService;
import android.os.ParcelFileDescriptor;
import core.Core;

public class FlyxVpnService extends VpnService {
    public static volatile boolean connected = false;
    public static volatile String lastError = "";
    public static final StringBuffer logBuf = new StringBuffer();
    public static void log(String line) {
        synchronized (logBuf) {
            logBuf.append(System.currentTimeMillis() % 100000).append(" ").append(line).append("\n");
            if (logBuf.length() > 4000) logBuf.delete(0, logBuf.length() - 4000);
        }
        android.util.Log.i("FlyxAgg", line);
    }

    private static void logFile(android.content.Context ctx, String line) {
        try {
            java.io.File f = new java.io.File(ctx.getFilesDir(), "vpn.log");
            java.io.FileOutputStream out = new java.io.FileOutputStream(f, true);
            out.write((System.currentTimeMillis() % 100000 + " " + line + "\n").getBytes("UTF-8"));
            out.close();
        } catch (Exception ignored) {}
    }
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
        log("vpn shutdown");
        try {
            java.io.File f = new java.io.File(getFilesDir(), "vpn.log");
            java.io.FileOutputStream out = new java.io.FileOutputStream(f, true);
            out.write((System.currentTimeMillis() % 100000 + " vpn shutdown\n").getBytes("UTF-8"));
            out.close();
        } catch (Exception ignored) {}
        stopSelf();
    }

    @Override public int onStartCommand(Intent intent, int flags, int id) {
        lastError = "";
        if (connected) shutdown();
        final String config = intent != null ? intent.getStringExtra("config") : null;
        final String node = intent != null ? intent.getStringExtra("node") : "";
        if (config == null || config.isEmpty() || node == null || node.isEmpty()) return START_NOT_STICKY;
        // 建立 TUN 与启动内核可能耗时（加载 GeoIP 等），放到后台线程避免阻塞主线程
        new Thread(new Runnable() {
            @Override public void run() {
                try {
                    log("starting vpn, node=" + node);
                    logFile(FlyxVpnService.this, "starting vpn, node=" + node);
                    Builder b = new Builder()
                        .setSession("FlyxAgg")
                        .addAddress("10.0.0.2", 32)
                        .addDnsServer("223.5.5.5")
                        .addRoute("0.0.0.0", 0)
                        .setMtu(9000);
                    try { b.addDisallowedApplication(getPackageName()); } catch (Exception e) {}
                    // TUN 模式，不设置 HTTP 代理
                    tun = b.establish();
                    log("establish done, tun=" + (tun != null));
                    logFile(FlyxVpnService.this, "establish done, tun=" + (tun != null));
                    if (tun == null) { lastError = "VpnService.establish() 返回 null（VPN 权限被拒绝？）"; return; }
                    int fd = tun.getFd();
                    log("calling Core.start (tun fd=" + fd + ") configLen=" + config.length());
                    logFile(FlyxVpnService.this, "calling Core.start tun fd=" + fd + " len=" + config.length());
                    Core.start(config, node, fd, getFilesDir().getAbsolutePath() + "/mihomo");
                    log("Core.start returned (tun mode)");
                    logFile(FlyxVpnService.this, "Core.start returned");
                    coreStarted = true;
                    connected = true;
                } catch (Throwable e) {
                    connected = false;
                    lastError = e.toString();
                    log("Core.start failed: " + e);
                    logFile(FlyxVpnService.this, "Core.start failed: " + e);
                    android.util.Log.e("FlyxAgg", "vpn start failed", e);
                    try { Core.stop(); } catch (Throwable ignored) {}
                    try { if (tun != null) tun.close(); } catch (Throwable ignored) {}
                    stopSelf();
                }
            }
        }).start();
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
