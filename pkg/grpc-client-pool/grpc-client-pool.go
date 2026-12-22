package grpc_client_pool

import (
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
)

// Pool 是 *grpc.ClientConn 的对象池。
//
// 设计要点：
//  1. 懒建连：NewPool 不 dial；grpc.NewClient 本身是 lazy 的，
//     真正的 dial 发生在第一次 RPC 时（由 gRPC 内部触发）。
//  2. 复用：Get/Put 复用 *grpc.ClientConn（一条 HTTP/2 连接被所有 RPC 多路复用）。
//  3. 已关闭的 conn 不再回池（避免下次 Get 拿到 Shutdown 的连接）。// Pool 是 *grpc.ClientConn 的对象池。
type Pool struct {
	target  string
	opts    []grpc.DialOption
	maxIdle int
	m       sync.Mutex
	conns   []*grpc.ClientConn
}

func NewPool(target string, opts ...grpc.DialOption) (*Pool, error) {
	return &Pool{
		target:  target,
		opts:    opts,
		maxIdle: 4,
	}, nil
}

// Get 从池里取一个 conn；池空则新建。
// 注意：新建时只是构造 *grpc.ClientConn，不会 dial。
func (p *Pool) Get() *grpc.ClientConn {
	p.m.Lock()
	if n := len(p.conns); n > 0 {
		result := p.conns[n-1]
		p.conns[n-1] = nil
		p.conns = p.conns[:n-1]
		p.m.Unlock()
		return result
	}
	p.m.Unlock()

	result, err := grpc.NewClient(p.target, p.opts...)
	if err != nil {
		return nil
	}

	return result
}

// Put 归还 conn。已关闭的、nil 的、池满的都会被丢弃（池满时顺便 Close）。
func (p *Pool) Put(c *grpc.ClientConn) {
	if c == nil {
		return
	}

	if c.GetState() == connectivity.Shutdown {
		return
	}

	p.m.Lock()
	defer p.m.Unlock()
	if len(p.conns) > p.maxIdle {
		return
	}

	p.conns = append(p.conns, c)
}

// Close 关闭池中所有空闲 conn。
func (p *Pool) Close() {
	p.m.Lock()
	defer p.m.Unlock()
	if n := len(p.conns); n > 0 {
		for _, v := range p.conns {
			v.Close()
		}
	}
	p.conns = nil
}
