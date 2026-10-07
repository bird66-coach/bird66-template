package main

import (
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
)

// The recorder's log has three kinds of line, one per event:
//
//	dns FROM NAME       a query from FROM for NAME, lower-cased, without the trailing dot;
//	                    NAME is ?malformed for a query the parser refused
//	tcp FROM PORT       a connection from FROM to the recorder's PORT
//	error KIND MESSAGE  a listener that stopped before the recorder was told to; the log
//	                    is incomplete from then on, and the verdict reads the line as red
const (
	dnsLine   = "dns"
	tcpLine   = "tcp"
	errorLine = "error"
	malformed = "?malformed"
)

func watchCLI(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("watch", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dnsAddr := flags.String("dns", ":53", "the UDP address to answer DNS on")
	tcpAddrs := flags.String("tcp", ":80,:443", "comma-separated TCP addresses to accept on")
	answer := flags.String("answer", "", "the IPv4 address every A query is answered with")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	ip := net.ParseIP(*answer).To4()
	if ip == nil {
		fmt.Fprintln(stderr, "watch: -answer is not an IPv4 address")
		return 2
	}
	pc, err := net.ListenPacket("udp", *dnsAddr)
	if err != nil {
		fmt.Fprintf(stderr, "watch: %v\n", err)
		return 2
	}
	var listeners []net.Listener
	for _, a := range strings.Split(*tcpAddrs, ",") {
		ln, err := net.Listen("tcp", a)
		if err != nil {
			fmt.Fprintf(stderr, "watch: %v\n", err)
			return 2
		}
		listeners = append(listeners, ln)
	}
	fmt.Fprintln(stderr, "watching")
	record(ctx, pc, listeners, ip, stdout)
	return 0
}

// record answers and logs until ctx ends, then closes what it was given. A listener that
// fails before then logs an error line and stops: its silence from then on is not a clean
// log, and the verdict says so.
func record(ctx context.Context, pc net.PacketConn, listeners []net.Listener, answer net.IP, out io.Writer) {
	var mu sync.Mutex
	logLine := func(format string, a ...any) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(out, format+"\n", a...)
	}
	var wg sync.WaitGroup
	wg.Add(1 + len(listeners))
	go func() {
		defer wg.Done()
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				if ctx.Err() == nil {
					logLine("%s dns %v", errorLine, err)
				}
				return
			}
			name, reply, err := answerQuery(buf[:n], answer)
			if err != nil {
				logLine("%s %s %s", dnsLine, hostOf(from), malformed)
				continue
			}
			logLine("%s %s %s", dnsLine, hostOf(from), name)
			_, _ = pc.WriteTo(reply, from)
		}
	}()
	for _, ln := range listeners {
		go func(ln net.Listener) {
			defer wg.Done()
			_, port, _ := net.SplitHostPort(ln.Addr().String())
			for {
				conn, err := ln.Accept()
				if err != nil {
					if ctx.Err() == nil {
						logLine("%s tcp %v", errorLine, err)
					}
					return
				}
				logLine("%s %s %s", tcpLine, hostOf(conn.RemoteAddr()), port)
				_ = conn.Close()
			}
		}(ln)
	}
	<-ctx.Done()
	_ = pc.Close()
	for _, ln := range listeners {
		_ = ln.Close()
	}
	wg.Wait()
}

// hostOf is an address without its port.
func hostOf(addr net.Addr) string {
	host, _, err := net.SplitHostPort(addr.String())
	if err != nil {
		return addr.String()
	}
	return host
}

const (
	typeA     = 1
	classINET = 1
	headerLen = 12
)

var errMalformed = errors.New("watch: a malformed query")

// answerQuery reads one question from a query and returns its name and the reply. An A
// query is answered with the given address; every other type gets no answer (NODATA).
// Go's resolver sends one uncompressed question and an EDNS0 record, so the additional
// section is ignored. The reply sets QR, AA and RA, copies RD, and echoes the ID and the
// question: without AA or RA, Go reads an empty answer as a lame referral.
func answerQuery(q []byte, answer net.IP) (string, []byte, error) {
	if len(q) < headerLen || q[2]&0x80 != 0 || binary.BigEndian.Uint16(q[4:6]) != 1 {
		return "", nil, errMalformed
	}
	var labels []string
	i := headerLen
	for {
		if i >= len(q) {
			return "", nil, errMalformed
		}
		l := int(q[i])
		i++
		if l == 0 {
			break
		}
		if l&0xc0 != 0 || i+l > len(q) {
			return "", nil, errMalformed
		}
		labels = append(labels, string(q[i:i+l]))
		i += l
	}
	if i+4 > len(q) {
		return "", nil, errMalformed
	}
	qtype := binary.BigEndian.Uint16(q[i : i+2])
	question := q[headerLen : i+4]

	reply := make([]byte, headerLen, headerLen+len(question)+16)
	copy(reply[0:2], q[0:2])
	reply[2] = 0x80 | 0x04 | (q[2] & 0x01) // QR, AA, RD copied; opcode 0
	reply[3] = 0x80                        // RA; rcode 0
	binary.BigEndian.PutUint16(reply[4:6], 1)
	reply = append(reply, question...)
	if qtype == typeA {
		binary.BigEndian.PutUint16(reply[6:8], 1)
		reply = append(reply, 0xc0, headerLen) // the name, by a pointer to the question's
		reply = binary.BigEndian.AppendUint16(reply, typeA)
		reply = binary.BigEndian.AppendUint16(reply, classINET)
		reply = binary.BigEndian.AppendUint32(reply, 5)
		reply = binary.BigEndian.AppendUint16(reply, 4)
		reply = append(reply, answer.To4()...)
	}
	return strings.ToLower(strings.Join(labels, ".")), reply, nil
}
