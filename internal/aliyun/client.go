package aliyun

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const apiVersion = "2015-01-09"

// Config 是阿里云云解析 API 的访问配置。
type Config struct {
	AccessKeyID     string
	AccessKeySecret string
	Endpoint        string
	Domain          string
	RR              string
	Line            string
	TTL             int
}

// Client 封装阿里云 Alidns RPC API。
type Client struct {
	config Config
	http   *http.Client
}

// Record 表示阿里云 DNS 解析记录。
type Record struct {
	RecordID string `json:"RecordId"`
	RR       string `json:"RR"`
	Type     string `json:"Type"`
	Value    string `json:"Value"`
	Line     string `json:"Line"`
	TTL      int    `json:"TTL"`
}

func NewClient(cfg Config) *Client {
	return &Client{
		config: cfg,
		http:   &http.Client{Timeout: 15 * time.Second},
	}
}

// UpdateRecord 查询指定记录，只有 IP 不同时才调用更新 API。
func (c *Client) UpdateRecord(ctx context.Context, recordType, value string) error {
	record, err := c.findRecord(ctx, recordType)
	if err != nil {
		return err
	}

	if record.Value == value {
		return nil
	}

	params := map[string]string{
		"RecordId": record.RecordID,
		"RR":       c.config.RR,
		"Type":     recordType,
		"Value":    value,
		"TTL":      fmt.Sprint(c.config.TTL),
		"Line":     c.config.Line,
	}

	var result struct {
		RecordID string `json:"RecordId"`
	}
	if err := c.request(ctx, "UpdateDomainRecord", params, &result); err != nil {
		return err
	}

	log.Printf("DNS 更新成功：%s.%s %s %s -> %s", c.config.RR, c.config.Domain, recordType, record.Value, value)
	return nil
}

func (c *Client) findRecord(ctx context.Context, recordType string) (*Record, error) {
	const pageSize = 500
	var matched []Record

	for page := 1; ; page++ {
		params := map[string]string{
			"DomainName":  c.config.Domain,
			"RRKeyWord":   c.config.RR,
			"TypeKeyWord": recordType,
			"PageNumber":  fmt.Sprint(page),
			"PageSize":    fmt.Sprint(pageSize),
		}

		var response struct {
			TotalCount    int `json:"TotalCount"`
			DomainRecords struct {
				Record json.RawMessage `json:"Record"`
			} `json:"DomainRecords"`
		}
		if err := c.request(ctx, "DescribeDomainRecords", params, &response); err != nil {
			return nil, err
		}

		// 兼容 API 返回数组或单条对象两种 JSON 结构。
		var records []Record
		raw := strings.TrimSpace(string(response.DomainRecords.Record))
		if raw != "" && raw != "null" {
			if strings.HasPrefix(raw, "[") {
				if err := json.Unmarshal(response.DomainRecords.Record, &records); err != nil {
					return nil, fmt.Errorf("解析 DNS 记录失败: %w", err)
				}
			} else {
				var record Record
				if err := json.Unmarshal(response.DomainRecords.Record, &record); err != nil {
					return nil, fmt.Errorf("解析 DNS 记录失败: %w", err)
				}
				records = append(records, record)
			}
		}

		for _, record := range records {
			if record.RR == c.config.RR && record.Type == recordType && record.Line == c.config.Line {
				matched = append(matched, record)
			}
		}

		if page*pageSize >= response.TotalCount || len(records) == 0 {
			break
		}
	}

	if len(matched) == 0 {
		return nil, fmt.Errorf("DNS 记录不存在：%s.%s %s 线路=%s（请先在阿里云控制台创建）", c.config.RR, c.config.Domain, recordType, c.config.Line)
	}
	if len(matched) > 1 {
		return nil, fmt.Errorf("DNS 记录匹配到 %d 条，拒绝自动更新：%s.%s %s 线路=%s", len(matched), c.config.RR, c.config.Domain, recordType, c.config.Line)
	}

	return &matched[0], nil
}

func (c *Client) request(ctx context.Context, action string, params map[string]string, target any) error {
	values := map[string]string{
		"Format":           "JSON",
		"Version":          apiVersion,
		"AccessKeyId":      c.config.AccessKeyID,
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureVersion": "1.0",
		"SignatureNonce":   randomNonce(),
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"Action":           action,
	}
	for key, value := range params {
		values[key] = value
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, rfc3986(key)+"="+rfc3986(values[key]))
	}

	canonicalQuery := strings.Join(pairs, "&")
	stringToSign := "GET&%2F&" + rfc3986(canonicalQuery)
	mac := hmac.New(sha1.New, []byte(c.config.AccessKeySecret+"&"))
	_, _ = mac.Write([]byte(stringToSign))
	values["Signature"] = base64.StdEncoding.EncodeToString(mac.Sum(nil))

	query := url.Values{}
	for key, value := range values {
		query.Set(key, value)
	}

	endpoint := strings.TrimRight(strings.TrimPrefix(c.config.Endpoint, "https://"), "/")
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+endpoint+"/?"+query.Encode(), nil)
	if err != nil {
		return err
	}

	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("请求阿里云 API 失败: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return fmt.Errorf("读取阿里云响应失败: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("阿里云 HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}

	var apiError struct {
		Code    string `json:"Code"`
		Message string `json:"Message"`
	}
	if err := json.Unmarshal(body, &apiError); err != nil {
		return fmt.Errorf("解析阿里云响应失败: %w", err)
	}
	if apiError.Code != "" {
		return fmt.Errorf("阿里云 API 错误 %s: %s", apiError.Code, apiError.Message)
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("解析阿里云响应内容失败: %w", err)
	}

	return nil
}

func randomNonce() string {
	data := make([]byte, 16)
	if _, err := rand.Read(data); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(data)
}

// RFC3986 编码，符合阿里云 RPC API 签名要求。
func rfc3986(value string) string {
	encoded := url.QueryEscape(value)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	encoded = strings.ReplaceAll(encoded, "%21", "!")
	encoded = strings.ReplaceAll(encoded, "%27", "'")
	encoded = strings.ReplaceAll(encoded, "%28", "(")
	encoded = strings.ReplaceAll(encoded, "%29", ")")
	encoded = strings.ReplaceAll(encoded, "%2A", "*")
	return encoded
}
