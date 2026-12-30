package service

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sync"
	"time"
)

// Only for iLink. Some hosts have unreachable addresses from the system
// resolver. A second DNS lookup is only attempted before any HTTP bytes
// have been sent, never by replaying a request or changing system DNS.
type wxResolver struct {
	mu     sync.Mutex
	cache  map[string]wxDNSRecord
	lookup *http.Client
}

type wxDNSRecord struct {
	addresses []string
	expires   time.Time
}

func wxTransport() *http.Transport {
	resolver := &wxResolver{cache: map[string]wxDNSRecord{}, lookup: &http.Client{
		Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	return &http.Transport{
		DialTLSContext: resolver.dial, MaxIdleConns: 16, MaxIdleConnsPerHost: 8,
		IdleConnTimeout: 85 * time.Second, ResponseHeaderTimeout: 43 * time.Second,
	}
}

func wxConnect(ctx context.Context, addr, host string) (net.Conn, error) {
	tlsDialer := tls.Dialer{NetDialer: &net.Dialer{Timeout: 5 * time.Second}, Config: &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}}
	return tlsDialer.DialContext(ctx, "tcp", addr)
}

func (r *wxResolver) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port != "443" {
		return nil, errWXService
	}
	if _, err := wxEndpoint("https://"+host, false); err != nil {
		return wxConnect(ctx, addr, host)
	}
	r.mu.Lock()
	record := r.cache[host]
	r.mu.Unlock()
	if time.Now().After(record.expires) {
		conn, err := wxConnect(ctx, addr, host)
		if err == nil {
			return conn, nil
		}
		var problem net.Error
		var dns *net.DNSError
		if ctx.Err() != nil || !(errors.As(err, &problem) && problem.Timeout() || errors.As(err, &dns)) {
			return nil, err
		}
		record, err = r.resolve(ctx, host)
		if err != nil {
			return nil, err
		}
		r.mu.Lock()
		r.cache[host] = record
		r.mu.Unlock()
	}
	for _, ip := range record.addresses {
		conn, err := wxConnect(ctx, net.JoinHostPort(ip, port), host)
		if err == nil {
			return conn, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	r.mu.Lock()
	delete(r.cache, host)
	r.mu.Unlock()
	return nil, errWXService
}

func (r *wxResolver) resolve(ctx context.Context, host string) (wxDNSRecord, error) {
	var record wxDNSRecord
	req, err := http.NewRequestWithContext(ctx, "GET", "https://dns.alidns.com/resolve?name="+url.QueryEscape(host)+"&type=A", nil)
	if err != nil {
		return record, errWXService
	}
	res, err := r.lookup.Do(req)
	if err != nil {
		return record, errWXService
	}
	defer res.Body.Close()
	var answer struct {
		Answer []struct {
			Type int
			Data string
			TTL  int
		}
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&answer) != nil {
		return record, errWXService
	}
	ttl := 300
	for _, a := range answer.Answer {
		ip, err := netip.ParseAddr(a.Data)
		if err != nil || a.Type != 1 || !ip.Is4() || ip.IsPrivate() || !ip.IsGlobalUnicast() {
			continue
		}
		record.addresses = append(record.addresses, ip.String())
		ttl = min(ttl, max(1, a.TTL))
		if len(record.addresses) == 4 {
			break
		}
	}
	if len(record.addresses) == 0 {
		return record, errWXService
	}
	record.expires = time.Now().Add(time.Duration(ttl) * time.Second)
	return record, nil
}
