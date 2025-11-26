package skeleton

import "github.com/syralon/reddy/pkg/network"

type WriterHolder interface {
	SetWriter(w network.Writer)
}

func NewWriterHolders(ss *Service, ch *ClientHandler) []WriterHolder {
	return []WriterHolder{
		ss,
		ch,
	}
}
