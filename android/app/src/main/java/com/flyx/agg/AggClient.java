package com.flyx.agg;

import java.io.*;
import java.net.*;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.security.SecureRandom;
import java.util.*;
import java.util.concurrent.*;

/** Local SOCKS5 client that splits one TCP flow across FLYXAGG entries. */
public final class AggClient {
    private final String[] entries;
    private final String token;
    private ServerSocket server;
    private Thread acceptThread;
    private volatile boolean running;

    public AggClient(String[] entries, String token) {
        this.entries = entries;
        this.token = token;
    }

    public int start() throws IOException {
        server = new ServerSocket(0, 32, InetAddress.getByName("127.0.0.1"));
        running = true;
        acceptThread = new Thread(() -> {
            while (running) {
                try {
                    Socket s = server.accept();
                    new Thread(() -> handle(s)).start();
                } catch (Exception e) { if (!running) return; }
            }
        }, "agg-accept");
        acceptThread.start();
        return server.getLocalPort();
    }

    public void stop() {
        running = false;
        try { if (server != null) server.close(); } catch (Exception ignored) {}
        server = null;
    }

    private static void writeAll(OutputStream out, byte[] data) throws IOException {
        out.write(data);
        out.flush();
    }

    private static byte[] readExact(InputStream in, int n) throws IOException {
        byte[] b = new byte[n];
        int off = 0;
        while (off < n) {
            int r = in.read(b, off, n - off);
            if (r < 0) throw new EOFException();
            off += r;
        }
        return b;
    }

    private static byte[] handshake(byte[] session, int index, int count, String target, String token) throws IOException {
        ByteArrayOutputStream b = new ByteArrayOutputStream();
        b.write("FLYXAGG1".getBytes("UTF-8"));
        b.write(session);
        b.write(index & 0xff);
        b.write(count & 0xff);
        byte[] tb = target.getBytes("UTF-8");
        b.write((tb.length >> 8) & 0xff); b.write(tb.length & 0xff); b.write(tb);
        byte[] kb = token.getBytes("UTF-8");
        b.write((kb.length >> 8) & 0xff); b.write(kb.length & 0xff); b.write(kb);
        return b.toByteArray();
    }

    private static byte[] frame(long seq, byte[] payload) {
        ByteBuffer b = ByteBuffer.allocate(12 + payload.length).order(ByteOrder.BIG_ENDIAN);
        b.putLong(seq); b.putInt(payload.length); b.put(payload);
        return b.array();
    }

    private static byte[] readFrame(InputStream in) throws IOException {
        byte[] head = readExact(in, 12);
        ByteBuffer b = ByteBuffer.wrap(head).order(ByteOrder.BIG_ENDIAN);
        long seq = b.getLong(); int len = b.getInt();
        if (len < 0 || len > 2 * 1024 * 1024) throw new IOException("bad frame");
        return new byte[]{(byte)(seq >>> 56),(byte)(seq >>> 48),(byte)(seq >>> 40),(byte)(seq >>> 32),(byte)(seq >>> 24),(byte)(seq >>> 16),(byte)(seq >>> 8),(byte)seq};
    }

    private void handle(Socket local) {
        try {
            local.setTcpNoDelay(true);
            InputStream lin = new BufferedInputStream(local.getInputStream());
            OutputStream lout = new BufferedOutputStream(local.getOutputStream());
            byte[] head = readExact(lin, 2);
            int nm = head[1] & 0xff;
            if (nm <= 0) throw new IOException("bad socks greeting");
            readExact(lin, nm);
            writeAll(lout, new byte[]{5, 0});
            byte[] req = readExact(lin, 4);
            if (req[0] != 5 || req[1] != 1) throw new IOException("only CONNECT");
            String host;
            if (req[3] == 1) { byte[] x = readExact(lin, 4); host = InetAddress.getByAddress(x).getHostAddress(); }
            else if (req[3] == 3) { int l = readExact(lin, 1)[0] & 0xff; host = new String(readExact(lin, l), "UTF-8"); }
            else if (req[3] == 4) { byte[] x = readExact(lin, 16); host = InetAddress.getByAddress(x).getHostAddress(); }
            else throw new IOException("bad atyp");
            byte[] pb = readExact(lin, 2);
            int port = ((pb[0] & 0xff) << 8) | (pb[1] & 0xff);
            String target = host + ":" + port;

            byte[] sid = new byte[16];
            new SecureRandom().nextBytes(sid);
            List<Socket> ups = new ArrayList<>();
            OutputStream[] outs = new OutputStream[entries.length];
            for (int i = 0; i < entries.length; i++) {
                String[] hp = entries[i].split(":");
                Socket up = new Socket();
                up.connect(new InetSocketAddress(hp[0], Integer.parseInt(hp[1])), 10000);
                up.setTcpNoDelay(true);
                ups.add(up);
                outs[i] = up.getOutputStream();
                writeAll(outs[i], handshake(sid, i, entries.length, target, token));
            }
            writeAll(lout, new byte[]{5, 0, 0, 1, 0, 0, 0, 0, 0, 0});

            final InputStream localIn = lin;
            final OutputStream localOut = lout;
            final TreeMap<Long, byte[]> pending = new TreeMap<>();
            final long[] next = {0};
            final Object lock = new Object();
            for (int i = 0; i < ups.size(); i++) {
                final Socket up = ups.get(i);
                new Thread(() -> {
                    try {
                        InputStream in = new BufferedInputStream(up.getInputStream());
                        while (true) {
                            byte[] hb = readExact(in, 12);
                            ByteBuffer bb = ByteBuffer.wrap(hb).order(ByteOrder.BIG_ENDIAN);
                            long seq = bb.getLong(); int len = bb.getInt();
                            if (len < 0 || len > 2 * 1024 * 1024) throw new IOException("bad frame");
                            byte[] payload = readExact(in, len);
                            synchronized (lock) {
                                pending.put(seq, payload);
                                while (pending.containsKey(next[0])) {
                                    byte[] out = pending.remove(next[0]);
                                    next[0]++;
                                    localOut.write(out);
                                }
                                localOut.flush();
                            }
                        }
                    } catch (Exception ignored) {
                        try { local.close(); } catch (Exception ignored2) {}
                    }
                }, "agg-up-read").start();
            }
            long seq = 0;
            int rr = 0;
            while (true) {
                byte[] lane = new byte[32 * 1024];
                int n = lin.read(lane);
                if (n <= 0) break;
                byte[] payload = Arrays.copyOf(lane, n);
                int idx = rr++ % outs.length;
                synchronized (outs[idx]) { writeAll(outs[idx], frame(seq++, payload)); }
            }
            for (Socket up : ups) try { up.close(); } catch (Exception ignored) {}
        } catch (Exception ignored) {
        } finally {
            try { local.close(); } catch (Exception ignored) {}
        }
    }
}
