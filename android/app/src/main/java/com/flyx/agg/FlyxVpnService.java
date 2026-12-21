package com.flyx.agg;

import android.content.Intent;
import android.net.VpnService;
import android.os.ParcelFileDescriptor;
import core.Core;
import org.json.JSONArray;
import org.json.JSONObject;
import java.util.List;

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
    private static final String CHANNEL_ID = "flyx_vpn";
    private static final int NOTIFY_ID = 0x4658;
    private static FlyxVpnService instance;
    private ParcelFileDescriptor tun;
    private AggClient aggClient;
    private boolean coreStarted = false;
    private boolean fxpStarted = false;

    @Override public void onCreate() { super.onCreate(); instance = this; }

    private android.app.Notification buildNotification(String text) {
        Intent open = new Intent(this, MainActivity.class);
        open.setFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        android.app.PendingIntent pi = android.app.PendingIntent.getActivity(this, 0, open,
                android.app.PendingIntent.FLAG_UPDATE_CURRENT | android.app.PendingIntent.FLAG_IMMUTABLE);
        return new android.app.Notification.Builder(this, CHANNEL_ID)
                .setSmallIcon(android.R.drawable.ic_lock_lock)
                .setContentTitle("FlyxAgg VPN")
                .setContentText(text)
                .setContentIntent(pi)
                .setOngoing(true)
                .setOnlyAlertOnce(true)
                .build();
    }

    private void ensureChannel() {
        android.app.NotificationManager nm = (android.app.NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        if (nm != null && nm.getNotificationChannel(CHANNEL_ID) == null) {
            android.app.NotificationChannel ch = new android.app.NotificationChannel(
                    CHANNEL_ID, "VPN 状态", android.app.NotificationManager.IMPORTANCE_LOW);
            ch.setShowBadge(false);
            nm.createNotificationChannel(ch);
        }
    }

    // 前台服务防止切到浏览器后系统回收 VPN 进程（否则流量会直接回落到底层网络）
    private void startForegroundSafe(String text) {
        try {
            ensureChannel();
            startForeground(NOTIFY_ID, buildNotification(text));
        } catch (Throwable e) {
            log("startForeground failed: " + e);
        }
    }

    private void notifyStatus(String text) {
        try {
            android.app.NotificationManager nm = (android.app.NotificationManager) getSystemService(NOTIFICATION_SERVICE);
            if (nm != null) nm.notify(NOTIFY_ID, buildNotification(text));
        } catch (Throwable ignored) {}
    }

    private void teardownCore() {
        connected = false;
        if (aggClient != null) {
            try { aggClient.stop(); } catch (Exception ignored) {}
            aggClient = null;
        }
        if (coreStarted) {
            coreStarted = false;
            try { Core.stop(); } catch (Exception ignored) {}
        }
        if (fxpStarted) {
            fxpStarted = false;
            try { FxpNative.stop(); } catch (Throwable ignored) {}
        }
        try { if (tun != null) tun.close(); } catch (Exception ignored) {}
        tun = null;
    }

    public static void stopNow() {
        FlyxVpnService svc = instance;
        if (svc != null) svc.shutdown();
    }

    private void shutdown() {
        teardownCore();
        log("vpn shutdown");
        try {
            java.io.File f = new java.io.File(getFilesDir(), "vpn.log");
            java.io.FileOutputStream out = new java.io.FileOutputStream(f, true);
            out.write((System.currentTimeMillis() % 100000 + " vpn shutdown\n").getBytes("UTF-8"));
            out.close();
        } catch (Exception ignored) {}
        try { stopForeground(STOP_FOREGROUND_REMOVE); } catch (Throwable ignored) {}
        stopSelf();
    }

    private static String fxpConfig() {
        return "mixed-port: 7899\n" +
                "allow-lan: false\n" +
                "mode: rule\n" +
                "log-level: warning\n" +
                "external-controller: 127.0.0.1:9090\n" +
                "proxies:\n" +
                "  - name: FLYX_FXP\n" +
                "    type: socks5\n" +
                "    server: 127.0.0.1\n" +
                "    port: 11080\n" +
                "    udp: true\n" +
                "proxy-groups:\n" +
                "  - name: PROXY\n" +
                "    type: select\n" +
                "    proxies:\n" +
                "      - FLYX_FXP\n" +
                "rules:\n" +
                "  - MATCH,PROXY\n";
    }

    @Override public int onStartCommand(Intent intent, int flags, int id) {
        lastError = "";
        if (connected) teardownCore();
        final String config = intent != null ? intent.getStringExtra("config") : null;
        final String node = intent != null ? intent.getStringExtra("node") : "";
        final String fxp = intent != null ? intent.getStringExtra("fxp") : "";
        final boolean aggOn = getSharedPreferences("flyx", MODE_PRIVATE).getBoolean("aggEnabled", false);
        if (config == null || config.isEmpty() || node == null || node.isEmpty()) return START_NOT_STICKY;
        startForegroundSafe("正在连接…");
        // 建立 TUN 与启动内核可能耗时（加载 GeoIP 等），放到后台线程避免阻塞主线程
        new Thread(new Runnable() {
            @Override public void run() {
                try {
                    String useConfig = config;
                    String useNode = node;
                    boolean isFxp = fxp != null && !fxp.isEmpty();
                    if (isFxp) {
                        JSONObject f = new JSONObject(fxp);
                        String fproto = f.optString("protocol", "fxp");
                        String fserver = f.optString("server", "");
                        int fport = f.optInt("port", 0);
                        String fpsk = f.optString("psk", "");
                        String fsec = f.optString("security", "none");
                        String fsni = f.optString("sni", "");
                        if (fserver.isEmpty() || fport <= 0 || fpsk.isEmpty()) {
                            throw new Exception("FXP 节点配置缺少服务器/端口/PSK");
                        }
                        int rc = FxpNative.start(11080, fproto, fserver + ":" + fport, fpsk, fsec, fsni);
                        if (rc != 0) throw new Exception("FXP 桥启动失败");
                        fxpStarted = true;
                        useConfig = fxpConfig();
                        useNode = "FLYX_FXP";
                        log("FXP bridge started protocol=" + fproto + " server=" + fserver + ":" + fport);
                    } else if (aggOn) {
                        String groupsStr = getSharedPreferences("flyx", MODE_PRIVATE).getString("aggGroups", "[]");
                        JSONArray groups = new JSONArray(groupsStr);
                        if (groups.length() > 0) {
                            JSONObject group = groups.optJSONObject(0);
                            if (group != null) {
                                List<String> entries = AggConfig.entries(group);
                                if (!entries.isEmpty()) {
                                    aggClient = new AggClient(entries.toArray(new String[0]), group.optString("token", ""));
                                    int aggPort = aggClient.start();
                                    AggConfig.Result built = AggConfig.build(useConfig, group, aggPort);
                                    if (built != null) {
                                        useConfig = built.config;
                                        useNode = built.node;
                                        log("FLYXAGG aggregate config node=" + useNode + " localPort=" + aggPort + " entries=" + entries.size());
                                    } else {
                                        aggClient.stop(); aggClient = null;
                                    }
                                }
                            }
                        }
                    }
                    final String finalConfig = useConfig;
                    final String finalNode = useNode;
                    log("starting vpn, node=" + finalNode);
                    logFile(FlyxVpnService.this, "starting vpn, node=" + finalNode);
                    Builder b = new Builder()
                        .setSession("FlyxAgg")
                        .addAddress("10.0.0.2", 32)
                        .addAddress("fd00::2", 128)
                        .addRoute("0.0.0.0", 0)
                        .addRoute("::", 0)
                        .addDnsServer("10.0.0.3")
                        .addDnsServer("fd00::3")
                        .setMtu(9000);
                    // 本应用自身（mihomo + tun2socks）的套接字不走 VPN，避免回环
                    try { b.addDisallowedApplication(getPackageName()); } catch (Exception e) {}
                    tun = b.establish();
                    log("establish done, tun=" + (tun != null));
                    logFile(FlyxVpnService.this, "establish done, tun=" + (tun != null));
                    if (tun == null) {
                        lastError = "VpnService.establish() 返回 null（VPN 权限被拒绝？）";
                        try { stopForeground(STOP_FOREGROUND_REMOVE); } catch (Throwable ignored) {}
                        stopSelf();
                        return;
                    }
                    // TUN fd 所有权移交给 Go 的 tun2socks 层，由 Go 在关闭时 close(fd)
                    int tunFd = tun.detachFd();
                    tun = null;
                    log("calling Core.start (tun2socks fd=" + tunFd + ") configLen=" + finalConfig.length());
                    logFile(FlyxVpnService.this, "calling Core.start tun2socks fd=" + tunFd);
                    Core.start(finalConfig, finalNode, tunFd, getFilesDir().getAbsolutePath() + "/mihomo");
                    log("Core.start returned (tun2socks)");
                    logFile(FlyxVpnService.this, "Core.start returned (tun2socks)");
                    coreStarted = true;
                    connected = true;
                    notifyStatus("已连接 · " + finalNode);
                } catch (Throwable e) {
                    connected = false;
                    lastError = e.toString();
                    log("Core.start failed: " + e);
                    logFile(FlyxVpnService.this, "Core.start failed: " + e);
                    android.util.Log.e("FlyxAgg", "vpn start failed", e);
                    teardownCore();
                    stopSelf();
                }
            }
        }).start();
        return START_STICKY;
    }

    @Override public void onRevoke() {
        shutdown();
    }

    @Override public void onDestroy() {
        teardownCore();
        try { stopForeground(STOP_FOREGROUND_REMOVE); } catch (Throwable ignored) {}
        if (instance == this) instance = null;
        super.onDestroy();
    }
}
