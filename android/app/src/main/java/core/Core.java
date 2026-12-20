package core;
public abstract class Core {
    static {
        go.Seq.touch();
        _init();
    }
    private Core() {}
    public static native void _init();
    public static native String parseNodes(String config);
    public static native void start(String config, String node, long fd, String home);
    public static native void stop();
    public static native void touch();
    public static native String version();
}
