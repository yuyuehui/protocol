package facechat

import (
	"encoding/json"
	"errors"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// SchemaVersion 当前消息体版本。
const SchemaVersion = 1

// GroupExKey 面聊群资料 ex 中的字段名。
const GroupExKey = "faceChat"

var (
	marshalOpts   = protojson.MarshalOptions{EmitUnpopulated: true}
	unmarshalOpts = protojson.UnmarshalOptions{DiscardUnknown: true}
)

// MarshalContent 把消息体编码为消息 content（零值也输出，枚举输出名字，64 位整数输出为字符串）。
func MarshalContent(m proto.Message) (string, error) {
	b, err := marshalOpts.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// UnmarshalContent 解析消息 content；忽略未知字段，便于向后兼容。
func UnmarshalContent(content string, m proto.Message) error {
	return unmarshalOpts.Unmarshal([]byte(content), m)
}

// ErrNoFaceChatEx 群资料 ex 中没有 faceChat 字段（不是面聊群）。
var ErrNoFaceChatEx = errors.New("facechat: group ex has no faceChat field")

// ParseGroupEx 从群资料 ex 中取出 FaceChatGroupEx。
func ParseGroupEx(ex string) (*FaceChatGroupEx, error) {
	if ex == "" {
		return nil, ErrNoFaceChatEx
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(ex), &obj); err != nil {
		return nil, err
	}
	raw, ok := obj[GroupExKey]
	if !ok {
		return nil, ErrNoFaceChatEx
	}
	var out FaceChatGroupEx
	if err := unmarshalOpts.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MergeGroupEx 把 FaceChatGroupEx 写回群资料 ex，保留 ex 中的其他字段。
func MergeGroupEx(ex string, v *FaceChatGroupEx) (string, error) {
	obj := map[string]json.RawMessage{}
	if ex != "" {
		if err := json.Unmarshal([]byte(ex), &obj); err != nil {
			return "", err
		}
	}
	b, err := marshalOpts.Marshal(v)
	if err != nil {
		return "", err
	}
	obj[GroupExKey] = b
	out, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
