package serialization

import (
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

func TestInvariantUnsetKeysNotWrittenAndNullPreserved(t *testing.T) {
	cfg := &domain.Config{Inbounds: []*domain.Inbound{{Protocol: "socks"}}}
	cfg.Inbounds[0].Tag.SetNull()
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	obj := out.(*jsonx.Object)
	inbound := obj.Keys[0].Value.(*jsonx.Array).Items[0].(*jsonx.Object)
	if findKey(inbound, "listen") != nil || findKey(inbound, "port") != nil || findKey(inbound, "settings") != nil {
		t.Fatalf("unset 键不应写出: %s", jsonx.Stringify(inbound))
	}
	if k := findKey(inbound, "tag"); k == nil {
		t.Fatal("显式 null 的 tag 应写出")
	} else if _, ok := k.Value.(*jsonx.Null); !ok {
		t.Fatalf("tag 应为 null，实际 %T", k.Value)
	}
}

func TestInvariantExplicitNullForKnownObjectPointers(t *testing.T) {
	src := `{"log":null,"routing":null,"dns":null,"policy":null,"outbounds":[]}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("显式 null 丢失\n--- 原始 ---\n%s\n--- 写出 ---\n%s", jsonx.Stringify(v), jsonx.Stringify(out))
	}
}

func TestInvariantManualBoundarySamples(t *testing.T) {
	samples := []string{
		// 未知协议与未展开 settings 必须原样保留。
		`{"inbounds":[{"protocol":"future-protocol","settings":{"deep":[{"a":[1,2]}]}}],"outbounds":[{"protocol":"dns","settings":{}}]}`,
		// 已移除段仍作为未知顶层段保留，由校验层报错。
		`{"transport":{"kcpSettings":{}},"reverse":{},"outbounds":[]}`,
		// 空数组、空对象、深层嵌套与字符串转义。
		`{"inbounds":[],"outbounds":[],"routing":{"rules":[],"balancers":[]},"future":{"empty":[],"object":{},"deep":[[[{"text":"中 \\/ \\\" \\\\ \n"}]]]}}`,
		// 已知原始嵌套字段中的数字、转义与注释。
		"{\"inbounds\":[{\"protocol\":\"vless\",\"port\":443,\"settings\":{\"decryption\":\"none\"},\"streamSettings\":{\"tlsSettings\":{\"certificates\":[{\"certificate\":[\"-----BEGIN\\\\n...\"]}]}}}],\"outbounds\":[]}",
	}
	for i, src := range samples {
		v := parseSrc(t, src)
		cfg, err := Decode(v)
		if err != nil {
			t.Fatalf("sample %d decode: %v", i, err)
		}
		out, err := Encode(cfg)
		if err != nil {
			t.Fatalf("sample %d encode: %v", i, err)
		}
		if !jsonx.Equal(v, out) {
			t.Fatalf("sample %d 往返不等价\n--- 原始 ---\n%s\n--- 写出 ---\n%s", i, jsonx.Stringify(v), jsonx.Stringify(out))
		}
	}
}

func TestInvariantArrayOrderAndUnknownExtra(t *testing.T) {
	src := `{"inbounds":[{"protocol":"socks","tag":"b"},{"protocol":"http","tag":"a"}],"outbounds":[],"future":{"z":1,"a":2}}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := Encode(cfg)
	obj := out.(*jsonx.Object)
	inbounds := findKey(obj, "inbounds").Value.(*jsonx.Array)
	if len(inbounds.Items) != 2 {
		t.Fatal("数组元素丢失")
	}
	first := inbounds.Items[0].(*jsonx.Object)
	if got := findKey(first, "tag").Value.(*jsonx.String).Decoded; got != "b" {
		t.Fatalf("数组顺序变化: %s", got)
	}
	future := findKey(obj, "future")
	if future == nil || !jsonx.Equal(future.Value, findKey(v.(*jsonx.Object), "future").Value) {
		t.Fatal("未知段未原样保留")
	}
}

func TestInvariantTypedUserArraysRoundTrip(t *testing.T) {
	src := `{
  "inbounds": [
    {"protocol":"vless","listen":"127.0.0.1","port":443,"settings":{
      // 用户条目含未知键与注释，必须原样保留
      "decryption":"none",
      "users":[
        {"id":"aaaaaaaabbbbccccddddeeeeffff0000","email":"a@example.com","level":1,"flow":"xtls-rprx-vision","futureField":{"keep":true}},
        {"id":"short-id"}
      ],
      "fallbacks":[{"dest":"80"}]
    }},
    {"protocol":"vmess","settings":{
      "users":[{"id":"11112222333344445555666677778888","security":"auto","futureField":"keep"}]
    }}
  ],
  "outbounds": []
}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("用户数组往返丢失信息:\n%s", jsonx.Stringify(out))
	}
}

func TestVLESSRemainderSubstructuresRoundTrip(t *testing.T) {
	src := `{
  "inbounds": [
    {"protocol":"vless","listen":"127.0.0.1","port":443,"settings":{
      "decryption":"none",
      "users":[
        {"id":"aaaaaaaabbbbccccddddeeeeffff0000",
         "reverse":{"tag":"bridge-1","sniffing":{"enabled":true}},
         "testseed":[1,2,3,4]}
      ],
      "fallbacks":[
        // 六个键与嵌套 dest 原样保留
        {"name":"fallback-1","alpn":"h2","path":"/fallback","type":"unix","dest":{"address":"/tmp/x.sock"},"xver":1}
      ],
      "testseed":[5,6,7,8]
    }}
  ],
  "outbounds": []
}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("VLESS reverse/fallbacks/testseed 往返丢失信息:\n%s", jsonx.Stringify(out))
	}
}

