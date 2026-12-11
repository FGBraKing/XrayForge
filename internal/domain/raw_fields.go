package domain

// RawFieldKind 是 Raw 子对象字段在 TUI 中的编辑形态。
type RawFieldKind string

const (
	RawFieldText   RawFieldKind = "text"
	RawFieldNumber RawFieldKind = "number"
	RawFieldBool   RawFieldKind = "bool"
	RawFieldChoice RawFieldKind = "choice"
	RawFieldJSON   RawFieldKind = "json"
	RawFieldObject RawFieldKind = "object"
	RawFieldArray  RawFieldKind = "array"
)

// RawFieldSpec 描述已核实的 Raw 子对象顶层键；未登记的键按未知键处理。
type RawFieldSpec struct {
	Name        string
	Kind        RawFieldKind
	Enum        []string
	Description string
	Secret      bool
	// EnumFold 表示 Xray 比较前会折叠大小写。
	EnumFold bool
	// Value 是标量值的形态；空串表示不做形态校验。
	Value ValueShape
	// Min 与 Max 是数值范围；nil 表示该侧不限。
	Min *float64
	Max *float64
	// Pattern 引用命名规则，如 "vless-decryption"。
	Pattern string
	// Exclusive 列出与本键互斥的同层键名。
	Exclusive []string
}

// Rule 汇总本键的值规则，供编辑与校验共用。
func (f RawFieldSpec) Rule() ValueRule {
	return ValueRule{
		Kind:     f.Value,
		Enum:     f.Enum,
		EnumFold: f.EnumFold,
		Min:      f.Min,
		Max:      f.Max,
		Pattern:  f.Pattern,
	}
}

// RawObjectSpec 是一类 Raw 子对象的字段声明。
type RawObjectSpec struct {
	GoName string
	Title  string
	Source string
	Fields []RawFieldSpec
}

// TLSFingerprints 返回 Xray 接受的 uTLS 指纹清单。
// 事实出处：transport/internet/tls/tls.go:246-338（26.11.9）GetFingerprint
// 与 PresetFingerprints / ModernFingerprints / OtherFingerprints 三个表。
// "unsafe" 只被 TLS settings 接受（transport_security.go:356），
// REALITY settings 显式拒绝 unsafe 与 hellogolang（同文件 :181-182）。
func TLSFingerprints() []string {
	return []string{
		"", "chrome", "firefox", "safari", "ios", "android", "edge", "360", "qq",
		"random", "randomized", "randomizednoalpn",
		"hellofirefox_148", "hellochrome_131", "hellochrome_133", "hellochrome_155", "hellosafari_26_3",
		"hellogolang", "hellorandomized", "hellorandomizedalpn", "hellorandomizednoalpn",
		"hellofirefox_auto", "hellofirefox_55", "hellofirefox_56", "hellofirefox_63", "hellofirefox_65",
		"hellofirefox_99", "hellofirefox_102", "hellofirefox_105", "hellofirefox_120",
		"hellochrome_auto", "hellochrome_58", "hellochrome_62", "hellochrome_70", "hellochrome_72",
		"hellochrome_83", "hellochrome_87", "hellochrome_96", "hellochrome_100", "hellochrome_102",
		"hellochrome_106_shuffle", "hellochrome_120", "helloios_auto", "helloios_11_1", "helloios_12_1",
		"helloios_13", "helloios_14", "helloandroid_11_okhttp", "helloedge_85", "helloedge_106",
		"helloedge_auto", "hellosafari_16_0", "hellosafari_auto", "hello360_auto", "hello360_7_5",
		"hello360_11_0", "helloqq_auto", "helloqq_11_1", "hellochrome_100_psk", "hellochrome_112_psk_shuf",
		"hellochrome_114_padding_psk_shuf", "hellochrome_115_pq", "hellochrome_115_pq_psk", "hellochrome_120_pq",
	}
}

