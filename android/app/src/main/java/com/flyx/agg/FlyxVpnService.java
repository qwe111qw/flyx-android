package com.flyx.agg;

import android.content.Intent;
import android.net.VpnService;
import android.os.ParcelFileDescriptor;
import java.io.FileInputStream;
import java.io.FileOutputStream;

/** VPN 骨架：建立 TUN 并接管流量（内核转发部分待接入）。 */
public class FlyxVpnService extends VpnService {
    private ParcelFileDescriptor tun;
    @Override public int onStartCommand(Intent intent, int flags, int id) {
        try {
            Builder b = new Builder()
                .setSession("FlyxAgg")
                .addAddress("10.0.0.2", 32)
                .addDnsServer("223.5.5.5")
                .addRoute("0.0.0.0", 0);
            tun = b.establish();
            if (tun == null) return START_STICKY;
            new Thread(() -> pump()).start();
        } catch (Exception e) { }
        return START_STICKY;
    }
    private void pump() {
        try {
            FileInputStream in = new FileInputStream(tun.getFileDescriptor());
            FileOutputStream out = new FileOutputStream(tun.getFileDescriptor());
            byte[] buf = new byte[32767];
            while (true) { int n = in.read(buf); if (n <= 0) break; out.write(buf, 0, n); }
        } catch (Exception e) { }
    }
    @Override public void onDestroy() {
        try { if (tun != null) tun.close(); } catch (Exception e) {}
        super.onDestroy();
    }
}
