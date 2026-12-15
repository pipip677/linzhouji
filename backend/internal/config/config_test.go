package config

import "testing"

// TestLoad_WechatSecretNames 测试目的：修复示例环境变量与代码不一致，同时兼容旧部署
// 基本验证逻辑：分别设置新旧变量，并确认新名称优先
func TestLoad_WechatSecretNames(t *testing.T) {
	t.Setenv("LINZHOUJI_WX_APP_SECRET", "")
	t.Setenv("LINZHOUJI_WX_APPSECRET", "legacy")
	if Load().WxAppSecret != "legacy" {
		t.Fatal("未兼容旧配置")
	}
	// 同时配置时使用文档约定的新名称
	t.Setenv("LINZHOUJI_WX_APP_SECRET", "canonical")
	if Load().WxAppSecret != "canonical" {
		t.Fatal("新配置应优先")
	}
}
