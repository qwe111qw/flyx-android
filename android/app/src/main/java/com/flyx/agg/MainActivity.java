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
import java.net.InetSocketAddress;
import java.net.Proxy;
import java.net.Socket;
import java.net.DatagramSocket;
import java.net.DatagramPacket;
import java.net.URLEncoder;
import java.net.URL;
import org.json.JSONArray;
import org.json.JSONObject;
import core.Core;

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
        private String httpGet(String url) throws Exception {
            HttpURLConnection conn = (HttpURLConnection) new URL(url).openConnection();
            try {
                conn.setRequestProperty("User-Agent", "clash-verge/v1.6.0");
                conn.setConnectTimeout(15000);
                conn.setReadTimeout(30000);
                BufferedReader br = new BufferedReader(new InputStreamReader(conn.getInputStream(), "UTF-8"));
                StringBuilder sb = new StringBuilder();
                String line;
                while ((line = br.readLine()) != null) sb.append(line).append('\n');
                br.close();
                return sb.toString();
            } finally { conn.disconnect(); }
        }

        @JavascriptInterface
        public String importSub(String url) {
            try {
                String cfg = httpGet(url.trim());
                if (!cfg.contains("proxies:")) return "ERR:订阅不是 Clash 配置";
                prefs.edit().putString("config", cfg).putString("url", url.trim()).apply();
                return Core.parseNodes(cfg);
            } catch (Exception e) {
                return "ERR:导入失败: " + e.getMessage();
            }
        }

        @JavascriptInterface
        public String nodes() {
            return Core.parseNodes(prefs.getString("config", ""));
        }

        @JavascriptInterface
        public String subs() { return prefs.getString("subs", "[]"); }

        @JavascriptInterface
        public String saveSub(String name, String url) {
            try {
                JSONArray arr = new JSONArray(prefs.getString("subs", "[]"));
                for (int i = 0; i < arr.length(); i++) {
                    if (arr.getJSONObject(i).getString("url").equals(url)) {
                        arr.getJSONObject(i).put("name", name);
                        prefs.edit().putString("subs", arr.toString()).apply();
                        return arr.toString();
                    }
                }
                JSONObject o = new JSONObject();
                o.put("name", name);
                o.put("url", url);
                arr.put(o);
                prefs.edit().putString("subs", arr.toString()).apply();
                return arr.toString();
            } catch (Exception e) { return "ERR:保存失败"; }
        }

        @JavascriptInterface
        public String delSub(String url) {
            try {
                JSONArray arr = new JSONArray(prefs.getString("subs", "[]"));
                JSONArray out = new JSONArray();
                for (int i = 0; i < arr.length(); i++) {
                    if (!arr.getJSONObject(i).getString("url").equals(url)) out.put(arr.getJSONObject(i));
                }
                prefs.edit().putString("subs", out.toString()).apply();
                return out.toString();
            } catch (Exception e) { return "[]"; }
        }

        @JavascriptInterface
        public String setNode(String name) { prefs.edit().putString("node", name).apply(); return name; }

        @JavascriptInterface
        public String node() { return prefs.getString("node", ""); }

        @JavascriptInterface
        public String connect() {
            try {
                java.io.File f = new java.io.File(getFilesDir(), "vpn.log");
                f.delete();
                FlyxVpnService.logBuf.setLength(0);
            } catch (Exception ignored) {}
            if (prefs.getString("config", "").isEmpty()) return "ERR:请先导入订阅";
            String node = prefs.getString("node", "");
            if (node.isEmpty()) return "ERR:请先选择节点";
            Intent i = VpnService.prepare(MainActivity.this);
            if (i != null) { startActivityForResult(i, 1); return "CONSENT"; }
            startVpn();
            return "OK";
        }

        @JavascriptInterface
        public String disconnect() {
            FlyxVpnService.stopNow();
            stopService(new Intent(MainActivity.this, FlyxVpnService.class));
            return "OK";
        }

        @JavascriptInterface
        public String exitIp() {
            HttpURLConnection conn = null;
            try {
                java.net.Proxy p = new java.net.Proxy(Proxy.Type.HTTP, new InetSocketAddress("127.0.0.1", 7899));
                conn = (HttpURLConnection) new URL("https://api-ipv4.ip.sb/ip").openConnection(p);
                conn.setConnectTimeout(8000);
                conn.setReadTimeout(8000);
                conn.setRequestProperty("User-Agent", "Mozilla/5.0");
                BufferedReader br = new BufferedReader(new InputStreamReader(conn.getInputStream(), "UTF-8"));
                String line = br.readLine();
                br.close();
                return line != null ? line.trim() : "ERR:空响应";
            } catch (Exception e) {
                return "ERR:" + e.getMessage();
            } finally { if (conn != null) conn.disconnect(); }
        }

        @JavascriptInterface
        public String ping(String host, int port) {
            long t = System.currentTimeMillis();
            try (Socket s = new Socket()) {
                s.connect(new InetSocketAddress(host, port), 3000);
                return "" + (System.currentTimeMillis() - t);
            } catch (Exception e) {
                return "-1";
            }
        }

        @JavascriptInterface
        public String udpPing(String host, int port) {
            try (DatagramSocket s = new DatagramSocket()) {
                s.setSoTimeout(1500);
                byte[] out = new byte[]{0, 0, 0, 1};
                s.send(new DatagramPacket(out, out.length, new InetSocketAddress(host, port)));
                byte[] buf = new byte[64];
                long t = System.currentTimeMillis();
                s.receive(new DatagramPacket(buf, buf.length));
                return "" + (System.currentTimeMillis() - t);
            } catch (Exception e) {
                return "-1";
            }
        }

        // real node delay via mihomo Clash API (works for all protocols incl. UDP/QUIC)
        @JavascriptInterface
        public String delay(String name) {
            HttpURLConnection conn = null;
            try {
                String enc = URLEncoder.encode(name, "UTF-8").replace("+", "%20");
                conn = (HttpURLConnection) new URL("http://127.0.0.1:9090/proxies/" + enc + "/delay?timeout=5000&url=http://www.gstatic.com/generate_204").openConnection();
                conn.setConnectTimeout(6000);
                conn.setReadTimeout(6000);
                if (conn.getResponseCode() != 200) return "-1";
                BufferedReader br = new BufferedReader(new InputStreamReader(conn.getInputStream(), "UTF-8"));
                StringBuilder sb = new StringBuilder();
                String line;
                while ((line = br.readLine()) != null) sb.append(line);
                br.close();
                org.json.JSONObject o = new org.json.JSONObject(sb.toString());
                return "" + o.optInt("delay", -1);
            } catch (Exception e) {
                return "-1";
            } finally { if (conn != null) conn.disconnect(); }
        }

        @JavascriptInterface
        public String testNode(String name, String host, int port, String type) {
            String d = delay(name);
            if (!d.equals("-1") && !d.equals("0")) return d;
            String t = (type == null ? "" : type.toLowerCase());
            if (t.contains("hysteria") || t.contains("tuic")) return udpPing(host, port);
            return ping(host, port);
        }

        @JavascriptInterface
        public String log() {
            try {
                java.io.File f = new java.io.File(getFilesDir(), "vpn.log");
                if (!f.exists()) return FlyxVpnService.logBuf.toString();
                java.io.FileInputStream in = new java.io.FileInputStream(f);
                byte[] b = new byte[(int) Math.min(f.length(), 4000)];
                int n = in.read(b);
                in.close();
                return new String(b, 0, Math.max(n, 0), "UTF-8");
            } catch (Exception e) {
                return FlyxVpnService.logBuf.toString();
            }
        }

        @JavascriptInterface
        public String status() {
            if (FlyxVpnService.connected) return "1";
            String e = FlyxVpnService.lastError;
            if (e != null && !e.isEmpty()) return "E:" + e;
            return "0";
        }
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req == 1 && res == RESULT_OK) startVpn();
    }

    private void startVpn() {
        Intent svc = new Intent(this, FlyxVpnService.class);
        svc.putExtra("config", prefs.getString("config", ""));
        svc.putExtra("node", prefs.getString("node", ""));
        startService(svc);
    }
}