func TestVLESSOutboundAndFreedomSubstructuresRoundTrip(t *testing.T) {
	src := `{
  "outbounds": [
    {"protocol":"vless","tag":"vless-out","settings":{
      "address":"example.com","port":443,"id":"aaaaaaaabbbbccccddddeeeeffff0000","encryption":"none",
      "multiplex":{"concurrency":4,"xudpConcurrency":2,"xudpProxyUDP443":"reject"},
      "reverse":{"tag":"bridge-1","sniffing":{"enabled":true}},
      "testseed":[1,2,3,4]
    }},
    {"protocol":"freedom","tag":"freedom-out","settings":{
      "fragment":{"packets":"tlshello","length":"100-200","interval":"10-20","maxSplit":2},
      "noises":[{"type":"str","packet":"hello","delay":"1-2","applyTo":"ip"}],
      "ipsBlocked":["geoip:private"],
      "firewall":[{"action":"block","network":"tcp","port":"80-90","ip":["geoip:cn"],"delay":"1-2","logLevel":"warning","reply":{"type":"http"}}],
      "finalRules":[{"action":"allow"}]
    }}
  ],
  "inbounds": []
}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("VLESS 出站/freedom 子结构往返丢失信息:\n%s", jsonx.Stringify(out))
	}
}

func TestStreamSettingsSecuritySubstructuresRoundTrip(t *testing.T) {
	src := `{
  "inbounds": [
    {"protocol":"vless","listen":"127.0.0.1","port":443,"settings":{"decryption":"none"},
     "streamSettings":{
       "network":"raw","security":"tls",
       "tlsSettings":{"serverName":"example.com","alpn":["h2","http/1.1"],
         "certificates":[{"certificateFile":"/tmp/cert.pem","keyFile":"/tmp/key.pem","usage":"encipherment"}],
         "fingerprint":"chrome"},
       "realitySettings":{"target":"example.com:443","serverNames":["example.com"],
         "shortIds":["", "a1b2c3d4"],"xver":1},
       "sockopt":{"mark":1,"tcpFastOpen":true,"domainStrategy":"useip",
         "happyEyeballs":{"interleave":2,"maxConcurrentTry":5}}
     }}
  ],
  "outbounds": []
}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("TLS/REALITY/sockopt 子结构往返丢失信息:\n%s", jsonx.Stringify(out))
	}
}

