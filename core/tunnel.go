package core

import (
	"github.com/DaniilSokolyuk/go-pcap2socks/cfg"
	"github.com/DaniilSokolyuk/go-pcap2socks/core/adapter"
	"github.com/DaniilSokolyuk/go-pcap2socks/tunnel"
)

var _ adapter.TransportHandler = (*Tunnel)(nil)

type Tunnel struct {
	Config *cfg.Config
}

func (*Tunnel) HandleTCP(conn adapter.TCPConn) {
	tunnel.TCPIn() <- conn
}

func (t *Tunnel) HandleUDP(conn adapter.UDPConn) {
	tunnel.HandleUDPConn(conn, t.Config)
}
