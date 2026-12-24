package facechat

import (
	"bytes"
	"encoding/json"
	"testing"
)

func compact(t *testing.T, s string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(s)); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestUtteranceContentRoundTrip(t *testing.T) {
	in := &FaceChatUtteranceElem{
		SchemaVersion: SchemaVersion,
		RoundID:       "r1",
		RoundIndex:    1,
		UtteranceID:   "u1",
		StartMs:       125300,
		StartTime:     1798090000000,
		Text:          "周五上线有点紧",
		Speaker:       &Speaker{Kind: SpeakerKind_SPEAKER_KIND_NUMBERED, Number: 2, Source: SpeakerSource_SPEAKER_SOURCE_AUTO},
	}
	content, err := MarshalContent(in)
	if err != nil {
		t.Fatal(err)
	}
	c := compact(t, content)
	for _, want := range []string{
		`"kind":"SPEAKER_KIND_NUMBERED"`, // 枚举输出名字
		`"startMs":"125300"`,             // 64 位整数输出为字符串
		`"final":false`,                  // 零值也输出
		`"userID":""`,
	} {
		if !bytes.Contains([]byte(c), []byte(want)) {
			t.Errorf("content missing %s: %s", want, c)
		}
	}

	var out FaceChatUtteranceElem
	// 客户端可能把 64 位整数写成数字，也可能带未知字段，都要能解析。
	if err := UnmarshalContent(`{"utteranceID":"u1","startMs":125300,"future":1,"speaker":{"kind":"SPEAKER_KIND_USER","userID":"x"}}`, &out); err != nil {
		t.Fatal(err)
	}
	if out.StartMs != 125300 || out.Speaker.GetUserID() != "x" {
		t.Fatalf("unexpected decode: %+v", &out)
	}
}

func TestGroupExMerge(t *testing.T) {
	ex, err := MergeGroupEx(`{"other":1}`, &FaceChatGroupEx{SchemaVersion: 1, CreatorUserID: "u1", State: RecordingState_RECORDING_STATE_PAUSED})
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(ex), &obj); err != nil {
		t.Fatal(err)
	}
	if string(obj["other"]) != "1" {
		t.Fatalf("other field lost: %s", ex)
	}
	got, err := ParseGroupEx(ex)
	if err != nil {
		t.Fatal(err)
	}
	if got.CreatorUserID != "u1" || got.State != RecordingState_RECORDING_STATE_PAUSED {
		t.Fatalf("unexpected: %+v", got)
	}
	if _, err := ParseGroupEx(`{"x":1}`); err != ErrNoFaceChatEx {
		t.Fatalf("want ErrNoFaceChatEx, got %v", err)
	}
}
