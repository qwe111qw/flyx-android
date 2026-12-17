package core

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"syscall"
	"time"

	t2score "github.com/xjasonlyu/tun2socks/v2/core"
	"github.com/xjasonlyu/tun2socks/v2/core/device"
	"github.com/xjasonlyu/tun2socks/v2/core/device/fdbased"
	M "github.com/xjasonlyu/tun2socks/v2/metadata"
	"github.com/xjasonlyu/tun2socks/v2/proxy"
	t2stunnel "github.com/xjasonlyu/tun2socks/v2/tunnel"
	"github.com/xjasonlyu/tun2socks/v2/tunnel/statistic"
	gstack "gvisor.dev/gvisor/pkg/tcpip/stack"
)

const (
	// Keep in sync with VpnService.Builder#setMtu in FlyxVpnService.java.
	tunMTU    = 9000
	socksAddr = "127.0.0.1:7899"
	dnsAddr   = "127.0.0.1:1053"
)

var (
	tunDev    device.Device
	tunStack  *gstack.Stack
	tunDialer *t2stunnel.Tunnel
)

// closeFD closes a VpnService TUN fd that Go owns but failed to attach.
func closeFD(fd int) {
	if fd >= 0 {
		_ = syscall.Close(fd)
	}
}

func waitTCP(addr string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = c.Close()
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// startTunLocked takes ownership of fd. On failure it closes fd itself.
func startTunLocked(fd, mtu int, socks, dns string) error {
	socksProxy, err := proxy.NewSocks5(socks, "", "")
	if err != nil {
		closeFD(fd)
		return fmt.Errorf("tun2socks SOCKS 代理无效: %w", err)
	}
	var dialer proxy.Dialer = socksProxy
	if dns != "" {
		// Resolve DNS through mihomo's local fake-ip DNS server: mihomo maps the
		// returned fake IPs back to domains for the SOCKS connections below.
		dialer = &dnsHijackDialer{base: socksProxy, dns: dns}
	}
	tl := t2stunnel.New(dialer, statistic.DefaultManager)
	tl.ProcessAsync()

	dev, err := fdbased.Open(strconv.Itoa(fd), uint32(mtu), 0)
	if err != nil {
		tl.Close()
		closeFD(fd)
		return fmt.Errorf("tun2socks 打开 TUN fd 失败: %w", err)
	}
	st, err := t2score.CreateStack(&t2score.Config{
		LinkEndpoint:     dev,
		TransportHandler: tl,
	})
	if err != nil {
		dev.Close()
		tl.Close()
		return fmt.Errorf("tun2socks 创建协议栈失败: %w", err)
	}
	tunDev, tunStack, tunDialer = dev, st, tl
	return nil
}

// stopTunLocked tears down tun2socks and closes the TUN fd.
func stopTunLocked() {
	if tunStack != nil {
		tunStack.Close()
		tunStack.Wait()
		tunStack = nil
	}
	if tunDev != nil {
		tunDev.Close() // closes the TUN fd
		tunDev = nil
	}
	if tunDialer != nil {
		tunDialer.Close()
		tunDialer = nil
	}
}

// dnsHijackDialer wraps a SOCKS5 dialer and redirects TCP/UDP port 53 to the
// local mihomo DNS server. The forged source address keeps tun2socks'
// symmetric-NAT check (which compares the response source with the original
// destination) satisfied.
type dnsHijackDialer struct {
	base proxy.Dialer
	dns  string
}

func (d *dnsHijackDialer) DialContext(ctx context.Context, metadata *M.Metadata) (net.Conn, error) {
	if metadata.DstPort == 53 {
		nd := &net.Dialer{Timeout: 5 * time.Second}
		return nd.DialContext(ctx, "tcp", d.dns)
	}
	return d.base.DialContext(ctx, metadata)
}

func (d *dnsHijackDialer) DialUDP(metadata *M.Metadata) (net.PacketConn, error) {
	if metadata.DstPort != 53 {
		return d.base.DialUDP(metadata)
	}
	c, err := net.DialTimeout("udp", d.dns, 5*time.Second)
	if err != nil {
		return nil, err
	}
	return &connectedPacketConn{conn: c, from: metadata.Addr()}, nil
}

// connectedPacketConn exposes a connected UDP socket as a net.PacketConn.
type connectedPacketConn struct {
	conn net.Conn
	from net.Addr
}

func (c *connectedPacketConn) ReadFrom(p []byte) (int, net.Addr, error) {
	n, err := c.conn.Read(p)
	if err != nil {
		return n, nil, err
	}
	return n, c.from, nil
}

func (c *connectedPacketConn) WriteTo(p []byte, _ net.Addr) (int, error) {
	return c.conn.Write(p)
}

func (c *connectedPacketConn) Close() error                       { return c.conn.Close() }
func (c *connectedPacketConn) LocalAddr() net.Addr                { return c.conn.LocalAddr() }
func (c *connectedPacketConn) SetDeadline(t time.Time) error      { return c.conn.SetDeadline(t) }
func (c *connectedPacketConn) SetReadDeadline(t time.Time) error  { return c.conn.SetReadDeadline(t) }
func (c *connectedPacketConn) SetWriteDeadline(t time.Time) error { return c.conn.SetWriteDeadline(t) }

var _ net.PacketConn = (*connectedPacketConn)(nil)
