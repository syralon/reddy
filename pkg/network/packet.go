package network

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
)

const (
	pingFlag = 1 << 15
	sizeFlag = 1<<15 - 1
)

type packet struct {
	Ping bool
	Body []byte
}

func readPacket(re io.Reader) (*packet, error) {
	head := [4]byte{}
	_, err := re.Read(head[:])
	if err != nil {
		return nil, err
	}
	flag := binary.BigEndian.Uint16(head[2:])
	size := flag & sizeFlag
	buf := make([]byte, size+crc32.Size)
	var readLen int
	readLen, err = re.Read(buf)
	if err != nil {
		return nil, err
	}
	if readLen != len(buf) {
		return nil, io.ErrUnexpectedEOF
	}
	payload, checksum := buf[:size], buf[size:]
	if crc32.ChecksumIEEE(payload) != binary.BigEndian.Uint32(checksum) {
		return nil, fmt.Errorf("CRC mismatch")
	}
	return &packet{Ping: flag&pingFlag == pingFlag, Body: buf[:size]}, nil
}

func (p *packet) Build() ([]byte, error) {
	if len(p.Body) > sizeFlag {
		return nil, fmt.Errorf("packet size too large")
	}
	size := int16(len(p.Body))
	flag := uint16(size & sizeFlag)
	if p.Ping {
		flag = flag | pingFlag
	}
	buf := make([]byte, 4+size+crc32.Size)
	binary.BigEndian.PutUint16(buf[2:4], flag)
	copy(buf[4:4+size], p.Body)
	binary.BigEndian.PutUint32(buf[4+size:], crc32.ChecksumIEEE(p.Body))
	return buf, nil
}

func (p *packet) Write(w io.Writer) (int, error) {
	data, err := p.Build()
	if err != nil {
		return 0, err
	}
	return w.Write(data)
}
