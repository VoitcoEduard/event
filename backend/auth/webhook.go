package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/postgres"
)

const webhookTimeout = 5 * time.Second

// webhookSem bounds concurrent outbound webhook deliveries so a slow or
// unresponsive endpoint can never accumulate goroutines.
var webhookSem = make(chan struct{}, 4)

var (
	defaultWebhookClientOnce sync.Once
	defaultWebhookClient     *http.Client
)

var blockedPrefixes = []netip.Prefix{
	// IPv4 special-purpose ranges
	netip.MustParsePrefix("0.0.0.0/8"),       // "This host on this network"
	netip.MustParsePrefix("100.64.0.0/10"),   // Carrier-grade NAT (RFC 6598)
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // TEST-NET-1
	netip.MustParsePrefix("198.18.0.0/15"),   // Benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // TEST-NET-2
	netip.MustParsePrefix("203.0.113.0/24"),  // TEST-NET-3
	netip.MustParsePrefix("240.0.0.0/4"),     // Reserved & limited broadcast (255.255.255.255)
	// IPv6 special-purpose / translation ranges
	netip.MustParsePrefix("64:ff9b::/96"),   // NAT64 well-known prefix
	netip.MustParsePrefix("64:ff9b:1::/48"), // NAT64 local-use prefix
	netip.MustParsePrefix("2001:db8::/32"),  // Documentation
	netip.MustParsePrefix("2002::/16"),      // 6to4 (can embed private IPv4)
}

func isBlockedIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	for _, prefix := range blockedPrefixes {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}

// ValidateWebhookURL checks that rawURL is a safe outbound webhook target.
// In production, HTTPS is required and loopback/private/LAN targets are rejected
// to prevent SSRF into the host or local network.
func ValidateWebhookURL(rawURL string, production bool) error {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" || u.User != nil {
		return errors.New("ACCESS_REQUEST_WEBHOOK_URL must be a valid URL without credentials")
	}
	if production {
		if u.Scheme != "https" {
			return errors.New("ACCESS_REQUEST_WEBHOOK_URL must use HTTPS in production")
		}
	} else if u.Scheme != "https" && u.Scheme != "http" {
		return errors.New("ACCESS_REQUEST_WEBHOOK_URL must use http or https")
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return errors.New("ACCESS_REQUEST_WEBHOOK_URL must include a hostname")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return errors.New("ACCESS_REQUEST_WEBHOOK_URL cannot target localhost or local domains")
	}
	if addr, parseErr := netip.ParseAddr(host); parseErr == nil && isBlockedIP(addr) {
		return errors.New("ACCESS_REQUEST_WEBHOOK_URL cannot target private or loopback IP addresses")
	}
	return nil
}

func getSafeWebhookClient() *http.Client {
	defaultWebhookClientOnce.Do(func() {
		dialer := &net.Dialer{Timeout: 3 * time.Second}
		transport := &http.Transport{
			Proxy:               nil, // Never bypass dial-time IP validation via env proxies.
			TLSHandshakeTimeout: 3 * time.Second,
			IdleConnTimeout:     30 * time.Second,
			MaxIdleConns:        4,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				host, port, err := net.SplitHostPort(addr)
				if err != nil {
					return nil, err
				}
				ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
				if err != nil {
					return nil, err
				}
				for _, ip := range ips {
					if isBlockedIP(ip) {
						return nil, fmt.Errorf("webhook target %q resolved to blocked address", host)
					}
				}
				if len(ips) == 0 {
					return nil, fmt.Errorf("webhook target %q resolved to no addresses", host)
				}
				return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
			},
		}
		defaultWebhookClient = &http.Client{
			Timeout:   webhookTimeout,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	})
	return defaultWebhookClient
}

type discordAllowedMentions struct {
	Parse []string `json:"parse"`
}

type accessRequestWebhookPayload struct {
	Event           string                 `json:"event"`
	Content         string                 `json:"content"`
	AllowedMentions discordAllowedMentions `json:"allowed_mentions"`
	Text            string                 `json:"text"`
	RequestID       string                 `json:"requestId"`
	RequestedRole   string                 `json:"requestedRole"`
	User            struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
	Organization string `json:"organization,omitempty"`
	Message      string `json:"message"`
	ReviewURL    string `json:"reviewUrl,omitempty"`
	CreatedAt    string `json:"createdAt"`
}

var slackTextReplacer = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func (s *Service) buildAccessRequestWebhookPayload(req postgres.AccessRequest) accessRequestWebhookPayload {
	who := req.UserName
	if who == "" {
		who = req.UserEmail
	}
	if who == "" {
		who = req.UserID
	}
	if req.UserEmail != "" && req.UserEmail != who {
		who = fmt.Sprintf("%s (%s)", who, req.UserEmail)
	}
	orgPart := ""
	if req.Organization != "" {
		orgPart = fmt.Sprintf(" [%s]", req.Organization)
	}
	reviewURL := ""
	if s.Config.BaseURL != "" {
		reviewURL = s.Config.BaseURL + "/admin/users"
	}
	summary := fmt.Sprintf("New Admin access request from %s%s:\n%s", who, orgPart, req.Message)
	if reviewURL != "" {
		summary += "\nReview: " + reviewURL
	}

	payload := accessRequestWebhookPayload{
		Event:           "access_request.created",
		Content:         summary,
		AllowedMentions: discordAllowedMentions{Parse: []string{}},
		Text:            slackTextReplacer.Replace(summary),
		RequestID:       req.ID,
		RequestedRole:   req.RequestedRole,
		Organization:    req.Organization,
		Message:         req.Message,
		ReviewURL:       reviewURL,
		CreatedAt:       req.CreatedAt.UTC().Format(time.RFC3339),
	}
	payload.User.ID = req.UserID
	payload.User.Name = req.UserName
	payload.User.Email = req.UserEmail
	return payload
}

func webhookHostForLog(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return "unknown"
	}
	return u.Host
}

func (s *Service) notifyAccessRequestWebhook(req postgres.AccessRequest) {
	targetURL := strings.TrimSpace(s.Config.AccessRequestWebhookURL)
	if targetURL == "" {
		return
	}
	client := s.WebhookClient
	if client == nil {
		if err := ValidateWebhookURL(targetURL, s.Config.Environment == "production"); err != nil {
			log.Printf("access request webhook skipped: invalid target (%v)", err)
			return
		}
		client = getSafeWebhookClient()
	}
	body, err := json.Marshal(s.buildAccessRequestWebhookPayload(req))
	if err != nil {
		return
	}

	select {
	case webhookSem <- struct{}{}:
	default:
		log.Printf("access request webhook skipped: delivery queue full")
		return
	}

	host := webhookHostForLog(targetURL)
	go func() {
		defer func() { <-webhookSem }()
		ctx, cancel := context.WithTimeout(context.Background(), webhookTimeout)
		defer cancel()
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
		if err != nil {
			log.Printf("access request webhook request error for host %s", host)
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("User-Agent", "QuizApp-AccessRequest-Webhook/1.0")
		resp, err := client.Do(httpReq)
		if err != nil {
			// Avoid logging err directly because *url.Error includes the full
			// webhook URL (and any embedded secret token in the path).
			log.Printf("access request webhook delivery failed for host %s (%T)", host, err)
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		if resp.StatusCode >= 300 {
			log.Printf("access request webhook returned HTTP %d for host %s", resp.StatusCode, host)
		}
	}()
}