func TestStreamSettingsTransportSubstructuresRoundTrip(t *testing.T) {
	src := `{
  "inbounds": [
    {"protocol":"vless","listen":"127.0.0.1","port":443,"settings":{"decryption":"none"},
     "streamSettings":{
       "network":"raw",
       "rawSettings":{"acceptProxyProtocol":true,"header":{"type":"none"}},
       "tcpSettings":{"header":{"type":"http"}},
       "xhttpSettings":{"host":"example.com","path":"/x","mode":"auto","xmux":{"maxConcurrency":"0-4"}},
       "splithttpSettings":{"path":"/s","mode":"stream-up"},
       "kcpSettings":{"mtu":1350,"tti":50,"header":{"type":"none"}},
       "grpcSettings":{"serviceName":"svc","idle_timeout":10,"user_agent":"test"},
       "wsSettings":{"host":"example.com","path":"/ws","headers":{"X-Test":"1"}},
       "httpupgradeSettings":{"host":"example.com","path":"/hu"},
       "hysteriaSettings":{"version":2,"auth":"secret","masquerade":{"type":"string","content":"ok"}},
       "masqueSettings":{"host":"example.com","path":"/m","warp":{"privateKey":"k","publicKey":"p","address":["a"]}},
       "xdriveSettings":{"service":"local","remoteFolder":"/tmp/x","xmux":{"maxConnections":"0-4"}}
     }}
  ],
  "outbounds": []
}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("传输类 *Settings 子结构往返丢失信息:\n%s", jsonx.Stringify(out))
	}
}

func TestGeodataAndSegmentSubstructuresRoundTrip(t *testing.T) {
	src := `{
  "dns": {
    "hosts": {
      "example.com": ["1.2.3.4", "5.6.7.8"],
      "geosite:private": "dns.google"
    }
  },
  "routing": {
    "rules": [
      {"ruleTag":"r1","type":"field","outboundTag":"direct",
       "domain":["geosite:private"],"domains":["domain:example.com"],
       "ip":["geoip:private","!geoip:cn"],"port":"80-90","network":"tcp",
       "sourceIP":["0.0.0.0/0"],"attrs":{"user":"test"}}
    ]
  },
  "inbounds": [
    {"protocol":"socks","listen":"127.0.0.1","port":1080,
     "sniffing":{"enabled":true,"destOverride":["http","tls"],
       "domainsExcluded":["geosite:private","!example.com"],
       "ipsExcluded":["geoip:private"]}}
  ],
  "outbounds": []
}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("geodata/DNS hosts/routing 子结构往返丢失信息:\n%s", jsonx.Stringify(out))
	}
}

func TestRemainingRawSubstructuresRoundTrip(t *testing.T) {
	src := `{
  "policy": {
    "levels": {
      "0": {"handshake":4,"connIdle":300,"bufferSize":-1,"statsUserUplink":true}
    }
  },
  "routing": {
    "balancers": [
      {"tag":"balancer1","selector":["a","b"],"strategy":{"type":"leastPing","settings":{"interval":"5s","timeout":"2s"}},"fallbackTag":"direct"}
    ]
  },
  "inbounds": [
    {"protocol":"trojan","listen":"127.0.0.1","port":443,"settings":{
      "users":[{"password":"","level":1,"email":"a@example.com"}],
      "fallbacks":[{"dest":80,"xver":1}]
    }},
    {"protocol":"vmess","listen":"127.0.0.1","port":443,"settings":{
      "default":{"level":1}
    }}
  ],
  "outbounds": [
    {"protocol":"freedom","tag":"direct","proxySettings":{"tag":"legacy-proxy"}}
  ]
}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("剩余 Raw 子结构往返丢失信息:\n%s", jsonx.Stringify(out))
	}
}

func TestInvariantInvalidUserArraySurvives(t *testing.T) {
	src := `{"inbounds":[{"protocol":"vless","settings":{"users":[1,2]}}],"outbounds":[]}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("无效用户数组未原样保留:\n%s", jsonx.Stringify(out))
	}
}

func TestInvariantInvalidRawSurvives(t *testing.T) {
	src := `{"inbounds":{"not":"an array"},"outbounds":[]}`
	v := parseSrc(t, src)
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	raw, ok := cfg.Raw("inbounds")
	if !ok || !raw.Invalid {
		t.Fatalf("无效值未标记: %#v", cfg.Extra)
	}
	out, _ := Encode(cfg)
	if !jsonx.Equal(v, out) {
		t.Fatalf("无效值未原样保留: %s", jsonx.Stringify(out))
	}
}

func TestInvariantSpecCoversAllRegisteredStructs(t *testing.T) {
	// MustRegister 在 init 阶段已完成双向校验；这里额外断言关键表存在且字段只读副本可用。
	specs := []*domain.TypeSpec{
		domain.ConfigSpec, domain.InboundSpec, domain.OutboundSpec,
		domain.VLESSInboundSpec, domain.VLESSOutboundSpec,
		domain.VMessInboundSpec, domain.VMessOutboundSpec,
		domain.ShadowsocksInboundSpec, domain.ShadowsocksOutboundSpec,
		domain.StreamSettingsSpec, domain.SniffingSpec,
		domain.LogSpec, domain.APISpec, domain.PolicySpec, domain.DNSSpec, domain.RoutingSpec,
	}
	for _, spec := range specs {
		if spec == nil || len(spec.Fields()) == 0 {
			t.Errorf("声明表为空: %v", spec)
		}
	}
}

func parseSrc(t *testing.T, src string) jsonx.Value {
	t.Helper()
	v, err := jsonx.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return v
}