// RealityFingerprints 返回 REALITY settings 接受的指纹清单。
// 事实出处：transport/internet/tls/tls.go:262-338 与
// infra/conf/transport_security.go:181-185（26.11.9）。
// REALITY 拒绝 "unsafe" 与 "hellogolang"，因此不含这两项。
func RealityFingerprints() []string {
	values := make([]string, 0, len(TLSFingerprints()))
	for _, value := range TLSFingerprints() {
		switch value {
		case "unsafe", "hellogolang":
			continue
		}
		values = append(values, value)
	}
	return values
}

// RawObjectSpecs 返回 streamSettings 子对象声明。
// 键名与类型出处为 reference/Xray-core-latest/infra/conf 下 26.11.9 快照：
// transport_security.go、transport_method.go、transport_sockopt.go、transport_internet.go。
// 这里只声明编辑形态与已核实枚举；完整约束仍由本地校验与 Xray 原生校验兜底。
func RawObjectSpecs() []RawObjectSpec {
	return []RawObjectSpec{
		{
			GoName: "TLSSettings", Title: "TLS", Source: "infra/conf/transport_security.go:300-320",
			Fields: []RawFieldSpec{
				{Name: "allowInsecure", Kind: RawFieldBool, Description: "已移除；填写后 Xray 会报错，请使用 pinnedPeerCertSha256 / verifyPeerCertByName"},
				{Name: "certificates", Kind: RawFieldArray, Description: "证书列表；每项可编辑 certificateFile/keyFile/certificate/key/usage/ocspStapling/oneTimeLoading/buildChain"},
				{Name: "serverName", Kind: RawFieldText, Value: ValueDomain},
				{Name: "alpn", Kind: RawFieldArray, Description: "字符串数组，如 [\"h2\",\"http/1.1\"]"},
				{Name: "enableSessionResumption", Kind: RawFieldBool},
				{Name: "disableSystemRoot", Kind: RawFieldBool},
				{Name: "minVersion", Kind: RawFieldText, Description: "如 1.2 / 1.3；实际支持版本由 Xray 校验"},
				{Name: "maxVersion", Kind: RawFieldText, Description: "如 1.2 / 1.3；实际支持版本由 Xray 校验"},
				{Name: "cipherSuites", Kind: RawFieldText, Description: "冒号分隔的密码套件列表"},
				{Name: "fingerprint", Kind: RawFieldChoice, Enum: TLSFingerprints(), EnumFold: true, Description: "uTLS 指纹；TLS 允许 unsafe，REALITY 不允许"},
				{Name: "rejectUnknownSni", Kind: RawFieldBool},
				{Name: "curvePreferences", Kind: RawFieldArray, Description: "字符串数组"},
				{Name: "masterKeyLog", Kind: RawFieldText},
				{Name: "pinnedPeerCertSha256", Kind: RawFieldText, Value: ValueHexList, Description: "逗号分隔的 32 字节 hex，可带冒号"},
				{Name: "verifyPeerCertByName", Kind: RawFieldText, Value: ValueDomain},
				{Name: "echServerKeys", Kind: RawFieldText},
				{Name: "echConfigList", Kind: RawFieldText},
				{Name: "echSockopt", Kind: RawFieldObject},
				{Name: "useSystemCA", Kind: RawFieldBool},
			},
		},
		{
			GoName: "REALITYSettings", Title: "REALITY", Source: "infra/conf/transport_security.go:27-52",
			Fields: []RawFieldSpec{
				{Name: "masterKeyLog", Kind: RawFieldText},
				{Name: "show", Kind: RawFieldBool},
				{Name: "target", Kind: RawFieldJSON, Description: "目标地址或端口；存在时覆盖 dest（transport_security.go:59-60）"},
				{Name: "dest", Kind: RawFieldJSON, Description: "目标地址或端口；target 存在时被覆盖（transport_security.go:59-60）"},
				{Name: "type", Kind: RawFieldText},
				{Name: "xver", Kind: RawFieldChoice, Enum: []string{"0", "1", "2"}, Description: "PROXY protocol 版本，仅接受 0/1/2"},
				{Name: "serverNames", Kind: RawFieldArray, Description: "服务端字段；客户端填写会报 non-empty \"serverNames\"（transport_security.go:188-190）", Exclusive: []string{"serverName"}},
				{Name: "privateKey", Kind: RawFieldText, Secret: true, Description: "服务端 X25519 私钥"},
				{Name: "minClientVer", Kind: RawFieldText},
				{Name: "maxClientVer", Kind: RawFieldText},
				{Name: "maxTimeDiff", Kind: RawFieldNumber, Value: ValueInt, Min: RuleNumber(0)},
				{Name: "shortIds", Kind: RawFieldArray, Description: "服务端字段；客户端填写会报 non-empty \"shortIds\"（transport_security.go:199-201）", Exclusive: []string{"shortId"}},
				{Name: "mldsa65Seed", Kind: RawFieldText, Secret: true},
				{Name: "limitFallbackUpload", Kind: RawFieldObject},
				{Name: "limitFallbackDownload", Kind: RawFieldObject},
				{Name: "fingerprint", Kind: RawFieldChoice, Enum: RealityFingerprints(), EnumFold: true, Description: "客户端必填；不能为 unsafe/hellogolang"},
				{Name: "serverName", Kind: RawFieldText, Value: ValueDomain, Description: "客户端 SNI；与 serverNames 互斥（transport_security.go:188-190）", Exclusive: []string{"serverNames"}},
				{Name: "password", Kind: RawFieldText, Secret: true, Description: "客户端密码；非空时覆盖 publicKey（transport_security.go:191-193）"},
				{Name: "publicKey", Kind: RawFieldText, Secret: true, Description: "客户端 X25519 公钥；password 非空时被覆盖（transport_security.go:191-193）"},
				{Name: "shortId", Kind: RawFieldText, Value: ValueHex, Description: "客户端单个 shortId；与 shortIds 互斥（transport_security.go:199-201）", Exclusive: []string{"shortIds"}},
				{Name: "mldsa65Verify", Kind: RawFieldText},
				{Name: "spiderX", Kind: RawFieldText},
			},
		},
		{
			GoName: "RAWSettings", Title: "RAW/TCP", Source: "infra/conf/transport_method.go:241-244",
			Fields: []RawFieldSpec{
				{Name: "header", Kind: RawFieldObject, Description: "TCP header 配置，通常为 {\"type\":\"none\"} 或 HTTP 伪装"},
				{Name: "acceptProxyProtocol", Kind: RawFieldBool},
			},
		},
		{
			GoName: "TCPSettings", Title: "TCP", Source: "infra/conf/transport_method.go:241-244",
			Fields: []RawFieldSpec{
				{Name: "header", Kind: RawFieldObject},
				{Name: "acceptProxyProtocol", Kind: RawFieldBool},
			},
		},
		{
			GoName: "XHTTPSettings", Title: "XHTTP", Source: "infra/conf/transport_method.go:266-298",
			Fields: splitHTTPRawFields(),
		},
		{
			GoName: "SplitHTTPSettings", Title: "SplitHTTP", Source: "infra/conf/transport_method.go:266-298",
			Fields: splitHTTPRawFields(),
		},
		{
			GoName: "KCPSettings", Title: "mKCP", Source: "infra/conf/transport_method.go:534-544",
			Fields: []RawFieldSpec{
				{Name: "mtu", Kind: RawFieldNumber, Value: ValueInt, Min: RuleNumber(21), Description: "≥21"},
				{Name: "tti", Kind: RawFieldNumber, Value: ValueInt, Min: RuleNumber(10), Max: RuleNumber(1000), Description: "10..1000 ms"},
				{Name: "uplinkCapacity", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "downlinkCapacity", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "cwndMultiplier", Kind: RawFieldNumber, Value: ValueInt, Min: RuleNumber(1), Description: "≥1"},
				{Name: "maxSendingWindow", Kind: RawFieldNumber, Value: ValueInt, Min: RuleNumber(1), Description: "不得为 0"},
				{Name: "header", Kind: RawFieldObject},
				{Name: "seed", Kind: RawFieldText, Secret: true},
			},
		},
		{
			GoName: "GRPCSettings", Title: "gRPC", Source: "infra/conf/transport_method.go:585-594",
			Fields: []RawFieldSpec{
				{Name: "authority", Kind: RawFieldText, Value: ValueDomain},
				{Name: "serviceName", Kind: RawFieldText},
				{Name: "multiMode", Kind: RawFieldBool},
				{Name: "idle_timeout", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "health_check_timeout", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "permit_without_stream", Kind: RawFieldBool},
				{Name: "initial_windows_size", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "user_agent", Kind: RawFieldText},
			},
		},
		{
			GoName: "WSSettings", Title: "WebSocket", Source: "infra/conf/transport_method.go:620-626",
			Fields: []RawFieldSpec{
				{Name: "host", Kind: RawFieldText, Value: ValueDomain, Description: "等价于 headers.Host；path 查询参数 ed 会被提取"},
				{Name: "path", Kind: RawFieldText},
				{Name: "headers", Kind: RawFieldObject, Description: "字符串键值；Host 已废弃并移到 host"},
				{Name: "acceptProxyProtocol", Kind: RawFieldBool},
				{Name: "heartbeatPeriod", Kind: RawFieldNumber, Value: ValueInt},
			},
		},
		{
			GoName: "HTTPUPGRADESettings", Title: "HTTPUpgrade", Source: "infra/conf/transport_method.go:662-667",
			Fields: []RawFieldSpec{
				{Name: "host", Kind: RawFieldText},
				{Name: "path", Kind: RawFieldText},
				{Name: "headers", Kind: RawFieldObject, Description: "不允许 Host 键"},
				{Name: "acceptProxyProtocol", Kind: RawFieldBool},
			},
		},
		{
			GoName: "HysteriaSettings", Title: "Hysteria", Source: "infra/conf/transport_method.go:749-762",
			Fields: []RawFieldSpec{
				{Name: "version", Kind: RawFieldNumber, Value: ValueInt, Description: "必须为 2"},
				{Name: "auth", Kind: RawFieldText, Secret: true},
				{Name: "udpIdleTimeout", Kind: RawFieldNumber, Value: ValueInt, Description: "0 使用默认 60；否则 2..600"},
				{Name: "masquerade", Kind: RawFieldObject},
			},
		},
		{
			GoName: "MASQUESettings", Title: "MASQUE", Source: "infra/conf/transport_method.go:800-814",
			Fields: []RawFieldSpec{
				{Name: "host", Kind: RawFieldText, Value: ValueDomain},
				{Name: "path", Kind: RawFieldText},
				{Name: "user", Kind: RawFieldText, Exclusive: []string{"warp"}},
				{Name: "pass", Kind: RawFieldText, Secret: true, Exclusive: []string{"warp"}},
				{Name: "headers", Kind: RawFieldObject},
				{Name: "warp", Kind: RawFieldObject, Description: "privateKey/publicKey/address；与 user/pass 互斥", Exclusive: []string{"user", "pass"}},
				{Name: "xmux", Kind: RawFieldObject},
			},
		},
		{
			GoName: "XDRIVESettings", Title: "XDrive", Source: "infra/conf/transport_method.go:989-1003",
			Fields: []RawFieldSpec{
				{Name: "remoteFolder", Kind: RawFieldText},
				{Name: "service", Kind: RawFieldChoice, Enum: []string{"local", "google-drive", "Google Drive", "template", "s3"}},
				{Name: "secrets", Kind: RawFieldArray, Secret: true},
				{Name: "segmentBytes", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "flushIntervalMs", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "pollIntervalMs", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "maxPollIntervalMs", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "sessionTtlSeconds", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "concurrency", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "eagerWindowMs", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "holeTimeoutMs", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "template", Kind: RawFieldJSON},
				{Name: "s3", Kind: RawFieldObject},
				{Name: "xmux", Kind: RawFieldObject},
			},
		},
		{
			GoName: "FinalMask", Title: "finalmask", Source: "infra/conf/transport_finalmask.go:1491-1495",
			Fields: []RawFieldSpec{
				{Name: "tcp", Kind: RawFieldArray, Description: "TCP mask 列表，每项含 type 与 settings"},
				{Name: "udp", Kind: RawFieldArray, Description: "UDP mask 列表，每项含 type 与 settings"},
				{Name: "quicParams", Kind: RawFieldObject},
			},
		},
		{
			GoName: "SocketSettings", Title: "sockopt", Source: "infra/conf/transport_sockopt.go:45-66",
			Fields: []RawFieldSpec{
				{Name: "mark", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "tcpFastOpen", Kind: RawFieldJSON, Description: "布尔或整数"},
				{Name: "tproxy", Kind: RawFieldChoice, Enum: []string{"", "tproxy", "redirect"}},
				{Name: "acceptProxyProtocol", Kind: RawFieldBool},
				{Name: "domainStrategy", Kind: RawFieldChoice, Enum: []string{"", "asis", "useip", "useipv4", "useipv6", "useipv4v6", "useipv6v4", "forceip", "forceipv4", "forceipv6", "forceipv4v6", "forceipv6v4"}},
				{Name: "dialerProxy", Kind: RawFieldText},
				{Name: "tcpKeepAliveInterval", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "tcpKeepAliveIdle", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "tcpCongestion", Kind: RawFieldText},
				{Name: "tcpWindowClamp", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "tcpMaxSeg", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "penetrate", Kind: RawFieldBool},
				{Name: "tcpUserTimeout", Kind: RawFieldNumber, Value: ValueInt},
				{Name: "v6only", Kind: RawFieldBool},
				{Name: "interface", Kind: RawFieldText},
				{Name: "tcpMptcp", Kind: RawFieldBool},
				{Name: "customSockopt", Kind: RawFieldArray},
				{Name: "addressPortStrategy", Kind: RawFieldChoice, Enum: []string{"", "none", "srvportonly", "srvaddressonly", "srvportandaddress", "txtportonly", "txtaddressonly", "txtportandaddress"}},
				{Name: "happyEyeballs", Kind: RawFieldObject},
				{Name: "trustedXForwardedFor", Kind: RawFieldArray},
			},
		},
	}
}

