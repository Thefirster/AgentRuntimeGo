package test

import (
	"errors"
	"testing"

	"src/agentassets/storage"
)

func TestObjectRefValidateBucketRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		bucket  string
		wantErr bool
	}{
		{name: "标准短横线名称", bucket: "llm-runtime-capabilities"},
		{name: "允许单个点", bucket: "agent.assets"},
		{name: "禁止连续点", bucket: "agent..assets", wantErr: true},
		{name: "禁止点短横线", bucket: "agent.-assets", wantErr: true},
		{name: "禁止短横线点", bucket: "agent-.assets", wantErr: true},
		{name: "禁止IPv4形式", bucket: "192.168.1.1", wantErr: true},
		{name: "禁止大写字母", bucket: "Agent-Assets", wantErr: true},
		{name: "禁止下划线", bucket: "agent_assets", wantErr: true},
		{name: "禁止过短名称", bucket: "ab", wantErr: true},
		{name: "禁止短横线开头", bucket: "-agent", wantErr: true},
		{name: "禁止短横线结尾", bucket: "agent-", wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ref := storage.ObjectRef{
				Bucket: tt.bucket,
				Key:    "capabilities/skill/demo/package.tar.zst",
			}

			err := ref.Validate()
			if tt.wantErr {
				if !errors.Is(err, storage.ErrInvalidObjectRef) {
					t.Fatalf("Validate() 返回错误 = %v，期望 ErrInvalidObjectRef", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Validate() 返回意外错误 = %v", err)
			}
		})
	}
}
