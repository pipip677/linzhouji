package auth

import "net/http"

// wxTransportMock 隔离微信网络，允许测试检查请求和模拟传输失败。
type wxTransportMock struct {
	roundTrip func(*http.Request) (*http.Response, error)
}

var _ http.RoundTripper = (*wxTransportMock)(nil)

func (m *wxTransportMock) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.roundTrip(req)
}