func splitHTTPRawFields() []RawFieldSpec {
	return []RawFieldSpec{
		{Name: "host", Kind: RawFieldText},
		{Name: "path", Kind: RawFieldText},
		{Name: "mode", Kind: RawFieldChoice, Enum: []string{"", "auto", "packet-up", "stream-up", "stream-one"}},
		{Name: "headers", Kind: RawFieldObject, Description: "字符串键值；不允许 host 键"},
		{Name: "xPaddingBytes", Kind: RawFieldJSON, Description: "整数或 [from,to] 范围，不能为 0"},
		{Name: "xPaddingObfsMode", Kind: RawFieldBool},
		{Name: "xPaddingKey", Kind: RawFieldText},
		{Name: "xPaddingHeader", Kind: RawFieldText},
		{Name: "xPaddingPlacement", Kind: RawFieldChoice, Enum: []string{"", "cookie", "header", "query", "queryInHeader"}},
		{Name: "xPaddingMethod", Kind: RawFieldChoice, Enum: []string{"", "repeat-x", "tokenish"}},
		{Name: "uplinkHTTPMethod", Kind: RawFieldText},
		{Name: "sessionIDPlacement", Kind: RawFieldChoice, Enum: []string{"", "path", "cookie", "header", "query"}},
		{Name: "sessionIDKey", Kind: RawFieldText},
		{Name: "sessionIDTable", Kind: RawFieldText},
		{Name: "sessionIDLength", Kind: RawFieldJSON, Description: "整数或 [from,to] 范围"},
		{Name: "seqPlacement", Kind: RawFieldChoice, Enum: []string{"", "path", "cookie", "header", "query"}},
		{Name: "seqKey", Kind: RawFieldText},
		{Name: "uplinkDataPlacement", Kind: RawFieldChoice, Enum: []string{"", "path", "cookie", "header", "query"}},
		{Name: "uplinkDataKey", Kind: RawFieldText},
		{Name: "uplinkChunkSize", Kind: RawFieldJSON, Description: "整数或 [from,to] 范围"},
		{Name: "noGRPCHeader", Kind: RawFieldBool},
		{Name: "noSSEHeader", Kind: RawFieldBool},
		{Name: "scMaxEachPostBytes", Kind: RawFieldJSON},
		{Name: "scMinPostsIntervalMs", Kind: RawFieldJSON},
		{Name: "scMaxBufferedPosts", Kind: RawFieldNumber},
		{Name: "scStreamUpServerSecs", Kind: RawFieldJSON},
		{Name: "serverMaxHeaderBytes", Kind: RawFieldNumber},
		{Name: "xmux", Kind: RawFieldObject},
		{Name: "downloadSettings", Kind: RawFieldObject},
		{Name: "h2Params", Kind: RawFieldObject},
		{Name: "extra", Kind: RawFieldObject, Description: "存在时解出并覆盖主配置字段（host/path/mode 除外）"},
	}
}

