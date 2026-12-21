package com.flyx.agg;

public final class FxpNative {
    static { System.loadLibrary("flyx_fxp"); }
    private FxpNative() {}
    public static native int start(int socksPort, String protocol, String server, String psk, String security, String sni);
    public static native void stop();
}
