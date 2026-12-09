package serialization

import (
	"testing"

	"XrayForge/internal/jsonx"
)

// TestRoundTripPreservesBlankLinesAndIndent 走完整 jsonx → domain → jsonx 链路，
// 验证含空行（含注释前后两类）与 4 空格缩进的样例逐字节往返（ADR-0009 / B4-1）。
func TestRoundTripPreservesBlankLinesAndIndent(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "四空格缩进与分组空行",
			src: `{
    "log": {
        "loglevel": "debug"
    },

    "inbounds": [
        {
            "protocol": "socks",
            "port": 1080
        }
    ]
}
`,
		},
		{
			name: "注释前后空行",
			src: `{
    "log": {},

    // 分组标题

    "inbounds": []
}
`,
		},
		{
			name: "数组元素间空行",
			src: `{
  "inbounds": [
    {
      "protocol": "socks",
      "port": 1080
    },

    {
      "protocol": "socks",
      "port": 1081
    }
  ]
}
`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, err := jsonx.Parse([]byte(tc.src))
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := Decode(v)
			if err != nil {
				t.Fatal(err)
			}
			out, err := Encode(cfg)
			if err != nil {
				t.Fatal(err)
			}
			got := string(jsonx.Stringify(out))
			if got != tc.src {
				t.Errorf("往返不逐字节一致:\n--- got ---\n%s--- want ---\n%s", got, tc.src)
			}
		})
	}
}
