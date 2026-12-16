package com.flyx.agg;

import android.app.Activity;
import android.content.Intent;
import android.content.SharedPreferences;
import android.net.VpnService;
import android.os.Bundle;
import android.webkit.JavascriptInterface;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.URL;

public class MainActivity extends Activity {
    private WebView web;
    private SharedPreferences prefs;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        prefs = getSharedPreferences("flyx", MODE_PRIVATE);
        web = new WebView(this);
        web.getSettings().setJavaScriptEnabled(true);
        web.getSettings().setDomStorageEnabled(true);
        web.addJavascriptInterface(new Bridge(), "flyx");
        web.setWebViewClient(new WebViewClient());
        setContentView(web);
        web.loadUrl("file:///android_asset/index.html");
    }

    class Bridge {
        @JavascriptInterface
        public String importSub(String url) {
            HttpURLConnection conn = null;
            try {
                conn = (HttpURLConnection) new URL(url).openConnection();
                conn.setRequestProperty("User-Agent", "clash-verge/v1.6.0");
                conn.setConnectTimeout(15000);
                conn.setReadTimeout(30000);
                BufferedReader br = new BufferedReader(new InputStreamReader(conn.getInputStream(), "UTF-8"));
                StringBuilder sb = new StringBuilder();
                String line;
                while ((line = br.readLine()) != null) sb.append(line).append('\n');
                br.close();
                String cfg = sb.toString();
                if (!cfg.contains("proxies:")) return "订阅不是 Clash 配置";
                prefs.edit().putString("config", cfg).putString("url", url).apply();
                return "OK";
            } catch (Exception e) {
                return "导入失败: " + e.getMessage();
            } finally { if (conn != null) conn.disconnect(); }
        }

        @JavascriptInterface
        public String hasConfig() { return prefs.getString("config", "").isEmpty() ? "0" : "1"; }

        @JavascriptInterface
        public String connect() {
            String cfg = prefs.getString("config", "");
            if (cfg.isEmpty()) return "请先导入订阅";
            Intent i = VpnService.prepare(MainActivity.this);
            if (i != null) { startActivityForResult(i, 1); return "WAIT_CONSENT"; }
            startVpn();
            return "OK";
        }

        @JavascriptInterface
        public String disconnect() {
            stopService(new Intent(MainActivity.this, FlyxVpnService.class));
            return "OK";
        }

        @JavascriptInterface
        public String status() {
            return FlyxVpnService.connected ? "1" : "0";
        }
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req == 1 && res == RESULT_OK) startVpn();
    }

    private void startVpn() {
        Intent svc = new Intent(this, FlyxVpnService.class);
        svc.putExtra("config", prefs.getString("config", ""));
        startService(svc);
    }
}