// RawObjectSpecForGoName 按 Go 字段名查找子对象声明。
func RawObjectSpecForGoName(goName string) (RawObjectSpec, bool) {
	for _, spec := range RawObjectSpecs() {
		if spec.GoName == goName {
			return spec, true
		}
	}
	return RawObjectSpec{}, false
}

// RawFieldSpecForKey 返回已核实字段；未知键返回 false。
func RawFieldSpecForKey(goName, key string) (RawFieldSpec, bool) {
	spec, ok := RawObjectSpecForGoName(goName)
	if !ok {
		return RawFieldSpec{}, false
	}
	for _, field := range spec.Fields {
		if field.Name == key {
			return field, true
		}
	}
	return RawFieldSpec{}, false
}

// RawNestedObjectSpec 为已核实的嵌套对象/数组元素提供字段提示。
// 返回的字段使用相对于当前节点的键名；未登记的嵌套结构返回 false。
func RawNestedObjectSpec(goName string, path []string) (RawObjectSpec, bool) {
	if len(path) == 0 {
		return RawObjectSpecForGoName(goName)
	}
	key := path[len(path)-1]
	switch key {
	case "certificates":
		return RawObjectSpec{Title: "证书", Source: "infra/conf/transport_security.go:250-260", Fields: []RawFieldSpec{
			{Name: "certificateFile", Kind: RawFieldText},
			{Name: "certificate", Kind: RawFieldArray, Description: "PEM 字符串数组"},
			{Name: "keyFile", Kind: RawFieldText},
			{Name: "key", Kind: RawFieldArray, Secret: true, Description: "PEM 私钥字符串数组"},
			{Name: "usage", Kind: RawFieldChoice, Enum: []string{"encipherment", "verify", "issue"}},
			{Name: "ocspStapling", Kind: RawFieldNumber},
			{Name: "oneTimeLoading", Kind: RawFieldBool},
			{Name: "buildChain", Kind: RawFieldBool},
		}}, true
	case "xmux":
		return RawObjectSpec{Title: "xmux", Source: "infra/conf/transport_method.go:300-307", Fields: []RawFieldSpec{
			{Name: "maxConcurrency", Kind: RawFieldJSON},
			{Name: "maxConnections", Kind: RawFieldJSON},
			{Name: "cMaxReuseTimes", Kind: RawFieldJSON},
			{Name: "hMaxRequestTimes", Kind: RawFieldJSON},
			{Name: "hMaxReusableSecs", Kind: RawFieldJSON},
			{Name: "hKeepAlivePeriod", Kind: RawFieldNumber},
		}}, true
	case "happyEyeballs":
		return RawObjectSpec{Title: "happyEyeballs", Source: "infra/conf/transport_sockopt.go:21-26", Fields: []RawFieldSpec{
			{Name: "prioritizeIPv6", Kind: RawFieldBool},
			{Name: "tryDelayMs", Kind: RawFieldNumber},
			{Name: "interleave", Kind: RawFieldNumber},
			{Name: "maxConcurrentTry", Kind: RawFieldNumber},
		}}, true
	case "s3":
		return RawObjectSpec{Title: "s3", Source: "infra/conf/transport_method.go:1012-1017", Fields: []RawFieldSpec{
			{Name: "endpoint", Kind: RawFieldText},
			{Name: "region", Kind: RawFieldText},
			{Name: "bucket", Kind: RawFieldText},
			{Name: "pathStyle", Kind: RawFieldBool},
		}}, true
	case "masquerade":
		return RawObjectSpec{Title: "masquerade", Source: "infra/conf/transport_method.go:752-765", Fields: []RawFieldSpec{
			{Name: "type", Kind: RawFieldText},
			{Name: "dir", Kind: RawFieldText},
			{Name: "url", Kind: RawFieldText},
			{Name: "rewriteHost", Kind: RawFieldBool},
			{Name: "xForwarded", Kind: RawFieldBool},
			{Name: "insecure", Kind: RawFieldBool},
			{Name: "content", Kind: RawFieldText},
			{Name: "headers", Kind: RawFieldObject},
			{Name: "statusCode", Kind: RawFieldNumber},
		}}, true
	case "warp":
		return RawObjectSpec{Title: "warp", Source: "infra/conf/transport_method.go:800-814", Fields: []RawFieldSpec{
			{Name: "privateKey", Kind: RawFieldText, Secret: true},
			{Name: "publicKey", Kind: RawFieldText, Secret: true},
			{Name: "address", Kind: RawFieldText},
		}}, true
	case "customSockopt":
		return RawObjectSpec{Title: "customSockopt", Source: "infra/conf/transport_sockopt.go:12-19", Fields: []RawFieldSpec{
			{Name: "system", Kind: RawFieldText},
			{Name: "network", Kind: RawFieldText},
			{Name: "level", Kind: RawFieldText},
			{Name: "opt", Kind: RawFieldText},
			{Name: "value", Kind: RawFieldText},
			{Name: "type", Kind: RawFieldText},
		}}, true
	case "tcp", "udp":
		return RawObjectSpec{Title: "mask", Source: "infra/conf/transport_finalmask.go:1360-1363", Fields: []RawFieldSpec{
			{Name: "type", Kind: RawFieldText, Description: "mask 类型；可用值由 TCP/UDP mask loader 决定"},
			{Name: "settings", Kind: RawFieldObject, Description: "该 mask 类型的具体参数；结构随 type 变化，可用 JSON 编辑"},
		}}, true
	case "quicParams":
		return RawObjectSpec{Title: "quicParams", Source: "infra/conf/transport_finalmask.go:1386-1404", Fields: []RawFieldSpec{
			{Name: "congestion", Kind: RawFieldChoice, Enum: []string{"", "reno", "bbr", "brutal", "force-brutal"}},
			{Name: "debug", Kind: RawFieldBool},
			{Name: "bbrProfile", Kind: RawFieldChoice, Enum: []string{"", "conservative", "standard", "aggressive"}},
			{Name: "brutalUp", Kind: RawFieldJSON, Description: "带宽值；force-brutal 时必填"},
			{Name: "brutalDown", Kind: RawFieldJSON},
			{Name: "brutalDisableLossCompensation", Kind: RawFieldBool},
			{Name: "initStreamReceiveWindow", Kind: RawFieldNumber},
			{Name: "maxStreamReceiveWindow", Kind: RawFieldNumber},
			{Name: "initConnectionReceiveWindow", Kind: RawFieldNumber},
			{Name: "maxConnectionReceiveWindow", Kind: RawFieldNumber},
			{Name: "maxIdleTimeout", Kind: RawFieldNumber},
			{Name: "keepAlivePeriod", Kind: RawFieldNumber},
			{Name: "disablePathMTUDiscovery", Kind: RawFieldBool},
			{Name: "disableChromeParrot", Kind: RawFieldBool},
			{Name: "disableGSO", Kind: RawFieldBool},
			{Name: "maxIncomingStreams", Kind: RawFieldNumber},
			{Name: "disableStatelessReset", Kind: RawFieldBool},
		}}, true
	}
	return RawObjectSpec{}, false
}
