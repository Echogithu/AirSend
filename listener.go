package main

import (
	"bufio"
	"crypto/tls"
	"net"
	"sync"
	"time"
)

// 同一端口兼容浏览器手输地址。交给 net/http 的安全连接仍是 *tls.Conn，
// 只有完成 TLS 握手的请求才会有 r.TLS。空闲预连接不能挡住其他手机。
type mobileListener struct {
	net.Listener
	ready chan accepted
	done  chan struct{}
	once  sync.Once
}

type accepted struct {
	conn net.Conn
	err  error
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) { return c.reader.Read(p) }

func listenMobile(addr string, config *tls.Config) (*mobileListener, error) {
	tcp, err := net.Listen("tcp4", addr)
	if err != nil {
		return nil, err
	}
	l := &mobileListener{Listener: tcp, ready: make(chan accepted), done: make(chan struct{})}
	go func() {
		for {
			c, err := tcp.Accept()
			if err != nil {
				select {
				case <-l.done:
					return
				case l.ready <- accepted{err: err}:
					if e, ok := err.(net.Error); ok && e.Temporary() {
						continue
					}
					return
				}
			}
			go l.classify(c, config)
		}
	}()
	return l, nil
}

func (l *mobileListener) classify(c net.Conn, config *tls.Config) {
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	peek := &bufferedConn{c, bufio.NewReader(c)}
	first, err := peek.reader.Peek(1)
	if err != nil {
		c.Close()
		return
	}
	c.SetReadDeadline(time.Time{})
	var conn net.Conn = peek
	if first[0] == 0x16 { // TLS Handshake
		conn = tls.Server(peek, config)
	}
	select {
	case l.ready <- accepted{conn: conn}:
	case <-l.done:
		c.Close()
	}
}

func (l *mobileListener) Accept() (net.Conn, error) {
	select {
	case a := <-l.ready:
		return a.conn, a.err
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *mobileListener) Close() error {
	var err error
	l.once.Do(func() { close(l.done); err = l.Listener.Close() })
	return err
}
