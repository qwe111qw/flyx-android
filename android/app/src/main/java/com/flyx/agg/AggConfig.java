package com.flyx.agg;

import org.json.JSONArray;
import org.json.JSONObject;
import java.util.*;

/** Builds the Android Clash config that chains the original aggregate node through FLYXAGG. */
public final class AggConfig {
    public static final class Result {
        public final String config;
        public final String node;
        Result(String c, String n) { config = c; node = n; }
    }

    public static List<String> entries(JSONObject group) {
        List<String> out = new ArrayList<>();
        JSONArray arr = group.optJSONArray("entries");
        int port = group.optInt("port", 0);
        if (arr == null || port <= 0) return out;
        for (int i = 0; i < arr.length(); i++) {
            JSONObject e = arr.optJSONObject(i);
            if (e == null) continue;
            String ip = e.optString("ip", "").trim();
            if (!ip.isEmpty()) out.add(ip + ":" + port);
        }
        return out;
    }

    private static String clean(String v) {
        v = v == null ? "" : v.trim();
        if (v.length() >= 2 && ((v.startsWith("\"") && v.endsWith("\"")) || (v.startsWith("'") && v.endsWith("'")))) {
            v = v.substring(1, v.length() - 1);
        }
        return v;
    }

    private static String value(String line) {
        int i = line.indexOf(':');
        return i < 0 ? "" : clean(line.substring(i + 1));
    }

    private static String yamlQuote(String s) {
        return "\"" + s.replace("\\", "\\\\").replace("\"", "\\\"") + "\"";
    }

    /** Returns null when the group lacks valid landing/entry data. */
    public static Result build(String raw, JSONObject group, int localPort) {
        JSONObject landing = group.optJSONObject("landing");
        String domain = group.optString("domain", "");
        int port = group.optInt("port", 0);
        String token = group.optString("token", "");
        if (raw == null || raw.isEmpty() || landing == null || domain.isEmpty() || port <= 0 || token.isEmpty()) return null;
        String host = landing.optString("host", "");
        int landPort = landing.optInt("port", 0);
        String protocol = landing.optString("protocol", "").toLowerCase();
        JSONObject settings = landing.optJSONObject("settings");
        if (host.isEmpty() || landPort <= 0 || settings == null || !(protocol.equals("shadowsocks") || protocol.equals("ss"))) return null;
        String cipher = settings.optString("method", settings.optString("cipher", ""));
        String password = settings.optString("password", "");
        if (cipher.isEmpty() || password.isEmpty()) return null;

        String[] lines = raw.split("\n", -1);
        String originalName = null;
        boolean inProxies = false;
        for (int i = 0; i < lines.length; i++) {
            String t = lines[i].trim();
            if (!inProxies) { if (t.equals("proxies:")) inProxies = true; continue; }
            if (t.equals("proxy-groups:") || t.equals("rules:") || t.equals("rule-providers:")) break;
            if (t.startsWith("- name:")) {
                String name = value(t);
                String srv = "", typ = ""; int prt = 0;
                int j = i + 1;
                for (; j < lines.length; j++) {
                    String l = lines[j].trim();
                    if (l.startsWith("- name:") || l.equals("proxy-groups:") || l.equals("rules:")) break;
                    if (l.startsWith("server:")) srv = value(l);
                    else if (l.startsWith("type:")) typ = value(l).toLowerCase();
                    else if (l.startsWith("port:")) try { prt = Integer.parseInt(value(l)); } catch (Exception ignored) {}
                }
                if ((typ.equals("ss") || typ.equals("shadowsocks")) && srv.equalsIgnoreCase(domain) && prt == port) {
                    originalName = name;
                    // Rewrite only this proxy block in place.
                    for (int k = i + 1; k < j; k++) {
                        String l = lines[k].trim();
                        if (l.startsWith("server:")) lines[k] = "    server: " + host;
                        else if (l.startsWith("port:")) lines[k] = "    port: " + landPort;
                        else if (l.startsWith("cipher:")) lines[k] = "    cipher: " + cipher;
                        else if (l.startsWith("password:")) lines[k] = "    password: " + yamlQuote(password);
                    }
                    boolean hasDialer = false;
                    for (int k = i + 1; k < j; k++) if (lines[k].trim().startsWith("dialer-proxy:")) hasDialer = true;
                    if (!hasDialer) {
                        // insert before block end
                        List<String> tmp = new ArrayList<>();
                        tmp.addAll(Arrays.asList(lines).subList(0, j));
                        tmp.add("    dialer-proxy: FLYXAGG");
                        tmp.addAll(Arrays.asList(lines).subList(j, lines.length));
                        lines = tmp.toArray(new String[0]);
                    }
                    break;
                }
                i = j - 1;
            }
        }
        if (originalName == null) originalName = "AGG_LANDING";

        List<String> out = new ArrayList<>();
        boolean inserted = false;
        for (String line : lines) {
            out.add(line);
            if (!inserted && line.trim().equals("proxies:")) {
                out.add("  - name: FLYXAGG");
                out.add("    type: socks5");
                out.add("    server: 127.0.0.1");
                out.add("    port: " + localPort);
                out.add("    udp: true");
                if ("AGG_LANDING".equals(originalName)) {
                    out.add("  - name: AGG_LANDING");
                    out.add("    type: ss");
                    out.add("    server: " + host);
                    out.add("    port: " + landPort);
                    out.add("    cipher: " + cipher);
                    out.add("    password: " + yamlQuote(password));
                    out.add("    dialer-proxy: FLYXAGG");
                }
                inserted = true;
            }
        }
        return new Result(String.join("\n", out), originalName);
    }
}
