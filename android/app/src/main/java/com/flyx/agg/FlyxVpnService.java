package com.flyx.agg;

import android.content.Intent;
import android.net.VpnService;
import android.os.ParcelFileDescriptor;
import java.util.Map;
import mobile.Mobile;

/** VPN 服务：建立 TUN 并把 fd 交给 mihomo 内核。 */
public class FlyxVpnService extends VpnService {
    public static volatile boolean connected = false;
    private ParcelFileDescriptor tun;

    @Override public int onStartCommand(Intent intent, int flags, int id) {
        String config = intent != null ? intent.getStringExtra("config") : null;
        if (config == null || config.isEmpty()) return START_NOT_STICKY;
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
            int fd = tun.getFd();
            Mobile.start(config, fd, getFilesDir().getAbsolutePath() + "/mihomo");
            connected = true;
        } catch (Exception e) {
            connected = false;
            try { if (tun != null) tun.close(); } catch (Exception ignored) {}
            stopSelf();
        }
        return START_STICKY;
    }

    @Override public void onDestroy() {
        connected = false;
        try { Mobile.stop(); } catch (Exception ignored) {}
        try { if (tun != null) tun.close(); } catch (Exception ignored) {}
        super.onDestroy();
    }
}
